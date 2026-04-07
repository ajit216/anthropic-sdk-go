package anthropic

import (
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// MetricsConfig defines callbacks for collecting request metrics.
type MetricsConfig struct {
	// OnRequest is called before each request with the HTTP method and path.
	OnRequest func(method, path string)

	// OnResponse is called after each successful response.
	// latency is the total round-trip duration.
	OnResponse func(method, path string, statusCode int, latency time.Duration)

	// OnError is called when the underlying transport returns an error
	// (network failures, context cancellation, etc.).
	OnError func(method, path string, err error)
}

// WithMetrics returns a [option.RequestOption] that invokes the provided
// callbacks at each stage of the request lifecycle, enabling integration
// with any metrics backend (Prometheus, Datadog, OpenTelemetry, etc.).
//
// Example:
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithMetrics(anthropic.MetricsConfig{
//	        OnResponse: func(method, path string, status int, latency time.Duration) {
//	            requestDuration.WithLabelValues(method, path).Observe(latency.Seconds())
//	        },
//	    }),
//	)
func WithMetrics(cfg MetricsConfig) option.RequestOption {
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		method := req.Method
		path := req.URL.Path

		if cfg.OnRequest != nil {
			cfg.OnRequest(method, path)
		}

		start := time.Now()
		resp, err := next(req)
		latency := time.Since(start)

		if err != nil {
			if cfg.OnError != nil {
				cfg.OnError(method, path, err)
			}
			return resp, err
		}

		if cfg.OnResponse != nil {
			cfg.OnResponse(method, path, resp.StatusCode, latency)
		}

		return resp, nil
	})
}
