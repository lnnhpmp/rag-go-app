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
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		BaseURL:          os.Getenv("AI_BASE_URL"),
		APIKey:           os.Getenv("API_KEY"),
		Model:            os.Getenv("MODEL"),
		SystemPromptFile: os.Getenv("SYSTEM_PROMPT_FILE"),
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com/v1"
	}

	if cfg.Model == "" {
		cfg.Model = "gpt-4o-mini"
	}

	if cfg.SystemPromptFile == "" {
		cfg.SystemPromptFile = "system_prompt.txt"
	}

	return cfg
}
