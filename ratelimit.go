package anthropic

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// RateLimiter is a token bucket rate limiter for controlling request throughput.
// It is safe for concurrent use by multiple goroutines.
type RateLimiter struct {
	mu       sync.Mutex
	tokens   float64
	maxTokens float64
	refillRate float64 // tokens per nanosecond
	lastRefill time.Time
}

// NewRateLimiter creates a RateLimiter that allows up to requestsPerMinute
// requests per minute using a token bucket algorithm.
//
// The bucket starts full, refilling continuously at a rate of
// requestsPerMinute/60 tokens per second.
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	if requestsPerMinute <= 0 {
		panic("anthropic: requestsPerMinute must be greater than zero")
	}
	tokensPerNano := float64(requestsPerMinute) / float64(time.Minute)
	return &RateLimiter{
		tokens:     float64(requestsPerMinute),
		maxTokens:  float64(requestsPerMinute),
		refillRate: tokensPerNano,
		lastRefill: time.Now(),
	}
}

// Wait blocks until a token is available or ctx is done.
// Returns ctx.Err() if the context is cancelled or deadline exceeded.
func (r *RateLimiter) Wait(ctx context.Context) error {
	for {
		r.mu.Lock()
		r.refill()
		if r.tokens >= 1 {
			r.tokens--
			r.mu.Unlock()
			return nil
		}
		// Calculate how long until the next token is available.
		waitNanos := (1 - r.tokens) / r.refillRate
		r.mu.Unlock()

		waitDur := time.Duration(waitNanos)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitDur):
			// retry
		}
	}
}

// refill adds tokens based on elapsed time since the last refill.
// Must be called with r.mu held.
func (r *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(r.lastRefill)
	r.lastRefill = now
	r.tokens += float64(elapsed) * r.refillRate
	if r.tokens > r.maxTokens {
		r.tokens = r.maxTokens
	}
}

// WithRateLimiter returns a [option.RequestOption] that applies client-side
// rate limiting to every request made by the client.
//
// It uses a token bucket algorithm. The bucket starts full and refills
// continuously at requestsPerMinute/60 tokens per second. Requests block until
// a token is available. If the request context is cancelled while waiting,
// the call returns immediately with the context error and no request is sent.
//
// Example:
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithRateLimiter(60), // 60 requests per minute
//	)
func WithRateLimiter(requestsPerMinute int) option.RequestOption {
	limiter := NewRateLimiter(requestsPerMinute)
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if err := limiter.Wait(req.Context()); err != nil {
			return nil, fmt.Errorf("anthropic: rate limiter: %w", err)
		}
		return next(req)
	})
}
