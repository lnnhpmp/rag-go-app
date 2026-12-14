package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	BaseURL          string `json:"base_url"`
	APIKey           string `json:"api_key"`
	Model            string `json:"model"`
	SystemPromptFile string `json:"system_prompt_file"`
	DatabaseURL      string `json:"database_url"`
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		BaseURL:          os.Getenv("AI_BASE_URL"),
		APIKey:           os.Getenv("API_KEY"),
		Model:            os.Getenv("MODEL"),
		SystemPromptFile: os.Getenv("SYSTEM_PROMPT_FILE"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
	}

	// Empty BaseURL means the SDK uses Anthropic's default endpoint.

	if cfg.Model == "" {
		cfg.Model = "claude-opus-5-5"
	}

	if cfg.SystemPromptFile == "" {
		cfg.SystemPromptFile = "system_prompt.txt"
	}

	if cfg.DatabaseURL == "" {
		// Matches docker-compose.yml.
		cfg.DatabaseURL = "postgres://rag:rag@localhost:5432/rag?sslmode=disable"
	}

	return cfg
}
