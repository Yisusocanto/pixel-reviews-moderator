package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/lpernett/godotenv"
)

type Config struct {
	GeminiApiKey        string
	GeminiModel         string
	GeminiApiUrl        string
	ModerationSecretKey string
	RabbitMQUrl         string
	ApiBaseUrl          string
	WorkerConcurrency   int
	LogLevel            slog.Level
	LogFormat           string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	secretKey := GetEnv("MODERATION_SERVICE_KEY", GetEnv("MODERATION_SECRET_KEY", ""))
	if secretKey == "" {
		return nil, fmt.Errorf("MODERATION_SERVICE_KEY is required")
	}

	workersRaw := GetEnv("WORKER_CONCURRENCY", "3")
	workers, err := strconv.Atoi(workersRaw)
	if err != nil || workers < 1 {
		return nil, fmt.Errorf("WORKER_CONCURRENCY must be an integer >= 1, got %q", workersRaw)
	}

	logLevelRaw := strings.ToLower(strings.TrimSpace(GetEnv("LOG_LEVEL", "info")))
	logLevel, err := parseLogLevel(logLevelRaw)
	if err != nil {
		return nil, err
	}

	logFormat := strings.ToLower(strings.TrimSpace(GetEnv("LOG_FORMAT", "text")))
	if logFormat != "text" && logFormat != "json" {
		return nil, fmt.Errorf("LOG_FORMAT must be 'text' or 'json', got %q", logFormat)
	}

	cfg := &Config{
		ModerationSecretKey: secretKey,
		GeminiApiKey:        GetEnv("GEMINI_API_KEY", ""),
		GeminiModel:         GetEnv("GEMINI_MODEL", "gemini-decision-1"),
		GeminiApiUrl:        GetEnv("GEMINI_API_URL", "https://generativelanguage.googleapis.com/v1beta/decisions"),
		ApiBaseUrl:          GetEnv("API_BASE_URL", "http://localhost:8000"),
		RabbitMQUrl:         GetEnv("RABBITMQ_URL", "amqp://pixel:pixel@localhost:5672"),
		WorkerConcurrency:   workers,
		LogLevel:            logLevel,
		LogFormat:           logFormat,
	}

	return cfg, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch raw {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error, got %q", raw)
	}
}

func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
