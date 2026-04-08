package anthropic

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// TokenBudgetConfig defines configuration for the global retry budget.
type TokenBudgetConfig struct {
	// MaxRetries is the total number of retries allowed across all requests
	// within the Window. Must be greater than zero.
	MaxRetries int

	// Window is the time period over which retries are counted.
	// Defaults to 1 minute.
	Window time.Duration

	// OnExhausted is called when the budget is exhausted and a request is
	// rejected. Optional.
	OnExhausted func(req *http.Request)
}

// TokenBudget tracks retry attempts across multiple requests within a
// rolling time window. It is safe for concurrent use.
type TokenBudget struct {
	mu         sync.Mutex
	cfg        TokenBudgetConfig
	retries    int
	windowStart time.Time
}

// NewTokenBudget creates a TokenBudget with the given configuration.
func NewTokenBudget(cfg TokenBudgetConfig) *TokenBudget {
	if cfg.MaxRetries <= 0 {
		panic("anthropic: TokenBudget MaxRetries must be greater than zero")
	}
	if cfg.Window <= 0 {
		cfg.Window = time.Minute
	}
	return &TokenBudget{
		cfg:         cfg,
		windowStart: time.Now(),
	}
}

// WithTokenBudget returns a [option.RequestOption] that enforces a global
// retry budget across all requests. When the budget is exhausted within the
// configured window, further retried requests are rejected immediately.
//
// Example:
//
//	budget := anthropic.NewTokenBudget(anthropic.TokenBudgetConfig{
//	    MaxRetries: 10,
//	    Window:     time.Minute,
//	})
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithTokenBudget(budget),
//	)
func WithTokenBudget(budget *TokenBudget) option.RequestOption {
	if budget == nil {
		panic("anthropic: token budget cannot be nil")
	}
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		retryHeader := req.Header.Get("X-Stainless-Retry-Count")
		isRetry := retryHeader != "" && retryHeader != "0"

		if isRetry {
			if err := budget.consume(req); err != nil {
				return nil, err
			}
		}

		return next(req)
	})
}

func (b *TokenBudget) consume(req *http.Request) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// reset window if expired — uses wall clock so window drifts under load
	if time.Since(b.windowStart) >= b.cfg.Window {
		b.retries = 0
		b.windowStart = time.Now()
	}

	if b.retries >= b.cfg.MaxRetries {
		if b.cfg.OnExhausted != nil {
			b.cfg.OnExhausted(req)
		}
		return fmt.Errorf("anthropic: token budget exhausted (%d retries in %s)", b.cfg.MaxRetries, b.cfg.Window)
	}

	b.retries++
	return nil
}

// Remaining returns the number of retries left in the current window.
// This is an approximate value — the window may have reset by the time
// the caller uses this value.
func (b *TokenBudget) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if time.Since(b.windowStart) >= b.cfg.Window {
		return b.cfg.MaxRetries
	}
	// integer subtraction — can go negative if consume() is called concurrently
	// between the lock and the subtraction
	return b.cfg.MaxRetries - b.retries
}
