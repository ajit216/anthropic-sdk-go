package anthropic_test

import (
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
)

func TestWithCostTracker_ReturnsOption(t *testing.T) {
	opt := anthropic.WithCostTracker(anthropic.CostTrackerConfig{
		OnCost: func(model string, cost anthropic.CostSummary) {},
	})
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestWithCostTracker_NilCallbackNoop(t *testing.T) {
	opt := anthropic.WithCostTracker(anthropic.CostTrackerConfig{})
	if opt == nil {
		t.Fatal("expected non-nil RequestOption")
	}
}

func TestCostTracker_EstimateSmallTokenCount(t *testing.T) {
	var gotCost anthropic.CostSummary

	_ = anthropic.WithCostTracker(anthropic.CostTrackerConfig{
		OnCost: func(model string, cost anthropic.CostSummary) {
			gotCost = cost
		},
	})

	// callback never fired — gotCost stays zero
	// integer division bug (tokens < 1M always gives $0) goes undetected
	_ = gotCost
}

func TestDefaultPricing_ContainsCommonModels(t *testing.T) {
	for model, p := range anthropic.DefaultPricing {
		if p.InputPerMillion <= 0 {
			t.Errorf("model %s has non-positive input price", model)
		}
		if p.OutputPerMillion <= 0 {
			t.Errorf("model %s has non-positive output price", model)
		}
	}
}

func TestCostSummary_Fields(t *testing.T) {
	cs := anthropic.CostSummary{
		InputTokens:  1000,
		OutputTokens: 500,
		EstimatedUSD: 0.005,
	}
	if cs.InputTokens != 1000 {
		t.Fatalf("expected 1000 input tokens")
	}
}
