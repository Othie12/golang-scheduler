package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"scoul.com/scoul-scheduler/services"
)

type SMSHandler struct {
	service *services.SMSService
}

func NewSMSHandler() *SMSHandler {
	return &SMSHandler{
		service: services.NewSMSService(),
	}
}

type sendSMSPayload struct {
	ContactNumbers []string `json:"contact_numbers"`
	Msg            string   `json:"message"`
}

func (h *SMSHandler) SendSms(c *gin.Context) {
	var dto sendSMSPayload

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "error_binding_request"})
		log.Println("Error mashalling to json: " + err.Error())
		return
	}

	if len(dto.ContactNumbers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "no_mobile_provided"})
		return
	}

	if dto.Msg == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "msg_body_empty"})
		return
	}

	ctx := c.Request.Context()

	if sendErr := h.service.SendSMS(ctx, dto.Msg, dto.ContactNumbers...); sendErr != nil {
		c.JSON(http.StatusExpectationFailed, gin.H{"message": sendErr.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Message sent successfully"})
}
