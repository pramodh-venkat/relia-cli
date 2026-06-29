package reporter

import (
	"fmt"
	"strings"

	"github.com/relia-io/relia/internal/config"
	"github.com/relia-io/relia/internal/policy"
)

// ANSI color codes for rich CLI styling
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Bold   = "\033[1m"
)

// PrintTestSummary renders the test run outcome directly in the CLI terminal.
func PrintTestSummary(snap *config.RunSnapshot) {
	fmt.Printf("\n%s=== Relia AI Test Suite Run Summary ===%s\n", Bold+Blue, Reset)
	fmt.Printf("%sSuite:%s       %s\n", Bold, Reset, snap.Suite)
	fmt.Printf("%sModel:%s       %s\n", Bold, Reset, snap.Model)
	fmt.Printf("%sTotal Tests:%s %d\n", Bold, Reset, snap.TotalTests)

	passPct := snap.PassRate * 100
	passColor := Green
	if passPct < 90.0 {
		passColor = Yellow
	}
	if passPct < 75.0 {
		passColor = Red
	}
	fmt.Printf("%sPass Rate:%s   %s%.1f%%%s\n", Bold, Reset, passColor, passPct, Reset)
	fmt.Printf("%sAvg Latency:%s %.1fms\n", Bold, Reset, snap.AvgLatency)
	fmt.Printf("%sTotal Cost:%s  $%.6f\n", Bold, Reset, snap.TotalCost)
	fmt.Printf("%sPII Alerts:%s  %d cases\n", Bold, Reset, snap.PIIDetected)
	fmt.Println(strings.Repeat("-", 60))

	for i, tr := range snap.Results {
		status := Green + "✔ PASSED" + Reset
		if !tr.Passed {
			status = Red + "✘ FAILED" + Reset
		}
		fmt.Printf("[%d] %s: %s (latency: %dms, cost: $%.6f)\n", i+1, tr.Name, status, tr.LatencyMS, tr.CostUSD)
		for _, ar := range tr.AssertionResults {
			arStatus := Green + "✔" + Reset
			if !ar.Passed {
				arStatus = Red + "✘" + Reset
			}
			fmt.Printf("    %s %s: %s\n", arStatus, ar.Type, ar.Message)
		}
	}
	fmt.Println()
}

// PrintGateSummary displays whether the release policy allows or blocks deployment.
func PrintGateSummary(res *policy.EvaluationResult) {
	fmt.Printf("\n%s=== Relia Release Gate Evaluation ===%s\n", Bold+Blue, Reset)
	fmt.Printf("%sPolicy Name:%s %s\n", Bold, Reset, res.PolicyName)

	decision := Green + Bold + "ALLOWED" + Reset
	if !res.Passed {
		decision = Red + Bold + "BLOCKED" + Reset
	}
	fmt.Printf("%sDecision:%s    %s\n", Bold, Reset, decision)
	fmt.Println(strings.Repeat("=", 60))

	// Print rules table
	fmt.Printf("%-24s | %-12s | %-12s | %s\n", "Policy Rule", "Threshold", "Actual", "Result")
	fmt.Println(strings.Repeat("-", 75))

	for _, rr := range res.RuleResults {
		rStatus := Green + "PASSED" + Reset
		if !rr.Passed {
			rStatus = Red + "FAILED" + Reset
		}
		fmt.Printf("%-24s | %-12s | %-12s | %s\n", rr.Rule, rr.Threshold, rr.Actual, rStatus)
		if rr.DeltaInfo != "" {
			fmt.Printf("   %s└─ Delta:%s %s\n", Yellow, Reset, rr.DeltaInfo)
		}
	}
	fmt.Println()
}

