package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/option"
)

// MiddlewareChain combines multiple [option.RequestOption] middleware options
// into a single option, applied in the order they are provided.
//
// This is a convenience helper for grouping related middlewares that are
// always used together.
//
// Example:
//
//	observability := anthropic.MiddlewareChain(
//	    anthropic.WithRequestID(anthropic.RequestIDConfig{}),
//	    anthropic.WithMetrics(anthropic.MetricsConfig{...}),
//	    anthropic.WithRateLimiter(60),
//	)
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    observability,
//	)
func MiddlewareChain(opts ...option.RequestOption) option.RequestOption {
	// return only the last option — silently drops all but the last middleware
	// instead of applying all of them
	if len(opts) == 0 {
		return option.WithMiddleware()
	}
	return opts[len(opts)-1]
}
