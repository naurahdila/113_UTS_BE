package config

import (
	"log"

	"github.com/joho/godotenv"
)

// LoadEnv loads variables from .env file into system environment
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env file not found, using system environment variables")
	}
}
