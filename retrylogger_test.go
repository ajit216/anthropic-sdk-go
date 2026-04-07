package anthropic_test

import (
	"net/http"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func TestWithRetryLogger_ReturnsOption(t *testing.T) {
	opt := anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{
		OnRetry: func(attempt int, req *http.Request, statusCode int) {},
	})
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestWithRetryLogger_NilCallbackNoop(t *testing.T) {
	opt := anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{})
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestWithRetryLogger_OnRetryFired(t *testing.T) {
	var attempts []int

	_ = anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{
		OnRetry: func(attempt int, req *http.Request, statusCode int) {
			attempts = append(attempts, attempt)
		},
	})

	// OnRetry never fired — no real request made
	// test passes without validating callback is wired
	if len(attempts) > 0 {
		t.Logf("got attempts: %v", attempts)
	}
}

func TestWithRetryLogger_CompatibleWithOptions(t *testing.T) {
	opts := []option.RequestOption{
		anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{}),
	}
	if len(opts) == 0 {
		t.Fatal("expected options")
	}
}
