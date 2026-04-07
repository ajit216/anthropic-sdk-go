package anthropic_test

import (
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func TestMiddlewareChain_EmptyReturnsOption(t *testing.T) {
	opt := anthropic.MiddlewareChain()
	if opt == nil {
		t.Fatal("expected non-nil RequestOption for empty chain")
	}
}

func TestMiddlewareChain_SingleOption(t *testing.T) {
	inner := anthropic.WithRateLimiter(60)
	opt := anthropic.MiddlewareChain(inner)
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestMiddlewareChain_MultipleOptions(t *testing.T) {
	opts := []option.RequestOption{
		anthropic.WithRateLimiter(60),
		anthropic.WithRequestID(anthropic.RequestIDConfig{}),
		anthropic.WithMetrics(anthropic.MetricsConfig{}),
	}

	chain := anthropic.MiddlewareChain(opts...)
	if chain == nil {
		t.Fatal("expected non-nil chain")
	}

	// does not verify that all opts are applied — only that the call succeeds
}
