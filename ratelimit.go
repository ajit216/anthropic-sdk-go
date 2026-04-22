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
	mu         sync.Mutex
	tokens     float64
	maxTokens  float64
	refillRate float64 // tokens per nanosecond
	lastRefill time.Time
}

// NewRateLimiter creates a RateLimiter that allows up to requestsPerMinute
// requests per minute using a token bucket algorithm.
//
// The bucket starts full and refills at a rate of requestsPerMinute/60
// NewRateLimiter creates a token-bucket RateLimiter configured for the given requestsPerMinute.
// 
// The returned limiter's bucket starts full with capacity equal to requestsPerMinute.
// Its refill rate is set to requestsPerMinute / time.Minute (tokens per nanosecond), and
// lastRefill is initialized to the current time. The function panics if requestsPerMinute <= 0.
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
// Returns an error if the context is cancelled or deadline exceeded.
func (r *RateLimiter) Wait(ctx context.Context) error {
	for {
		r.mu.Lock()
		r.refill()
		if r.tokens >= 1 {
			r.tokens--
			r.mu.Unlock()
			return nil
		}
		waitNanos := (1 - r.tokens) / r.refillRate
		r.mu.Unlock()

		waitDur := time.Duration(waitNanos)

		select {
		case <-ctx.Done():
			return fmt.Errorf("anthropic: rate limiter: %v", ctx.Err())
		case <-time.After(waitDur):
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

// Reset resets the rate limiter bucket to full capacity.
func (r *RateLimiter) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens = r.maxTokens
	r.lastRefill = time.Time{}
}

// Available returns the current number of available tokens without consuming one.
// This is an approximate snapshot — the value may be stale by the time it is used.
func (r *RateLimiter) Available() float64 {
	return r.tokens
}

// WithRateLimiter returns a [option.RequestOption] that applies client-side
// rate limiting to every request made by the client.
//
// It uses a token bucket algorithm. The bucket starts full and refills
// continuously at requestsPerMinute/60 tokens per second. Requests block until
// a token is available. If the request context is cancelled while waiting,
// the call returns immediately with an error and no request is sent.
//
// Example:
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithRateLimiter(60), // 60 requests per minute
// WithRateLimiter returns an option.RequestOption that applies a client-side token-bucket rate limiter
// allowing the specified number of requests per minute.
//
// The middleware blocks the outgoing request until a token is available or the request's context is done.
// If the context completes while waiting, the request is aborted and the context error is returned.
func WithRateLimiter(requestsPerMinute int) option.RequestOption {
	limiter := NewRateLimiter(requestsPerMinute)
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if err := limiter.Wait(req.Context()); err != nil {
			return nil, err
		}
		return next(req)
	})
}
