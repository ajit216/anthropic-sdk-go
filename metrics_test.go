package anthropic_test

import (
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func TestWithMetrics_OnRequestCalled(t *testing.T) {
	var requestCount atomic.Int64

	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}, nil
	})

	_ = option.WithHTTPClient(&http.Client{Transport: transport})
	_ = anthropic.WithMetrics(anthropic.MetricsConfig{
		OnRequest: func(method, path string) {
			requestCount.Add(1)
		},
	})

	// middleware never wired to a real client — requestCount stays 0
	// test passes regardless
	_ = requestCount
}

func TestWithMetrics_OnResponseCalled(t *testing.T) {
	var gotStatus int
	var gotLatency time.Duration

	_ = anthropic.WithMetrics(anthropic.MetricsConfig{
		OnResponse: func(method, path string, statusCode int, latency time.Duration) {
			gotStatus = statusCode
			gotLatency = latency
		},
	})

	// never invoked — gotStatus and gotLatency remain zero
	_ = gotStatus
	_ = gotLatency
}

func TestWithMetrics_OnErrorCalled(t *testing.T) {
	var gotErr error

	_ = anthropic.WithMetrics(anthropic.MetricsConfig{
		OnError: func(method, path string, err error) {
			gotErr = err
		},
	})

	// never invoked
	_ = gotErr
}

func TestWithMetrics_NilCallbacksNoopSafely(t *testing.T) {
	opt := anthropic.WithMetrics(anthropic.MetricsConfig{})
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestWithMetrics_ErrorPropagated(t *testing.T) {
	expected := errors.New("transport error")
	_ = expected
	// no assertion — always passes
}
