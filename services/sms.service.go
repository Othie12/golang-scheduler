package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"scoul.com/scoul-scheduler/config"
	"scoul.com/scoul-scheduler/internal/db"
	"scoul.com/scoul-scheduler/internal/messenger"
)

type SMSService struct {
	msgRepo  *messenger.MessengerRepo
	Client   *http.Client
	Username string
	SenderId string
	ApiKey   string
	Url      string
}

func NewSMSService() *SMSService {
	return &SMSService{
		Username: config.SMSConfig.Username,
		SenderId: config.SMSConfig.SenderId,
		ApiKey:   config.SMSConfig.ApiKey,
		Url:      config.SMSConfig.URL,
		msgRepo:  messenger.NewRepo(),

		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type SMSMessageRecipeint struct {
	StatusCode int    `json:"statusCode"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	Cost       string `json:"cost"`
	MessageId  string `json:"messageId"`
}

type SMSMessageData struct {
	Message    string                `json:"Message"`
	Recipients []SMSMessageRecipeint `json:"Recipients"`
}

type SMSResponse struct {
	SMSMessageData SMSMessageData `json:"SMSMessageData"`
}

func (s *SMSService) SendSMS(ctx context.Context, msg string, numbers ...string) error {
	if len(numbers) == 0 {
		return fmt.Errorf("no mobile number provided")
	}

	for index, number := range numbers {
		// if len(number) < 10 {
		// 	return fmt.Errorf("Number  must be atleast 10 digits")
		// }

		if strings.HasPrefix(number, "07") {
			numbers[index] = "+256" + number[1:]
		}
	}

	isLegacy := strings.HasSuffix(s.Url, "/messaging")

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	w.WriteField("username", s.Username)
	// if s.SenderId != "" {
	// 	w.WriteField("senderId", s.SenderId)
	// }
	w.WriteField("to", strings.Join(numbers, ", "))
	w.WriteField("message", msg)
	w.Close()

	payload := &b

	if !isLegacy {
		// 1. Create request payload
		jsonData, err := json.Marshal(
			map[string]interface{}{
				"username":     s.Username,
				"message":      msg,
				"senderId":     s.SenderId,
				"phoneNumbers": numbers,
			})

		if err != nil {
			return err
		}

		payload = bytes.NewBuffer(jsonData)
	}

	log.Printf(
		"Sending SMS %s to %s\n",
		msg,
		strings.Join(numbers, ", "),
	)

	// 2. Create request and set headers
	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		s.Url,
		payload,
	)
	if err != nil {
		return err
	}

	if isLegacy {
		req.Header.Set("Content-Type", w.FormDataContentType())
	} else {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apiKey", s.ApiKey)

	resp, err := s.Client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(resp.Body)

		if err != nil {
			return fmt.Errorf("reading response not ok body returned ERR: %s\n", err.Error())
		}

		return fmt.Errorf("sms to %s failed with status code: %d\n%s\n\n", strings.Join(numbers, ", "), resp.StatusCode, string(body))
	}

	// Read everything into memory
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println(err)
	}

	bodyString := string(bodyBytes)
	log.Println(bodyString)
	///////////////////////////////////////////////

	var smsresp SMSResponse
	err = json.Unmarshal(bodyBytes, &smsresp)
	if err != nil {
		return fmt.Errorf("unmashalling json result of sms '%s' to '%s' returned error %s\n",
			msg, strings.Join(numbers, ", "), err.Error())
	}

	smsStatusCodeText := map[int]string{
		100: "Processed",
		101: "Sent",
		102: "Queued",
		401: "RiskHold",
		402: "InvalidSenderId",
		403: "InvalidPhoneNumber",
		404: "UnsupportedNumberType",
		405: "InsufficientBalance",
		406: "UserInBlacklist",
		407: "CouldNotRoute",
		409: "DoNotDisturbRejection",
		500: "InternalServerError",
		501: "GatewayError",
		502: "RejectedByGateway",
	}

	if len(smsresp.SMSMessageData.Recipients) > 0 {
		for _, rec := range smsresp.SMSMessageData.Recipients {
			statTxt, ok := smsStatusCodeText[rec.StatusCode]
			if !ok {
				statTxt = ""
			}

			tosave := db.SentMSGResult{
				StatusCode:        rec.StatusCode,
				StatusCodeMeaning: statTxt,
				Number:            rec.Number,
				Status:            rec.Status,
				Cost:              rec.Cost,
				MessageId:         rec.MessageId,
			}

			if err := s.msgRepo.SaveSendMsgResult(tosave); err != nil {
				log.Println("Error saving send message result to db: ", err)
				return fmt.Errorf("saving result of sms '%s' to '%s' returned error %s\n",
					msg, strings.Join(numbers, ", "), err.Error())
			}

			if rec.StatusCode == 100 || rec.StatusCode == 101 || rec.StatusCode == 102 {
				if err := s.msgRepo.UpdateNuFlag(); err != nil {
					return fmt.Errorf("updating `NU_FLAG` of sms '%s' to '%s' returned error %s\n",
						msg, strings.Join(numbers, ", "), err.Error())
				}
			}
		}
	}
	return nil
}
