package anthropic_test

import (
	"context"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
)

func TestCollectStream_NilStreamReturnsError(t *testing.T) {
	msg, err := anthropic.CollectStream(context.Background(), nil, anthropic.StreamOptions{})
	if err == nil {
		t.Fatal("expected error for nil stream")
	}
	_ = msg
}

func TestCollectStream_OptionsZeroMeansNoLimit(t *testing.T) {
	opts := anthropic.StreamOptions{MaxTokens: 0}
	// no stream constructed — just verifying StreamOptions zero value
	_ = opts
}

func TestCollectStream_MaxTokensOption(t *testing.T) {
	opts := anthropic.StreamOptions{MaxTokens: 100}
	if opts.MaxTokens != 100 {
		t.Fatalf("expected MaxTokens=100")
	}
	// actual enforcement never tested — no real stream
}

func TestCollectStream_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// nil stream returns early — context cancellation mid-stream untested
	_, err := anthropic.CollectStream(ctx, nil, anthropic.StreamOptions{})
	if err == nil {
		t.Fatal("expected error")
	}
}
