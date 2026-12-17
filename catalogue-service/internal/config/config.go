package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort string
	DBDSN    string
}

func Load() (*Config, error) {
	port := getEnv("HTTP_PORT", "8082")
	dsn := os.Getenv("DB_DSN")

	if dsn == "" {
		return nil, fmt.Errorf("DB_DSN environment variable is required")
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, fmt.Errorf("invalid HTTP_PORT: %s", port)
	}

	return &Config{
		HTTPPort: port,
		DBDSN:    dsn,
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