// GenerateMarkdownReport compiles a full release governance analysis in markdown format.
func GenerateMarkdownReport(res *policy.EvaluationResult, baseline *config.RunSnapshot, candidate *config.RunSnapshot) string {
	var sb strings.Builder

	sb.WriteString("# 🛡️ Relia.io AI Release Gate Report\n\n")

	decisionBadge := "![Blocked](https://img.shields.io/badge/Release_Gate-BLOCKED-red?style=for-the-badge)"
	if res.Passed {
		decisionBadge = "![Passed](https://img.shields.io/badge/Release_Gate-ALLOWED-green?style=for-the-badge)"
	}

	sb.WriteString(fmt.Sprintf("%s\n\n", decisionBadge))
	sb.WriteString(fmt.Sprintf("**Policy Evaluated:** `%s`  \n", res.PolicyName))
	sb.WriteString(fmt.Sprintf("**Target Suite:** `%s`  \n", candidate.Suite))
	sb.WriteString(fmt.Sprintf("**Candidate Model:** `%s`  \n\n", candidate.Model))

	sb.WriteString("## 📊 Summary Metrics Comparison\n\n")
	sb.WriteString("| Metric | Baseline | Candidate | Delta | Status |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- | :--- |\n")

	// Helper inline functions to extract safe values
	basePass := "N/A"
	if baseline != nil {
		basePass = fmt.Sprintf("%.1f%%", baseline.PassRate*100)
	}
	candPass := fmt.Sprintf("%.1f%%", candidate.PassRate*100)
	passRateDelta := "N/A"
	if baseline != nil {
		passRateDelta = fmt.Sprintf("%+0.1f%%", (candidate.PassRate-baseline.PassRate)*100)
	}
	sb.WriteString(fmt.Sprintf("| **Pass Rate** | %s | %s | %s | %s |\n",
		basePass, candPass, passRateDelta, getStatusIcon(candidate.PassRate >= baselineOrZero(baseline, func(s *config.RunSnapshot) float64 { return s.PassRate }))))

	baseLat := "N/A"
	if baseline != nil {
		baseLat = fmt.Sprintf("%.1fms", baseline.AvgLatency)
	}
	candLat := fmt.Sprintf("%.1fms", candidate.AvgLatency)
	latDelta := "N/A"
	if baseline != nil {
		latDelta = fmt.Sprintf("%+0.1fms", candidate.AvgLatency-baseline.AvgLatency)
	}
	sb.WriteString(fmt.Sprintf("| **Avg Latency** | %s | %s | %s | %s |\n",
		baseLat, candLat, latDelta, getStatusIcon(baseline == nil || candidate.AvgLatency <= baseline.AvgLatency)))

	baseCost := "N/A"
	if baseline != nil {
		baseCost = fmt.Sprintf("$%.6f", baseline.TotalCost)
	}
	candCost := fmt.Sprintf("$%.6f", candidate.TotalCost)
	costDelta := "N/A"
	if baseline != nil && baseline.TotalCost > 0 {
		costDelta = fmt.Sprintf("%+0.1f%%", ((candidate.TotalCost-baseline.TotalCost)/baseline.TotalCost)*100)
	}
	sb.WriteString(fmt.Sprintf("| **Total Cost** | %s | %s | %s | %s |\n",
		baseCost, candCost, costDelta, getStatusIcon(baseline == nil || candidate.TotalCost <= baseline.TotalCost)))

	sb.WriteString("\n## 📜 Policy Evaluation Rules\n\n")
	sb.WriteString("| Rule Checked | Threshold | Actual Value | Delta Info | Status |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- | :--- |\n")

	for _, rr := range res.RuleResults {
		icon := "✅ `PASSED`"
		if !rr.Passed {
			icon = "❌ `FAILED`"
		}
		delta := rr.DeltaInfo
		if delta == "" {
			delta = "-"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", rr.Rule, rr.Threshold, rr.Actual, delta, icon))
	}

	sb.WriteString("\n## 🔍 Individual Test Case Analysis\n\n")
	sb.WriteString("| Case Name | Status | Latency | Cost | Failed Assertions |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- | :--- |\n")

	for _, tr := range candidate.Results {
		icon := "✅"
		if !tr.Passed {
			icon = "❌"
		}
		failedStr := "-"
		var failedList []string
		for _, ar := range tr.AssertionResults {
			if !ar.Passed {
				failedList = append(failedList, fmt.Sprintf("%s: %s", ar.Type, ar.Message))
			}
		}
		if len(failedList) > 0 {
			failedStr = strings.Join(failedList, "<br>")
		}

		sb.WriteString(fmt.Sprintf("| %s | %s | %dms | $%.6f | %s |\n", tr.Name, icon, tr.LatencyMS, tr.CostUSD, failedStr))
	}

	sb.WriteString("\n---\n*Report generated automatically by **Relia.io** • CI/CD gates for reliable AI releases.*")
	return sb.String()
}

func getStatusIcon(passed bool) string {
	if passed {
		return "🟢"
	}
	return "🔴"
}

func baselineOrZero(baseline *config.RunSnapshot, extractor func(*config.RunSnapshot) float64) float64 {
	if baseline == nil {
		return 0.0
	}
	return extractor(baseline)
}
