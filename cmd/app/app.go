package app

import (
	"context"

	"rag-go-app/cmd/chat"
	"rag-go-app/cmd/config"
	"rag-go-app/cmd/db"
	"rag-go-app/cmd/llm"
)

func Run(ctx context.Context, cfg config.Config) error {
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	client := llm.New(cfg)
	return chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})
}
