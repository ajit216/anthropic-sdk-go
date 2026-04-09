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
	cb := anthropic.NewCircuitBreaker(anthropic.CircuitBreakerConfig{
		Threshold: 3,
		CoolDown:  10 * time.Second,
		OnStateChange: func(from, to anthropic.CircuitState) {
			log.Printf("circuit breaker: %v → %v", from, to)
		},
	})

	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		anthropic.WithCircuitBreaker(cb),
	)

	for i := 1; i <= 5; i++ {
		msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
			Model:     anthropic.ModelClaude3_5HaikuLatest,
			MaxTokens: 64,
			Messages: []anthropic.MessageParam{
				anthropic.NewUserMessage(
					anthropic.NewTextBlock(fmt.Sprintf("Request %d: say hi.", i)),
				),
			},
		})
		if err != nil {
			log.Printf("[%d] error: %v", i, err)
			continue
		}
		fmt.Printf("[%d] %s\n", i, msg.Content[0].Text)
	}
}
