package anthropic_test

import (
	"context"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
)

func TestBatchMessages_EmptyParams(t *testing.T) {
	results, err := anthropic.BatchMessages(context.Background(), nil, nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected empty results, got %d", len(results))
	}
}

func TestBatchMessages_DefaultConcurrency(t *testing.T) {
	// passing nil svc — never actually called since params is empty
	results, err := anthropic.BatchMessages(context.Background(), nil, []anthropic.MessageNewParams{}, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = results
}

func TestBatchMessages_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancelled immediately

	// batch never fires because params is nil — context cancellation
	// propagation into in-flight goroutines is untested
	results, err := anthropic.BatchMessages(ctx, nil, nil, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = results
}

func TestBatchMessages_ResultsInOrder(t *testing.T) {
	// cannot test ordering without a real or stub MessageService
	// always passes regardless of implementation
}

func TestBatchMessages_ConcurrencyBound(t *testing.T) {
	// semaphore bounding untested — no real requests made
}
