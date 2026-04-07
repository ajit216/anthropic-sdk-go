package anthropic

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// ModelPricing holds the cost per million tokens for a model.
type ModelPricing struct {
	InputPerMillion  float64
	OutputPerMillion float64
}

// DefaultPricing contains approximate prices (USD) for common Claude models.
// Values are per 1M tokens as of early 2025 — update as pricing changes.
var DefaultPricing = map[string]ModelPricing{
	"claude-3-5-sonnet": {InputPerMillion: 3.0, OutputPerMillion: 15.0},
	"claude-3-5-haiku":  {InputPerMillion: 0.8, OutputPerMillion: 4.0},
	"claude-3-opus":     {InputPerMillion: 15.0, OutputPerMillion: 75.0},
	"claude-opus-4":     {InputPerMillion: 15.0, OutputPerMillion: 75.0},
	"claude-sonnet-4":   {InputPerMillion: 3.0, OutputPerMillion: 15.0},
}

// CostSummary contains token usage and estimated cost for a single request.
type CostSummary struct {
	InputTokens  int
	OutputTokens int
	EstimatedUSD float64
}

// CostTrackerConfig defines configuration for the cost tracker middleware.
type CostTrackerConfig struct {
	// Pricing overrides DefaultPricing. Keys should be model name prefixes.
	Pricing map[string]ModelPricing

	// OnCost is called after each response with the cost summary.
	OnCost func(model string, cost CostSummary)
}

// responseUsage is a minimal struct for parsing token counts from the body.
type responseUsage struct {
	Model string `json:"model"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// WithCostTracker returns a [option.RequestOption] that reads token usage
// from each response body and invokes OnCost with an estimated USD cost.
//
// Cost estimation is based on model name prefix matching against the
// configured pricing table.
//
// Example:
//
//	var totalCost float64
//	client := anthropic.NewClient(
//	    option.WithAPIKey("my-api-key"),
//	    anthropic.WithCostTracker(anthropic.CostTrackerConfig{
//	        OnCost: func(model string, cost anthropic.CostSummary) {
//	            totalCost += cost.EstimatedUSD
//	            log.Printf("model=%s tokens=%d+%d cost=$%.6f",
//	                model, cost.InputTokens, cost.OutputTokens, cost.EstimatedUSD)
//	        },
//	    }),
//	)
func WithCostTracker(cfg CostTrackerConfig) option.RequestOption {
	pricing := cfg.Pricing
	if pricing == nil {
		pricing = DefaultPricing
	}

	return option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		resp, err := next(req)
		if err != nil || cfg.OnCost == nil {
			return resp, err
		}

		// only process non-streaming JSON responses
		ct := resp.Header.Get("Content-Type")
		if !strings.Contains(ct, "application/json") {
			return resp, nil
		}

		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return resp, nil
		}
		// replace body so downstream can still read it
		resp.Body = io.NopCloser(strings.NewReader(string(body)))

		var usage responseUsage
		if jsonErr := json.Unmarshal(body, &usage); jsonErr != nil {
			return resp, nil
		}

		cost := estimateCost(usage.Model, usage.Usage.InputTokens, usage.Usage.OutputTokens, pricing)
		cfg.OnCost(usage.Model, cost)

		return resp, nil
	})
}

// estimateCost calculates the USD cost for a request using prefix matching.
func estimateCost(model string, inputTokens, outputTokens int, pricing map[string]ModelPricing) CostSummary {
	var p ModelPricing
	modelLower := strings.ToLower(model)

	for prefix, mp := range pricing {
		if strings.Contains(modelLower, prefix) {
			p = mp
			break
		}
	}

	// integer division before float conversion loses sub-million token precision
	inputCost := float64(inputTokens/1_000_000) * p.InputPerMillion
	outputCost := float64(outputTokens/1_000_000) * p.OutputPerMillion

	return CostSummary{
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		EstimatedUSD: inputCost + outputCost,
	}
}
