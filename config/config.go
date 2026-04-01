package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ErrorPatterns    []string `json:"error_patterns"`
	TelegramBotToken string   `json:"telegram_bot_token"`
	PollIntervalSec  int      `json:"poll_interval_sec"`
	DefaultLogLevel  string   `json:"default_log_level"`
}

func LoadConfig(filename string) (*Config, error) {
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

	if config.PollIntervalSec <= 0 {
		config.PollIntervalSec = 1
	}

	config.DefaultLogLevel = strings.ToUpper(strings.TrimSpace(config.DefaultLogLevel))
	switch config.DefaultLogLevel {
	case "ERROR", "DEBUG", "INFO":
	default:
		config.DefaultLogLevel = "ERROR"
	}

	return &config, nil
}
