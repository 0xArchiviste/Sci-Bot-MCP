package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultBaseURL    = "https://sci-bot.ru"
	defaultAskTimeout = 300 * time.Second
	defaultGRPCAddr   = "127.0.0.1:50051"
	defaultHTTPAddr   = "127.0.0.1:8765"
)

type Config struct {
	Username    string
	Password    string
	BaseURL     string
	AskTimeout  time.Duration
	GRPCAddr    string
	GRPCDisable bool
	HTTPAddr    string
}

func Load() (Config, error) {
	cfg := Config{
		Username:    os.Getenv("SCIBOT_USERNAME"),
		Password:    os.Getenv("SCIBOT_PASSWORD"),
		BaseURL:     envOrDefault("SCIBOT_BASE_URL", defaultBaseURL),
		GRPCAddr:    envOrDefault("SCIBOT_GRPC_ADDR", defaultGRPCAddr),
		HTTPAddr:    envOrDefault("SCIBOT_HTTP_ADDR", defaultHTTPAddr),
		GRPCDisable: envBool("SCIBOT_GRPC_DISABLE", false),
	}

	askTimeout, err := envSeconds("SCIBOT_ASK_TIMEOUT", int(defaultAskTimeout.Seconds()))
	if err != nil {
		return Config{}, fmt.Errorf("parse SCIBOT_ASK_TIMEOUT: %w", err)
	}
	cfg.AskTimeout = time.Duration(askTimeout) * time.Second

	return cfg, nil
}

func (c Config) ValidateCredentials() error {
	if c.Username == "" {
		return fmt.Errorf("SCIBOT_USERNAME is required")
	}
	if c.Password == "" {
		return fmt.Errorf("SCIBOT_PASSWORD is required")
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func envSeconds(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be > 0", key)
	}
	return parsed, nil
}
