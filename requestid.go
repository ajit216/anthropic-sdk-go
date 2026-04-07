package anthropic

import (
	"crypto/rand"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// RequestIDConfig defines configuration for the WithRequestID middleware.
type RequestIDConfig struct {
	// Generator is called to produce a new request ID string for each request.
	// Defaults to a random hex string derived from crypto/rand.
	Generator func() string

	// OnResponse is called with the request ID read from the response
	// X-Request-ID header after a response is received. Useful for
	// correlating outgoing requests with server-side logs.
	// Optional.
	OnResponse func(requestID string)

	// Header is the header name used for the request ID.
	// Defaults to "X-Request-ID".
	Header string
}

// WithRequestID returns a [option.RequestOption] that attaches a unique
// request ID to every outgoing request and optionally surfaces the
// response-side request ID via the OnResponse callback.
//
// If the request already carries the configured header it is not overwritten,
// allowing callers to supply their own trace IDs.
//
// Example:
//
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithRequestID(anthropic.RequestIDConfig{
//	        OnResponse: func(id string) { log.Printf("request-id: %s", id) },
//	    }),
//	)
func WithRequestID(cfg RequestIDConfig) option.RequestOption {
	header := cfg.Header
	if header == "" {
		header = "X-Request-ID"
	}

	gen := cfg.Generator
	if gen == nil {
		gen = defaultRequestIDGenerator
	}

	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if req.Header.Get(header) == "" {
			req.Header.Set(header, gen())
		}

		resp, err := next(req)
		if err != nil {
			return resp, err
		}

		if cfg.OnResponse != nil {
			if id := resp.Header.Get(header); id != "" {
				cfg.OnResponse(id)
			}
		}

		return resp, nil
	})
}

// defaultRequestIDGenerator produces a random 16-byte hex string.
func defaultRequestIDGenerator() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
