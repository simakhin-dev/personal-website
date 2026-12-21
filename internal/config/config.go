package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type EnvMode string

const (
	EnvModeDevelopment EnvMode = "development"
	EnvModeProduction  EnvMode = "production"
)

type Config struct {
	Env  EnvMode
	HTTP HTTPConfig
}

func (cfg *Config) IsDevelopment() bool {
	return cfg.Env == EnvModeDevelopment
}

type HTTPConfig struct {
	Port            string
	ShutdownTimeout time.Duration
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to load .env: %w", err)
	}
	env := getEnv("ENV", "development")
	if env != string(EnvModeDevelopment) && env != string(EnvModeProduction) {
		return nil, fmt.Errorf("invalid ENV: must be 'development' or 'production' now is %q", env)
	}

	cfg := &Config{
		Env: EnvMode(env),
		HTTP: HTTPConfig{
			Port: getEnv("HTTP_PORT", "8080"),
		},
	}

	if _, err := strconv.Atoi(cfg.HTTP.Port); err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT: must be number but now is %q", cfg.HTTP.Port)
	}

	d, err := time.ParseDuration(getEnv("HTTP_SHUTDOWN_TIMEOUT", "10s"))
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_SHUTDOWN_TIMEOUT: %w", err)
	}
	cfg.HTTP.ShutdownTimeout = d

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
