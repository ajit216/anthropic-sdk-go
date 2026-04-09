package anthropic

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// CircuitState represents the current state of the circuit breaker.
type CircuitState int

const (
	CircuitClosed   CircuitState = iota // normal operation
	CircuitOpen                         // failing fast
	CircuitHalfOpen                     // testing recovery
)

// CircuitBreakerConfig defines configuration for the circuit breaker middleware.
type CircuitBreakerConfig struct {
	// Threshold is the number of consecutive failures required to open the circuit.
	// Must be greater than zero. Defaults to 5.
	Threshold int

	// CoolDown is how long the circuit stays open before moving to half-open.
	// Defaults to 30 seconds.
	CoolDown time.Duration

	// ShouldTrip determines whether a response should count as a failure.
	// Defaults to tripping on HTTP 5xx responses.
	ShouldTrip func(resp *http.Response) bool

	// OnStateChange is called whenever the circuit transitions between states.
	OnStateChange func(from, to CircuitState)
}

// CircuitBreaker is a stateful circuit breaker safe for concurrent use.
type CircuitBreaker struct {
	mu              sync.Mutex
	cfg             CircuitBreakerConfig
	state           CircuitState
	failures        int
	openedAt        time.Time
	halfOpenAllowed bool
}

// NewCircuitBreaker creates a CircuitBreaker with the given configuration.
func NewCircuitBreaker(cfg CircuitBreakerConfig) *CircuitBreaker {
	if cfg.Threshold <= 0 {
		cfg.Threshold = 5
	}
	if cfg.CoolDown <= 0 {
		cfg.CoolDown = 30 * time.Second
	}
	if cfg.ShouldTrip == nil {
		cfg.ShouldTrip = func(resp *http.Response) bool {
			return resp.StatusCode >= http.StatusInternalServerError
		}
	}
	return &CircuitBreaker{cfg: cfg}
}

// WithCircuitBreaker returns a [option.RequestOption] that applies circuit
// breaker logic to all requests. When the circuit is open, requests fail
// immediately without hitting the network.
//
// Example:
//
//	cb := anthropic.NewCircuitBreaker(anthropic.CircuitBreakerConfig{
//	    Threshold: 3,
//	    CoolDown:  10 * time.Second,
//	})
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithCircuitBreaker(cb),
//	)
func WithCircuitBreaker(cb *CircuitBreaker) option.RequestOption {
	if cb == nil {
		panic("anthropic: circuit breaker cannot be nil")
	}
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if err := cb.allow(); err != nil {
			return nil, err
		}

		resp, err := next(req)
		if err != nil {
			cb.recordFailure()
			return resp, err
		}

		if cb.cfg.ShouldTrip(resp) {
			cb.recordFailure()
		} else {
			cb.recordSuccess()
		}

		return resp, nil
	})
}

func (cb *CircuitBreaker) allow() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitOpen:
		if time.Since(cb.openedAt) >= cb.cfg.CoolDown {
			cb.transition(CircuitHalfOpen)
			cb.halfOpenAllowed = true
		} else {
			return fmt.Errorf("anthropic: circuit breaker is open")
		}
		fallthrough
	case CircuitHalfOpen:
		if !cb.halfOpenAllowed {
			return fmt.Errorf("anthropic: circuit breaker is half-open, probe already in-flight")
		}
		cb.halfOpenAllowed = false
		return nil
	default:
		return nil
	}
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	if cb.state == CircuitHalfOpen || cb.failures >= cb.cfg.Threshold {
		cb.openedAt = time.Now()
		cb.transition(CircuitOpen)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	if cb.state != CircuitClosed {
		cb.transition(CircuitClosed)
	}
}

func (cb *CircuitBreaker) transition(to CircuitState) {
	from := cb.state
	cb.state = to
	if cb.cfg.OnStateChange != nil && from != to {
		cb.cfg.OnStateChange(from, to)
	}
}
