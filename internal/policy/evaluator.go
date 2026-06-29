package policy

import (
	"fmt"

	"github.com/relia-io/relia/internal/config"
)

// RuleResult details the evaluation of a single policy threshold.
type RuleResult struct {
	Rule       string  `json:"rule"`
	Passed     bool    `json:"passed"`
	Threshold  string  `json:"threshold"`
	Actual     string  `json:"actual"`
	DeltaInfo  string  `json:"delta_info,omitempty"`
}

// EvaluationResult represents the complete evaluation of a policy gate.
type EvaluationResult struct {
	PolicyName  string       `json:"policy_name"`
	Passed      bool         `json:"passed"`
	RuleResults []RuleResult `json:"rule_results"`
}

// Evaluate performs all policy checks against baseline and candidate snapshots.
func Evaluate(policy *config.PolicyConfig, baseline *config.RunSnapshot, candidate *config.RunSnapshot) *EvaluationResult {
	var rules []RuleResult
	overallPassed := true

	// 1. Pass Rate Check
	passRatePassed := candidate.PassRate >= policy.Thresholds.MinPassRate
	if !passRatePassed {
		overallPassed = false
	}
	rules = append(rules, RuleResult{
		Rule:      "Minimum Pass Rate",
		Passed:    passRatePassed,
		Threshold: fmt.Sprintf(">= %.1f%%", policy.Thresholds.MinPassRate*100),
		Actual:    fmt.Sprintf("%.1f%%", candidate.PassRate*100),
		DeltaInfo: getPassRateDelta(baseline, candidate),
	})

	// 2. Average Latency Check
	latencyPassed := true
	if policy.Thresholds.MaxAvgLatency > 0 {
		latencyPassed = candidate.AvgLatency <= policy.Thresholds.MaxAvgLatency
		if !latencyPassed {
			overallPassed = false
		}
	}
	rules = append(rules, RuleResult{
		Rule:      "Maximum Average Latency",
		Passed:    latencyPassed,
		Threshold: fmt.Sprintf("<= %.0fms", policy.Thresholds.MaxAvgLatency),
		Actual:    fmt.Sprintf("%.1fms", candidate.AvgLatency),
		DeltaInfo: getLatencyDelta(baseline, candidate),
	})

	// 3. Cost Delta Check
	costPassed := true
	deltaPercent := 0.0
	var deltaStr string

	if baseline != nil && baseline.TotalCost > 0 {
		deltaPercent = (candidate.TotalCost - baseline.TotalCost) / baseline.TotalCost
		if policy.Thresholds.MaxCostDelta > 0 && deltaPercent > policy.Thresholds.MaxCostDelta {
			costPassed = false
			overallPassed = false
		}
		deltaStr = fmt.Sprintf("%+0.1f%% vs baseline", deltaPercent*100)
	} else {
		deltaStr = "No baseline available to compute delta"
	}

	rules = append(rules, RuleResult{
		Rule:      "Maximum Cost Delta",
		Passed:    costPassed,
		Threshold: fmt.Sprintf("<= +%.1f%%", policy.Thresholds.MaxCostDelta*100),
		Actual:    fmt.Sprintf("$%.6f", candidate.TotalCost),
		DeltaInfo: deltaStr,
	})

	// 4. PII Blocking Check
	piiPassed := true
	if policy.Thresholds.BlockOnPII {
		piiPassed = candidate.PIIDetected == 0
		if !piiPassed {
			overallPassed = false
		}
	}
	rules = append(rules, RuleResult{
		Rule:      "PII Prohibited Gate",
		Passed:    piiPassed,
		Threshold: "0 cases detected",
		Actual:    fmt.Sprintf("%d cases detected", candidate.PIIDetected),
	})

	return &EvaluationResult{
		PolicyName:  policy.Policy,
		Passed:      overallPassed,
		RuleResults: rules,
	}
}

func getPassRateDelta(baseline *config.RunSnapshot, candidate *config.RunSnapshot) string {
	if baseline == nil {
		return "No baseline for comparison"
	}
	diff := (candidate.PassRate - baseline.PassRate) * 100
	return fmt.Sprintf("%+0.1f%% change (baseline: %.1f%%)", diff, baseline.PassRate*100)
}

func getLatencyDelta(baseline *config.RunSnapshot, candidate *config.RunSnapshot) string {
	if baseline == nil {
		return "No baseline for comparison"
	}
	diff := candidate.AvgLatency - baseline.AvgLatency
	pct := (diff / baseline.AvgLatency) * 100
	return fmt.Sprintf("%+0.1fms (%+0.1f%%) change (baseline: %.1fms)", diff, pct, baseline.AvgLatency)
}
