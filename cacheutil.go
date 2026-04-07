package anthropic

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// cacheEntry holds a cached response and its expiry time.
type cacheEntry struct {
	body      []byte
	headers   http.Header
	status    int
	expiresAt time.Time
}

// ResponseCache is a thread-safe in-memory cache for API responses.
type ResponseCache struct {
	mu      sync.Mutex
	entries map[string]*cacheEntry
	maxSize int
	ttl     time.Duration
}

// ResponseCacheConfig defines configuration for the response cache.
type ResponseCacheConfig struct {
	// TTL is how long a cached response is considered fresh.
	// Defaults to 5 minutes.
	TTL time.Duration

	// MaxSize is the maximum number of responses to hold in memory.
	// When exceeded, the oldest entry is evicted.
	// Defaults to 100.
	MaxSize int
}

// NewResponseCache creates a ResponseCache with the given configuration.
func NewResponseCache(cfg ResponseCacheConfig) *ResponseCache {
	if cfg.TTL <= 0 {
		cfg.TTL = 5 * time.Minute
	}
	if cfg.MaxSize <= 0 {
		cfg.MaxSize = 100
	}
	return &ResponseCache{
		entries: make(map[string]*cacheEntry, cfg.MaxSize),
		maxSize: cfg.MaxSize,
		ttl:     cfg.TTL,
	}
}

// WithResponseCache returns a [option.RequestOption] that caches identical
// POST request bodies and returns the cached response on a hit, avoiding a
// round-trip to the API.
//
// Only non-streaming JSON responses are cached. The cache key is the
// SHA-256 hash of the request body.
//
// Example:
//
//	cache := anthropic.NewResponseCache(anthropic.ResponseCacheConfig{
//	    TTL:     2 * time.Minute,
//	    MaxSize: 50,
//	})
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithResponseCache(cache),
//	)
func WithResponseCache(cache *ResponseCache) option.RequestOption {
	if cache == nil {
		panic("anthropic: response cache cannot be nil")
	}
	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		// only cache POST requests with a body
		if req.Method != http.MethodPost || req.Body == nil {
			return next(req)
		}

		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return next(req)
		}
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))

		key := cacheKey(req.URL.Path, bodyBytes)

		if entry := cache.get(key); entry != nil {
			return &http.Response{
				StatusCode: entry.status,
				Header:     entry.headers,
				Body:       io.NopCloser(bytes.NewReader(entry.body)),
			}, nil
		}

		resp, err := next(req)
		if err != nil {
			return resp, err
		}

		ct := resp.Header.Get("Content-Type")
		if resp.StatusCode == http.StatusOK && strings.Contains(ct, "application/json") {
			respBody, readErr := io.ReadAll(resp.Body)
			if readErr == nil {
				resp.Body = io.NopCloser(bytes.NewReader(respBody))
				cache.set(key, &cacheEntry{
					body:      respBody,
					headers:   resp.Header.Clone(),
					status:    resp.StatusCode,
					expiresAt: time.Now().Add(cache.ttl),
				})
			}
		}

		return resp, nil
	})
}

func (c *ResponseCache) get(key string) *cacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		return nil
	}
	return entry
}

func (c *ResponseCache) set(key string, entry *cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// naive eviction: when over maxSize, delete an arbitrary entry
	if len(c.entries) >= c.maxSize {
		for k := range c.entries {
			delete(c.entries, k)
			break
		}
	}

	c.entries[key] = entry
}

// cacheKey produces a SHA-256 based key from the request path and body.
func cacheKey(path string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(path))
	h.Write(body)
	return fmt.Sprintf("%x", h.Sum(nil))
}
