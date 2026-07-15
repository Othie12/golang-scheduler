package config

import (
	"context"
	"fmt"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

var DBConfig DBCfg

func init() {
	godotenv.Load(".env")
	var ctx context.Context

	err := envconfig.Process(ctx, &DBConfig)
	if err != nil {
		panic("Error loading DB configuration: " + err.Error())
	} else {
		fmt.Println("DB-Config loaded succesfuly.")
	}
	// fmt.Printf("%v", DBConfig)
}

type DBCfg struct {
	Username string `env:"DB_USERNAME"`
	Password string `env:"DB_PASSWORD"`
	Host     string `env:"DB_HOST"`
	Port     string `env:"DB_PORT"`
	Name     string `env:"DB_NAME"`
}
