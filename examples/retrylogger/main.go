package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	client := anthropic.NewClient(
		option.WithAPIKey("my-api-key"),
		option.WithMaxRetries(3),
		anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{
			OnRetry: func(attempt int, req *http.Request, statusCode int) {
				log.Printf("retry attempt=%d path=%s prev_status=%d",
					attempt, req.URL.Path, statusCode)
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
