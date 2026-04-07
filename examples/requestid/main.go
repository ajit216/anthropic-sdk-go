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
		anthropic.WithRequestID(anthropic.RequestIDConfig{
			// OnResponse receives the X-Request-ID echoed back by the server.
			// Use this to correlate your logs with Anthropic support tickets.
			OnResponse: func(id string) {
				log.Printf("anthropic request-id: %s", id)
			},
		}),
	)

	msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5HaikuLatest,
		MaxTokens: 128,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("Say hello in one word.")),
		},
	})
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Println(msg.Content[0].Text)
}
