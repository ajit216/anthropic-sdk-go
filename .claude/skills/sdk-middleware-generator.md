# sdk-middleware-generator

Scaffold a new middleware (or helper utility) for the `anthropic-sdk-go` SDK following established patterns.

## When to use

- Adding a new `option.RequestOption`-based middleware (e.g. logging, metrics, circuit breaker, request ID)
- Adding a standalone helper/utility function in the root package
- Generating the full trio: implementation + tests + example

## What this skill produces

1. `{name}.go` — middleware or helper implementation in `package anthropic`
2. `{name}_test.go` — unit tests in `package anthropic_test`
3. `examples/{name}/main.go` — runnable example in `package main`

## Inputs required

Before generating, confirm:
- **Name** — snake_case file name (e.g. `requestid`, `circuitbreaker`)
- **What it does** — one-sentence description
- **Config fields** — what the user can configure
- **JIRA ticket** — for branch and commit prefix

## Implementation rules

### middleware file (`{name}.go`)

```go
package anthropic

import (
    "net/http"
    "github.com/anthropics/anthropic-sdk-go/option"
)

// {Name}Config defines configuration for the {Name} middleware.
type {Name}Config struct {
    // fields...
}

// With{Name} returns a [option.RequestOption] that ...
//
// Example:
//
//   client := anthropic.NewClient(
//       option.WithAPIKey("my-api-key"),
//       anthropic.With{Name}(...),
//   )
func With{Name}(...) option.RequestOption {
    return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
        // pre-request logic
        resp, err := next(req)
        // post-response logic
        return resp, err
    })
}
```

Rules:
- Must use `option.WithMiddleware()` — never bypass the chain
- Panic with `"anthropic: ..."` prefix for invalid config (matches `ratelimit.go` pattern)
- Wrap errors with `fmt.Errorf("anthropic: {name}: %w", err)` using `%w` not `%v`
- Context cancellation must be respected
- Thread-safe if stateful (use `sync.Mutex`)
- No upper/lower bounds silently ignored — validate inputs

### test file (`{name}_test.go`)

```go
package anthropic_test

import (
    "testing"
    anthropic "github.com/anthropics/anthropic-sdk-go"
    "github.com/anthropics/anthropic-sdk-go/option"
)
```

Required test cases:
- `Test{Name}_PanicsOnInvalidConfig` — invalid inputs must panic
- `Test{Name}_NormalFlow` — happy path
- `Test{Name}_ContextCancellation` — ctx cancel propagates correctly
- `Test{Name}_ConcurrentSafety` — concurrent goroutines (use `sync.WaitGroup`)
- Assertions must be real — never `_ = someValue` without checking

### example file (`examples/{name}/main.go`)

- `package main`
- Shows `anthropic.NewClient()` with `option.WithAPIKey("my-api-key")`
- Demonstrates the middleware with a real `client.Messages.New()` call
- Include inline comments explaining the behaviour

## Checklist before committing

- [ ] `go build ./...` passes
- [ ] `go test ./... -run Test{Name}` all pass
- [ ] No edits to generated files
- [ ] Error wrapping uses `%w` not `%v`
- [ ] Stateful types are thread-safe
