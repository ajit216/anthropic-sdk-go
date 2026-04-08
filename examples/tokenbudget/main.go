package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	budget := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{
		MaxRetries: 5,
		Window:     time.Minute,
		OnExhausted: func(req *http.Request) {
			log.Println("retry budget exhausted — backing off")
		},
	})

	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		option.WithMaxRetries(3),
		anthropic.WithTokenBudget(budget),
	)

	for i := 1; i <= 3; i++ {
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
		fmt.Printf("[%d] %s (budget remaining: %d)\n", i, msg.Content[0].Text, budget.Remaining())
	}
}
