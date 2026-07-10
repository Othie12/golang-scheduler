package jobs

import (
	"context"
	"log"

	"scoul.com/scoul-scheduler/internal/messenger"
	"scoul.com/scoul-scheduler/services"
)

type SMSJob struct {
	MessengerRepo *messenger.MessengerRepo
	SmsService    *services.SMSService
}

func (s SMSJob) Name() string {
	return "SMS Job"
}

func (s SMSJob) Schedule() string {
	return "@every 10s"
}

func (s SMSJob) Run(ctx context.Context) error {
	log.Println("Running SMS job")

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	msg, err := s.MessengerRepo.PickMsgToSend()
	if err != nil {
		return err
	}

	if msg == nil {
		return nil
	}

	return s.SmsService.SendSMS(ctx, msg.V_MESSAGE, msg.V_CONTACT)
}
