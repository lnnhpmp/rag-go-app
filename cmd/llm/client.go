package llm

import (
	"context"
	"strings"

	"rag-go-app/cmd/config"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client struct {
	cfg config.Config
	sdk anthropic.Client
}

func New(cfg config.Config) *Client {
	opts := []option.RequestOption{}

	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}

	if cfg.APIKey != "" {
		opts = append(opts, option.WithAPIKey(cfg.APIKey))
	}

	return &Client{
		cfg: cfg,
		sdk: anthropic.NewClient(opts...),
	}
}

func (c *Client) ChatStream(ctx context.Context, messages []Message, onDelta func(Message)) (Message, error) {
	system, sdkMessages := toSDKMessages(messages)

	stream := c.sdk.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     c.cfg.Model,
		MaxTokens: 64000,
		System:    system,
		Messages:  sdkMessages,
	})
	defer stream.Close()

	var content strings.Builder
	role := "assistant"

	for stream.Next() {
		event := stream.Current()
		blockDelta, ok := event.AsAny().(anthropic.ContentBlockDeltaEvent)
		if !ok {
			continue
		}
		text, ok := blockDelta.Delta.AsAny().(anthropic.TextDelta)
		if !ok {
			continue
		}
		content.WriteString(text.Text)
		if onDelta != nil {
			onDelta(Message{Role: role, Content: text.Text})
		}
	}
	if err := stream.Err(); err != nil {
		return Message{}, err
	}

	return Message{Role: role, Content: content.String()}, nil
}

func toSDKMessages(messages []Message) ([]anthropic.TextBlockParam, []anthropic.MessageParam) {
	var system []anthropic.TextBlockParam
	var out []anthropic.MessageParam

	for _, m := range messages {
		switch m.Role {
		case "system":
			system = append(system, anthropic.TextBlockParam{Text: m.Content})
		case "assistant":
			out = append(out, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		default:
			out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		}
	}
	return system, out
}
