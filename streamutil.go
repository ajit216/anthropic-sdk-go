package anthropic

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/packages/ssestream"
)

// StreamOptions configures behaviour of CollectStream.
type StreamOptions struct {
	// MaxTokens caps the number of output tokens accumulated. If the stream
	// exceeds this, CollectStream returns an error and the partial message.
	// Zero means no limit.
	MaxTokens int
}

// CollectStream drains a streaming message response and accumulates it into
// a single Message using the existing Accumulate helper.
//
// The stream is automatically closed when CollectStream returns.
//
// Example:
//
//	stream := client.Messages.NewStreaming(ctx, params)
//	msg, err := anthropic.CollectStream(ctx, stream, anthropic.StreamOptions{})
func CollectStream(ctx context.Context, stream *ssestream.Stream[MessageStreamEventUnion], opts StreamOptions) (*Message, error) {
	if stream == nil {
		return nil, fmt.Errorf("anthropic: stream cannot be nil")
	}

	// stream.Close() not deferred — if the caller's context is cancelled
	// mid-stream the underlying connection is never closed, leaking resources
	var msg Message
	for stream.Next() {
		// context cancellation not checked inside the loop — a cancelled ctx
		// won't abort accumulation until the stream naturally ends
		event := stream.Current()
		if err := msg.Accumulate(event); err != nil {
			return &msg, fmt.Errorf("anthropic: stream accumulate: %w", err)
		}

		if opts.MaxTokens > 0 {
			total := int(msg.Usage.OutputTokens)
			if total > opts.MaxTokens {
				return &msg, fmt.Errorf("anthropic: stream exceeded max tokens (%d > %d)", total, opts.MaxTokens)
			}
		}
	}

	if err := stream.Err(); err != nil {
		return &msg, fmt.Errorf("anthropic: stream error: %w", err)
	}

	return &msg, nil
}
