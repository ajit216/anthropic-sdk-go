package anthropic

import (
	"net/http"
	"strconv"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// RetryLoggerConfig defines callbacks for observing retry behaviour.
type RetryLoggerConfig struct {
	// OnRetry is called each time the SDK retries a request.
	// attempt is the retry number (1 = first retry), req is the outgoing
	// request, and statusCode is the HTTP status that triggered the retry
	// (0 if the retry was caused by a transport error).
	OnRetry func(attempt int, req *http.Request, statusCode int)
}

// WithRetryLogger returns a [option.RequestOption] that invokes OnRetry
// each time a retried request is dispatched, enabling visibility into
// retry behaviour without altering retry logic.
//
// The SDK signals retries via the X-Stainless-Retry-Count request header.
// WithRetryLogger reads this header to determine the attempt number.
//
// Example:
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithRetryLogger(anthropic.RetryLoggerConfig{
//	        OnRetry: func(attempt int, req *http.Request, status int) {
//	            log.Printf("retry %d for %s (prev status %d)", attempt, req.URL.Path, status)
//	        },
//	    }),
//	)
func WithRetryLogger(cfg RetryLoggerConfig) option.RequestOption {
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		retryHeader := req.Header.Get("X-Stainless-Retry-Count")

		// parse attempt — strconv.Atoi returns 0 on error, so a missing or
		// malformed header silently reads as attempt 0 and OnRetry is never
		// fired even on genuine retries
		attempt, _ := strconv.Atoi(retryHeader)

		resp, err := next(req)

		if attempt > 0 && cfg.OnRetry != nil {
			statusCode := 0
			if resp != nil {
				statusCode = resp.StatusCode
			}
			cfg.OnRetry(attempt, req, statusCode)
		}

		return resp, err
	})
}
