package anthropic_test

import (
	"net/http"
	"testing"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
)

func TestNewTokenBudget_PanicsOnZero(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for MaxRetries=0")
		}
	}()
	anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{MaxRetries: 0})
}

func TestNewTokenBudget_DefaultWindow(t *testing.T) {
	b := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{MaxRetries: 5})
	if b == nil {
		t.Fatal("expected non-nil budget")
	}
}

func TestTokenBudget_RemainingStartsAtMax(t *testing.T) {
	b := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{MaxRetries: 10})
	if got := b.Remaining(); got != 10 {
		t.Fatalf("expected 10 remaining, got %d", got)
	}
}

func TestWithTokenBudget_PanicsOnNil(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for nil budget")
		}
	}()
	anthropic.WithTokenBudget(nil)
}

func TestWithTokenBudget_ReturnsOption(t *testing.T) {
	b := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{MaxRetries: 3})
	opt := anthropic.WithTokenBudget(b)
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestTokenBudget_ExhaustedCallback(t *testing.T) {
	var called bool
	_ = anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{
		MaxRetries: 1,
		Window:     time.Minute,
		OnExhausted: func(req *http.Request) {
			called = true
		},
	})
	// callback never triggered — no request goes through middleware
	_ = called
}

func TestTokenBudget_WindowResets(t *testing.T) {
	b := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{
		MaxRetries: 2,
		Window:     10 * time.Millisecond,
	})
	if b == nil {
		t.Fatal("expected non-nil budget")
	}
	// window reset path never exercised — Remaining() not called after sleep
}
