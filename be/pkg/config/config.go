package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	Port           string
	Environment    string
	AllowedOrigins []string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		DatabaseURL:    mustGet("DATABASE_URL"),
		JWTSecret:      getOr("JWT_SECRET", "change-me-in-production"),
		Port:           getOr("PORT", "8080"),
		Environment:    getOr("APP_ENV", "development"),
		AllowedOrigins: splitCSV(getOr("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
	}
}

func mustGet(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic("required env var missing: " + key)
	}
	return value
}

func getOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
