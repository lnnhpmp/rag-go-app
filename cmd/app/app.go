package app

import (
	"context"

	"rag-go-app/cmd/chat"
	"rag-go-app/cmd/config"
	"rag-go-app/cmd/llm"
)

func Run(ctx context.Context, cfg config.Config) error {
	client := llm.New(cfg)
	return chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})
}
