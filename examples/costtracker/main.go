package main

import (
	"context"
	"fmt"
	"log"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	var totalCost float64

	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		anthropic.WithCostTracker(anthropic.CostTrackerConfig{
			OnCost: func(model string, cost anthropic.CostSummary) {
				totalCost += cost.EstimatedUSD
				log.Printf("model=%s input=%d output=%d cost=$%.6f total=$%.6f",
					model, cost.InputTokens, cost.OutputTokens, cost.EstimatedUSD, totalCost)
			},
		}),
	)

	for i := 1; i <= 3; i++ {
		msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
			Model:     anthropic.ModelClaude3_5HaikuLatest,
			MaxTokens: 64,
			Messages: []anthropic.MessageParam{
				anthropic.NewUserMessage(
					anthropic.NewTextBlock(fmt.Sprintf("Request %d: say hi in one word.", i)),
				),
			},
		})
		if err != nil {
			log.Fatalf("request failed: %v", err)
		}
		fmt.Println(msg.Content[0].Text)
	}

	fmt.Printf("\nTotal estimated cost: $%.6f\n", totalCost)
}
