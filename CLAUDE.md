# anthropic-sdk-go

Official Go SDK for the Anthropic API.

## Module

```
github.com/anthropics/anthropic-sdk-go
```

Go 1.22+. Generated files are managed by Stainless — **never edit files with the `// File generated from our OpenAPI spec` header**.

## Repository Structure

```
/
├── option/               # RequestOption functional options + Middleware types
│   ├── requestoption.go  # WithAPIKey, WithMiddleware, WithMaxRetries, etc.
│   └── middleware.go     # WithDebugLog — reference middleware implementation
├── internal/
│   └── requestconfig/    # HTTP execution, retry logic, middleware chain
├── examples/             # Non-generated usage examples (freely editable)
│   └── {feature}/main.go
├── packages/             # ssestream, pagination, respjson, param
├── bedrock/              # AWS Bedrock integration middleware
├── shared/               # Shared types
├── *util.go              # Hand-written helpers (messageutil, schemautil, etc.)
├── ratelimit.go          # Rate limiter middleware (hand-written)
└── client.go             # Main Client struct
```

## Key Patterns

### Middleware

```go
// Middleware signature
type Middleware = func(*http.Request, MiddlewareNext) (*http.Response, error)
type MiddlewareNext = func(*http.Request) (*http.Response, error)

// Expose as a RequestOption
func WithMyMiddleware(...) option.RequestOption {
    return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
        // pre-request
        resp, err := next(req)
        // post-response
        return resp, err
    })
}
```

### Helpers / Utilities

Standalone exported functions or types in root package files (e.g. `ratelimit.go`, `messageutil.go`).
- Accept/return SDK types
- No generated-file dependencies
- Exported via top-level package `anthropic`

### Examples

Each example lives in `examples/{feature}/main.go` as `package main`.
- Uses `anthropic.NewClient()` with `option.*` options
- Demonstrates the feature end-to-end
- Import path: `github.com/anthropics/anthropic-sdk-go`

## Development Guidelines

- **Never edit** files starting with `// File generated from our OpenAPI spec`
- All hand-written code lives in `*util.go`, `ratelimit.go`, or new root-level files
- Middleware must be exposed as `option.RequestOption` via `option.WithMiddleware()`
- Tests use `package anthropic_test` (external test package)
- Run `go build ./...` and `go test ./...` before committing

## Git Workflow

- Branch: `feature/{scope}-{JIRA-TICKET}`
- Commit prefix: `[JIRA-ID] type: description`
- Never work on `main` directly

## Skills Available

- `sdk-middleware-generator` — scaffold a new middleware + tests + example
