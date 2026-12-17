package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort  string
	DBDSN     string
	JWTSecret string
	JWTIssuer string
}

func Load() (*Config, error) {

	cfg := &Config{
		HTTPPort:  getEnv("HTTP_PORT", "8081"),
		DBDSN:     os.Getenv("DB_DSN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		JWTIssuer: getEnv("JWT_ISSUER", "device-store"),
	}

	// Validate required environment variables.
	if cfg.DBDSN == "" {
		return nil, fmt.Errorf("DB_DSN environment variable is required")
	}

	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	// Validate HTTP port.
	port, err := strconv.Atoi(cfg.HTTPPort)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid HTTP_PORT: %s", cfg.HTTPPort)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}