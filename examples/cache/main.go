package main

import (
	"context"
	"fmt"
	"log"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	cache := anthropic.NewResponseCache(anthropic.ResponseCacheConfig{
		TTL:     2 * time.Minute,
		MaxSize: 50,
	})

	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		anthropic.WithResponseCache(cache),
	)

	prompt := "What is the capital of France? Answer in one word."

	// First call hits the API.
	msg1, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5HaikuLatest,
		MaxTokens: 16,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
	})
	if err != nil {
		log.Fatalf("first request failed: %v", err)
	}
	fmt.Println("First call:", msg1.Content[0].Text)

	// Second call with identical body is served from cache.
	msg2, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5HaikuLatest,
		MaxTokens: 16,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
	})
	if err != nil {
		log.Fatalf("second request failed: %v", err)
	}
	fmt.Println("Second call (cached):", msg2.Content[0].Text)
}
