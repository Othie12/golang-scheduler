package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"scoul.com/scoul-scheduler/internal/jobs"
	"scoul.com/scoul-scheduler/internal/messenger"
	"scoul.com/scoul-scheduler/logger"
	"scoul.com/scoul-scheduler/services"
)

func main() {
	logger.Init()

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	jm := jobs.NewJobManager(ctx)

	messengerRepo := messenger.NewRepo()
	// if err := messengerRepo.SeedForTest(); err != nil {
	// 	log.Fatalf("failed to seed database for testing: %v", err)
	// }

	jm.RegisterJob(jobs.SMSJob{
		MessengerRepo: messengerRepo,
		SmsService:    services.NewSMSService(),
	})

	if err := jm.Start(); err != nil {
		log.Fatalf("failed to start scheduler: %v", err)
	}

	// Wait for Ctrl+C or SIGTERM
	<-ctx.Done()

	log.Println("Shutdown signal received")

	jm.Stop()

	log.Println("Application exited cleanly")
}
