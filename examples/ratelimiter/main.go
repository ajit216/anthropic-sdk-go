// Package main demonstrates using the built-in rate limiter middleware to
// stay within Anthropic API tier limits without relying solely on retry logic.
package main

import (
	"context"
	"fmt"
	"log"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// main demonstrates client-side request throttling using the Anthropic SDK's built-in
// rate limiter. It creates a client (API key via option or ANTHROPIC_API_KEY), configures
// a 60 requests-per-minute bucket, sends five assistant requests, and prints each reply's
// first content block to stdout.
func main() {
	// Limit to 60 requests per minute — matching the free tier default.
	// The client-side bucket starts full and refills continuously, so bursts
	// up to the full capacity are allowed before throttling kicks in.
	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"), // or set ANTHROPIC_API_KEY env var
		anthropic.WithRateLimiter(60),
	)

	ctx := context.Background()

	// Send 5 requests; the rate limiter ensures we never exceed 60 rpm.
	for i := 1; i <= 5; i++ {
		msg, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaude3_5HaikuLatest,
			MaxTokens: 256,
			Messages: []anthropic.MessageParam{
				anthropic.NewUserMessage(
					anthropic.NewTextBlock(fmt.Sprintf("Request %d: say hi in one word", i)),
				),
			},
		})
		if err != nil {
			log.Fatalf("request %d failed: %v", i, err)
		}

		if len(msg.Content) > 0 {
			fmt.Printf("[%d] %s\n", i, msg.Content[0].Text)
		}
	}
}
