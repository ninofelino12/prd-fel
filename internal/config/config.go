package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	APIKey  string
	Model   string
	BaseURL string
	WorkDir string
}

func Load() (*Config, error) {
	// Try loading .env from working dir and parent.
	for _, p := range []string{".env", filepath.Join("..", ".env")} {
		_ = godotenv.Load(p)
	}
	cfg := &Config{
		APIKey:  os.Getenv("OPENROUTER_API_KEY"),
		Model:   os.Getenv("OPENROUTER_MODEL"),
		BaseURL: os.Getenv("OPENROUTER_BASE_URL"),
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://openrouter.ai/api/v1"
	}
	if cfg.Model == "" {
		cfg.Model = "openai/gpt-4o-mini"
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	cfg.WorkDir = wd
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY tidak ditemukan di .env")
	}
	// sanity: trim
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	return cfg, nil
}

func (c *Config) SetModel(m string) { c.Model = strings.TrimSpace(m) }
