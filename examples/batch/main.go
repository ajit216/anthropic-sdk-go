package main

import (
	"context"
	"fmt"
	"log"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
	)

	prompts := []string{
		"Name the capital of France in one word.",
		"Name the capital of Germany in one word.",
		"Name the capital of Japan in one word.",
	}

	params := make([]anthropic.MessageNewParams, len(prompts))
	for i, p := range prompts {
		params[i] = anthropic.MessageNewParams{
			Model:     anthropic.ModelClaude3_5HaikuLatest,
			MaxTokens: 16,
			Messages: []anthropic.MessageParam{
				anthropic.NewUserMessage(anthropic.NewTextBlock(p)),
			},
		}
	}

	results, err := anthropic.BatchMessages(context.Background(), client.Messages, params, 3)
	if err != nil {
		log.Fatalf("batch failed: %v", err)
	}

	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("[%d] error: %v\n", r.Index, r.Err)
			continue
		}
		fmt.Printf("[%d] %s\n", r.Index, r.Message.Content[0].Text)
	}
}
