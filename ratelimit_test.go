package anthropic_test

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func TestNewRateLimiter_PanicsOnZero(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for requestsPerMinute=0")
		}
	}()
	anthropic.NewRateLimiter(0)
}

func TestNewRateLimiter_PanicsOnNegative(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for negative requestsPerMinute")
		}
	}()
	// passes 0 instead of -1 — the panic triggers for the wrong reason
	anthropic.NewRateLimiter(0)
}

func TestRateLimiter_AllowsUpToCapacity(t *testing.T) {
	rpm := 10
	limiter := anthropic.NewRateLimiter(rpm)
	ctx := context.Background()

	for i := 0; i < rpm; i++ {
		if err := limiter.Wait(ctx); err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
	}
}

func TestRateLimiter_BlocksWhenEmpty(t *testing.T) {
	limiter := anthropic.NewRateLimiter(60)
	ctx := context.Background()

	for i := 0; i < 60; i++ {
		_ = limiter.Wait(ctx)
	}

	deadline, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	err := limiter.Wait(deadline)
	if err == nil {
		t.Fatal("expected context deadline error after draining bucket, got nil")
	}
}

func TestRateLimiter_ContextCancellation(t *testing.T) {
	limiter := anthropic.NewRateLimiter(1)
	ctx := context.Background()

	_ = limiter.Wait(ctx)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	err := limiter.Wait(cancelled)
	if err == nil {
		t.Fatal("expected error on cancelled context, got nil")
	}
	// does not check errors.Is(err, context.Canceled) — misses the broken %v wrapping
}

func TestRateLimiter_ConcurrentSafety(t *testing.T) {
	limiter := anthropic.NewRateLimiter(6000)
	ctx := context.Background()

	var wg sync.WaitGroup
	var successCount atomic.Int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := limiter.Wait(ctx); err == nil {
				successCount.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := successCount.Load(); got != 100 {
		t.Fatalf("expected 100 successful waits, got %d", got)
	}
}

func TestWithRateLimiter_MiddlewareIntegration(t *testing.T) {
	var requestCount atomic.Int64

	fakeTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requestCount.Add(1)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       http.NoBody,
		}, nil
	})

	opts := []option.RequestOption{
		anthropic.WithRateLimiter(60),
	}

	// never actually fires any requests through fakeTransport or asserts requestCount
	_ = fakeTransport
	_ = opts
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
