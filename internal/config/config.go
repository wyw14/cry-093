package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr                  string
	DatabaseURL           string
	DisplayTZ             string
	RequestTimeoutSeconds int
	DemoMode              bool
}

func FromEnv() Config {
	timeout, _ := strconv.Atoi(os.Getenv("REQUEST_TIMEOUT_SECONDS"))
	if timeout == 0 {
		timeout = 10
	}
	demo := os.Getenv("DEMO_MODE") != "false"
	return Config{Addr: env("HTTP_ADDR", ":8080"), DatabaseURL: env("DATABASE_URL", "postgres://timebank:timebank@localhost:5432/timebank"), DisplayTZ: env("DISPLAY_TZ", "Asia/Shanghai"), RequestTimeoutSeconds: timeout, DemoMode: demo}
}
func (c Config) Validate() error {
	if c.Addr == "" || c.DatabaseURL == "" {
		return fmt.Errorf("address and database url are required")
	}
	if c.RequestTimeoutSeconds < 1 || c.RequestTimeoutSeconds > 120 {
		return fmt.Errorf("request timeout out of range")
	}
	return nil
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
