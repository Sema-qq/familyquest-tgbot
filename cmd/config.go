package main

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	TelegramToken string
	APIURL        string
	HTTPTimeout   time.Duration
}

func LoadConfig() (Config, error) {
	timeout := 10 * time.Second
	if value := strings.TrimSpace(os.Getenv("FAMILYQUEST_HTTP_TIMEOUT")); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, err
		}
		timeout = parsed
	}

	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		return Config{}, errors.New("TELEGRAM_BOT_TOKEN is required")
	}

	apiURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FAMILYQUEST_API_URL")), "/")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}

	return Config{
		TelegramToken: token,
		APIURL:        apiURL,
		HTTPTimeout:   timeout,
	}, nil
}
