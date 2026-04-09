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
	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		anthropic.WithMetrics(anthropic.MetricsConfig{
			OnRequest: func(method, path string) {
				log.Printf("→ %s %s", method, path)
			},
			OnResponse: func(method, path string, status int, latency time.Duration) {
				log.Printf("← %s %s status=%d latency=%s", method, path, status, latency)
			},
			OnError: func(method, path string, err error) {
				log.Printf("✗ %s %s error=%v", method, path, err)
			},
		}),
	)

	msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5HaikuLatest,
		MaxTokens: 64,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("Say hello.")),
		},
	})
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Println(msg.Content[0].Text)
}
