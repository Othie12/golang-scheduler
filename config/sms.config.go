package config

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

var SMSConfig SMSCfg

func init() {
	godotenv.Load(".env")
	var ctx context.Context

	err := envconfig.Process(ctx, &SMSConfig)
	if err != nil {
		panic("Error loading sms configuration: " + err.Error())
	} else {
		log.Println("sms-Config loaded succesfuly.")
	}
	// log.Printf("%v", SMSConfig)
}

type SMSCfg struct {
	ApiKey   string `env:"SMS_API_KEY"`
	SenderId string `env:"SMS_SENDER_ID"`
	Username string `env:"SMS_USERNAME"`
	URL      string `env:"SMS_URL"`
}
