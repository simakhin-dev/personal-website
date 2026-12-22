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
	Env      EnvMode
	HTTP     HTTPConfig
	Admin    AdminConfig
	Postgres PostgresConfig
}

func (cfg *Config) IsDevelopment() bool {
	return cfg.Env == EnvModeDevelopment
}

type HTTPConfig struct {
	Port            string
	ShutdownTimeout time.Duration
}

type AdminConfig struct {
	Username string
	Password string
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	SSLMode  string
}

func (c *PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		c.SSLMode,
	)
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
		Admin: AdminConfig{
			Username: getEnv("ADMIN_USERNAME", "admin"),
			Password: getEnv("ADMIN_PASSWORD", ""),
		},
		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "simakhin"),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			Database: getEnv("POSTGRES_DB", "personal_website"),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		}}

	if _, err := strconv.Atoi(cfg.HTTP.Port); err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT: must be number but now is %q", cfg.HTTP.Port)
	}

	d, err := time.ParseDuration(getEnv("HTTP_SHUTDOWN_TIMEOUT", "10s"))
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_SHUTDOWN_TIMEOUT: %w", err)
	}
	cfg.HTTP.ShutdownTimeout = d

	if cfg.Admin.Password == "" {
		return nil, fmt.Errorf("missing ADMIN_PASSWORD")
	}

	if cfg.Postgres.Password == "" {
		return nil, fmt.Errorf("missing POSTGRES_PASSWORD or config is incorrect")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
