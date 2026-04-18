package config

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

func LoadConfig(env any) error {
	err := godotenv.Load(".env")
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Error loading .env file: %s", err.Error())
	}

	if err := envconfig.Process(context.Background(), env); err != nil {
		log.Fatalf("Failed to unmarshal environment variables: %s", err.Error())
		return err
	}

	return nil
}
