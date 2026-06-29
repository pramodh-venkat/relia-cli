package harvester

import (
	"os"
	"testing"
)

func TestHarvestTraces(t *testing.T) {
	// Write a mock JSONL file
	tempFile, err := os.CreateTemp("", "traces-*.jsonl")
	if err != nil {
		t.Fatalf("Failed to create temp trace file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	mockLogs := `{"prompt": "I want a refund", "output": "We will refund you.", "latency_ms": 1200, "cost_usd": 0.00015}
{"prompt": "Connect me to a manager.", "output": "Connecting now.", "latency_ms": 3500, "cost_usd": 0.00025}
`
	if _, err := tempFile.WriteString(mockLogs); err != nil {
		t.Fatalf("Failed to write mock logs: %v", err)
	}
	tempFile.Close()

	cases, err := HarvestTraces(tempFile.Name())
	if err != nil {
		t.Fatalf("Unexpected error harvesting traces: %v", err)
	}

	if len(cases) != 2 {
		t.Errorf("Expected 2 harvested cases, got %d", len(cases))
	}

	// First case check (standard/anomaly prompt 'refund')
	c1 := cases[0]
	if c1.Name != "Anomaly Regression - High Latency/Risk 1" {
		t.Errorf("Expected first case to be marked as high latency/risk anomaly, got: %s", c1.Name)
	}

	// Verify assertions are auto-populated
	var hasSemantic, hasLatency, hasPII bool
	for _, ast := range c1.Assertions {
		switch ast.Type {
		case "semantic_similarity":
			hasSemantic = true
			if ast.Value != "We will refund you." {
				t.Errorf("Expected semantic similarity match to be 'We will refund you.', got: %s", ast.Value)
			}
		case "max_latency":
			hasLatency = true
			// 1200 * 1.20 = 1440. Minimum latency is floor-bounded at 1500.
			if ast.Value != "1500" {
				t.Errorf("Expected latency with 20%% margin to be '1500', got: %s", ast.Value)
			}
		case "no_pii":
			hasPII = true
		}
	}

	if !hasSemantic || !hasLatency || !hasPII {
		t.Errorf("Harvested test case is missing crucial auto-assertions: semantic=%t, latency=%t, pii=%t", hasSemantic, hasLatency, hasPII)
	}

	// Second case check (high latency anomaly '3500ms')
	c2 := cases[1]
	if c2.Name != "Anomaly Regression - High Latency/Risk 2" {
		t.Errorf("Expected second case to be marked as anomaly due to 3500ms latency, got: %s", c2.Name)
	}
	for _, ast := range c2.Assertions {
		if ast.Type == "max_latency" {
			// 3500 * 1.2 = 4200ms safety boundary
			if ast.Value != "4200" {
				t.Errorf("Expected latency safety margin to be '4200', got: %s", ast.Value)
			}
		}
	}
}
