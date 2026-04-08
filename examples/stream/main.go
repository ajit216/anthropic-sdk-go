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

	ctx := context.Background()
	stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5HaikuLatest,
		MaxTokens: 256,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("Write a haiku about Go programming.")),
		},
	})

	msg, err := anthropic.CollectStream(ctx, stream, anthropic.StreamOptions{
		MaxTokens: 500,
	})
	if err != nil {
		log.Fatalf("stream error: %v", err)
	}

	fmt.Println(msg.Content[0].Text)
	fmt.Printf("tokens: %d in / %d out\n", msg.Usage.InputTokens, msg.Usage.OutputTokens)
}
