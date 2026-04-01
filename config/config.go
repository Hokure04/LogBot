package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ErrorPatterns    []string `json:"error_patterns"`
	TelegramBotToken string   `json:"telegram_bot_token"`
	PollIntervalSec  int      `json:"poll_interval_sec"`
	DefaultLogLevel  string   `json:"default_log_level"`
}

func LoadConfig(filename string) (*Config, error) {
	if _, err := os.Stat(filename); err == nil {
		file, err := os.Open(filename)
		if err != nil {
			return nil, err
		}

		defer func(file *os.File) {
			err := file.Close()
			if err != nil {
				fmt.Println(err)
			}
		}(file)

		var config Config
		decoder := json.NewDecoder(file)

		if err := decoder.Decode(&config); err != nil {
			return nil, err
		}

		normalizeConfig(&config)
		return &config, nil
	}

	config := &Config{
		ErrorPatterns:    []string{getEnv("ERROR_PATTERNS", "\\[(ERROR|INFO|DEBUG)\\]")},
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		DefaultLogLevel:  getEnv("DEFAULT_LOG_LEVEL", "ERROR"),
		PollIntervalSec:  getEnvAsInt("POLL_INTERVAL_SEC", 1),
	}

	if config.TelegramBotToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is not set")
	}

	normalizeConfig(config)
	return config, nil
}

func normalizeConfig(config *Config) {
	if config.PollIntervalSec <= 0 {
		config.PollIntervalSec = 1
	}

	config.DefaultLogLevel = strings.ToUpper(strings.TrimSpace(config.DefaultLogLevel))
	switch config.DefaultLogLevel {
	case "ERROR", "DEBUG", "INFO":
	default:
		config.DefaultLogLevel = "ERROR"
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return number
}
