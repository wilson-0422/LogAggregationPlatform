package config

import (
	"os"
)

type Config struct {
	ServerPort  string
	DatabaseDSN string
	JWTSecret   string
	AdminUser   string
	AdminPass   string
}

func Load() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DatabaseDSN: getEnv("DATABASE_DSN", "file:logaggr.db?cache=shared&_journal_mode=WAL"),
		JWTSecret:   getEnv("JWT_SECRET", "logaggr-secret-key-change-in-production"),
		AdminUser:   getEnv("ADMIN_USER", "admin"),
		AdminPass:   getEnv("ADMIN_PASS", "admin123"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}