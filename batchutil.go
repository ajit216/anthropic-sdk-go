package anthropic

import (
	"context"
	"sync"
)

// BatchResult holds the outcome of a single message in a batch request.
type BatchResult struct {
	// Index is the position of this result in the original input slice.
	Index int
	// Message is the successful response. Nil if Err is set.
	Message *Message
	// Err is set if this individual request failed.
	Err error
}

// BatchMessages sends multiple MessageNewParams concurrently, bounded by
// concurrency, and returns results in input order.
//
// concurrency controls how many requests are in-flight simultaneously.
// If concurrency <= 0 it defaults to len(params), i.e. fully parallel.
//
// The returned slice always has len(params) entries. Errors for individual
// requests are captured in BatchResult.Err rather than aborting the batch.
//
// Example:
//
//	results, err := anthropic.BatchMessages(ctx, client.Messages, params, 5)
//	for _, r := range results {
//	    if r.Err != nil { ... }
//	    fmt.Println(r.Message.Content[0].Text)
//	}
func BatchMessages(
	ctx context.Context,
	svc *MessageService,
	params []MessageNewParams,
	concurrency int,
) ([]BatchResult, error) {
	if len(params) == 0 {
		return nil, nil
	}
	if concurrency <= 0 {
		concurrency = len(params)
	}

	results := make([]BatchResult, len(params))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, p := range params {
		wg.Add(1)
		// capture loop variables
		i, p := i, p
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			msg, err := svc.New(ctx, p)
			results[i] = BatchResult{
				Index:   i,
				Message: msg,
				Err:     err,
			}
		}()
	}

	// wg.Wait() called without checking ctx.Done() — if context is cancelled
	// mid-batch, goroutines draining sem will still block until they finish
	// rather than aborting early
	wg.Wait()
	return results, nil
}
