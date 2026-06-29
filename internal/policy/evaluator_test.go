package policy

import (
	"testing"

	"github.com/relia-io/relia/internal/config"
)

func TestEvaluate_Success(t *testing.T) {
	policyCfg := &config.PolicyConfig{
		Policy: "test-gate",
		Thresholds: config.Thresholds{
			MinPassRate:   0.90,
			MaxAvgLatency: 2000,
			MaxCostDelta:  0.10,
			BlockOnPII:    true,
		},
	}

	baseline := &config.RunSnapshot{
		Suite:      "support",
		PassRate:   1.0,
		AvgLatency: 1500,
		TotalCost:  0.010,
	}

	candidate := &config.RunSnapshot{
		Suite:       "support",
		PassRate:    0.95,
		AvgLatency:  1800,
		TotalCost:   0.0105, // 5% cost increase (within 10% limit)
		PIIDetected: 0,
	}

	result := Evaluate(policyCfg, baseline, candidate)

	if !result.Passed {
		t.Errorf("Expected policy evaluation to PASS, but it BLOCKED")
	}

	// Verify count of rules
	if len(result.RuleResults) != 4 {
		t.Errorf("Expected 4 rule results, got %d", len(result.RuleResults))
	}

	for _, rule := range result.RuleResults {
		if !rule.Passed {
			t.Errorf("Rule %s failed unexpectedly: actual=%s, limit=%s", rule.Rule, rule.Actual, rule.Threshold)
		}
	}
}

func TestEvaluate_Failed_PassRate(t *testing.T) {
	policyCfg := &config.PolicyConfig{
		Policy: "test-gate",
		Thresholds: config.Thresholds{
			MinPassRate: 0.95,
		},
	}

	candidate := &config.RunSnapshot{
		PassRate: 0.90, // Under the 95% threshold
	}

	result := Evaluate(policyCfg, nil, candidate)

	if result.Passed {
		t.Errorf("Expected policy evaluation to FAIL due to pass rate, but it passed")
	}

	for _, r := range result.RuleResults {
		if r.Rule == "Minimum Pass Rate" && r.Passed {
			t.Errorf("Expected 'Minimum Pass Rate' rule to fail")
		}
	}
}

func TestEvaluate_Failed_CostDelta(t *testing.T) {
	policyCfg := &config.PolicyConfig{
		Policy: "test-gate",
		Thresholds: config.Thresholds{
			MaxCostDelta: 0.10, // Max 10% increase
		},
	}

	baseline := &config.RunSnapshot{
		TotalCost: 0.10,
	}

	candidate := &config.RunSnapshot{
		TotalCost: 0.12, // 20% increase
	}

	result := Evaluate(policyCfg, baseline, candidate)

	if result.Passed {
		t.Errorf("Expected policy evaluation to FAIL due to cost delta, but it passed")
	}
}

func TestEvaluate_Failed_PIIDetected(t *testing.T) {
	policyCfg := &config.PolicyConfig{
		Policy: "test-gate",
		Thresholds: config.Thresholds{
			BlockOnPII: true,
		},
	}

	candidate := &config.RunSnapshot{
		PIIDetected: 1, // 1 case of PII detected
	}

	result := Evaluate(policyCfg, nil, candidate)

	if result.Passed {
		t.Errorf("Expected policy evaluation to FAIL due to PII leak, but it passed")
	}
}
