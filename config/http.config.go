package config

import (
	"context"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

var HTTPConfig HTTPCfg
var CorsConfig cors.Config

func init() {
	godotenv.Load(".env")
	var ctx context.Context

	err := envconfig.Process(ctx, &HTTPConfig)
	if err != nil {
		panic("Error loading http configuration: " + err.Error())
	} else {
		log.Println("http-Config loaded succesfuly.")
	}

	//////////////////// CORS CONFIG ////////////////////
	CorsConfig = cors.DefaultConfig()
	CorsConfig.AllowAllOrigins = true
	CorsConfig.AllowMethods = []string{"POST", "GET", "PUT", "OPTIONS", "PATCH"}
	CorsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization", "Accept", "User-Agent", "Cache-Control", "Pragma"}
	CorsConfig.ExposeHeaders = []string{"Content-Length"}
	CorsConfig.AllowCredentials = true
	CorsConfig.MaxAge = 12 * time.Hour
}

type HTTPCfg struct {
	Name   string `env:"APP_NAME"`
	Port   string `env:"APP_PORT"`
	Secret string `env:"APP_SECRET"`
	Host   string `env:"APP_HOST"`
	Mode   string `env:"APP_ENV"`
}
