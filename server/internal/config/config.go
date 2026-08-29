package config

import (
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	AppEnv                                                        string
	Addr, DatabasePath, WebDistDir                                string
	CookieSecure                                                  bool
	SessionTTL, LLMTimeout                                        time.Duration
	LLMBaseURL, LLMAPIKey, LLMModel, AdminUsername, AdminPassword string
}

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}
	c := Config{AppEnv: env("APP_ENV", "production"), Addr: env("APP_ADDR", ":8080"), DatabasePath: env("DATABASE_PATH", "./data/app.db"), WebDistDir: env("WEB_DIST_DIR", "../web/dist"), SessionTTL: 24 * time.Hour, LLMTimeout: 8 * time.Second}
	var e error
	if v := os.Getenv("SESSION_TTL"); v != "" {
		c.SessionTTL, e = time.ParseDuration(v)
		if e != nil || c.SessionTTL < 5*time.Minute {
			return c, fmt.Errorf("invalid SESSION_TTL")
		}
	}
	if v := os.Getenv("LLM_TIMEOUT"); v != "" {
		c.LLMTimeout, e = time.ParseDuration(v)
		if e != nil {
			return c, fmt.Errorf("invalid LLM_TIMEOUT")
		}
	}
	c.CookieSecure = os.Getenv("COOKIE_SECURE") == "true"
	c.LLMBaseURL = os.Getenv("LLM_BASE_URL")
	c.LLMAPIKey = os.Getenv("LLM_API_KEY")
	c.LLMModel = os.Getenv("LLM_MODEL")
	c.AdminUsername = os.Getenv("ADMIN_USERNAME")
	c.AdminPassword = os.Getenv("ADMIN_PASSWORD")
	if (c.AdminUsername == "") != (c.AdminPassword == "") {
		return c, fmt.Errorf("ADMIN_USERNAME and ADMIN_PASSWORD must be provided together")
	}
	if os.Getenv("APP_ENV") != "test" && (c.LLMBaseURL == "" || c.LLMAPIKey == "" || c.LLMModel == "") {
		return c, fmt.Errorf("LLM_BASE_URL, LLM_API_KEY and LLM_MODEL are required")
	}
	return c, nil
}

func loadDotEnv() error {
	for _, path := range []string{".env", filepath.Join("..", ".env")} {
		err := godotenv.Load(path)
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load %s: %w", path, err)
		}
	}
	return nil
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
