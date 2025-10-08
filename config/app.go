package config

import (
	"os"
)

type AppConfig struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

// LoadAppConfig loads application configuration from environment variables
func LoadAppConfig() AppConfig {
	return AppConfig{
		Port:        getEnv("APP_PORT", "3000"), // default 3000 kalau tidak ada
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:pass@localhost:5432/alumni_db"),
		JWTSecret:   getEnv("JWT_SECRET", "super-secret-key"),
	}
}

// helper untuk ambil env dengan fallback default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
