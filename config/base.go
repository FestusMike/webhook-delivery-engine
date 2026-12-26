package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App AppConfig
	DB  DBConfig
}

func LoadDotEnv() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse configuration: %w", err)
	}

	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		return Config{}, fmt.Errorf("PORT must be between 1 and 65535")
	}
	if cfg.App.MaxRequestBodyBytes < 1 {
		return Config{}, fmt.Errorf("MAX_REQUEST_BODY_BYTES must be a positive integer and must be greater than 0")
	}

	if cfg.DB.Port < 1 || cfg.DB.Port > 65535 {
		return Config{}, fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	return cfg, nil
}
