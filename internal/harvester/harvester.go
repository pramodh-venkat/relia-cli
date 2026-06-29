package harvester

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/relia-io/relia/internal/config"
	"gopkg.in/yaml.v3"
)

// TraceLog represents a single logged transaction from a production LLM server.
type TraceLog struct {
	Prompt    string  `json:"prompt"`
	Output    string  `json:"output"`
	Context   string  `json:"context,omitempty"`
	LatencyMS int64   `json:"latency_ms"`
	CostUSD   float64 `json:"cost_usd"`
}

// HarvestTraces parses a production log file, extracts edge cases, and returns list of TestCase.
func HarvestTraces(logFilePath string) ([]config.TestCase, error) {
	file, err := os.Open(logFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open trace logs: %w", err)
	}
	defer file.Close()

	var harvestedCases []config.TestCase
	scanner := bufio.NewScanner(file)
	caseIndex := 1

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var log TraceLog
		if err := json.Unmarshal([]byte(line), &log); err != nil {
			// Skip malformed log lines but log warning
			fmt.Printf("Warning: Skipping malformed trace log line: %s\n", err.Error())
			continue
		}

		// Heuristics for what qualifies as an interesting Regression Test case:
		// 1. High latency (regression blocker)
		// 2. Contains potentially sensitive queries
		// 3. Or represents general production traces we want to anchor down.
		isAnomaly := log.LatencyMS > 2500 || strings.Contains(strings.ToLower(log.Prompt), "refund") || strings.Contains(strings.ToLower(log.Prompt), "human")

		testName := fmt.Sprintf("Harvested Regression Case %d", caseIndex)
		if isAnomaly {
			testName = fmt.Sprintf("Anomaly Regression - High Latency/Risk %d", caseIndex)
		}

		// Formulate Assertions
		var assertions []config.Assertion

		// Anchor actual output via high-fidelity semantic similarity (Our v0.1 core moat!)
		if len(log.Output) > 0 {
			assertions = append(assertions, config.Assertion{
				Type:  "semantic_similarity",
				Value: log.Output,
			})
		}

		// Enforce safety latency margin (add a 20% cushion to historical latency)
		latencyLimit := int64(3000)
		if log.LatencyMS > 0 {
			latencyLimit = int64(float64(log.LatencyMS) * 1.20)
			if latencyLimit < 1500 {
				latencyLimit = 1500
			}
		}
		assertions = append(assertions, config.Assertion{
			Type:  "max_latency",
			Value: fmt.Sprintf("%d", latencyLimit),
		})

		// Add mandatory security guards
		assertions = append(assertions, config.Assertion{
			Type: "no_pii",
		})

		harvestedCases = append(harvestedCases, config.TestCase{
			Name:       testName,
			Prompt:     log.Prompt,
			Context:    log.Context,
			Assertions: assertions,
		})

		caseIndex++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading trace logs: %w", err)
	}

	return harvestedCases, nil
}

// MergeAndSaveTestCases merges harvested cases with an existing suite to prevent duplications.
func MergeAndSaveTestCases(suitePath string, newCases []config.TestCase) (int, error) {
	var suite *config.TestSuite
	existingSuite, err := config.LoadTestSuite(suitePath)
	if err != nil {
		// If test suite doesn't exist yet, we bootstrap a clean one
		suite = &config.TestSuite{
			Suite: "harvested-production-regression",
			Provider: config.ProviderConfig{
				Name:        "openai",
				Model:       "gpt-4o-mini",
				Temperature: 0.1,
			},
			Tests: []config.TestCase{},
		}
	} else {
		suite = existingSuite
	}

	// Simple deduplication index based on prompt strings
	existingPrompts := make(map[string]bool)
	for _, tc := range suite.Tests {
		existingPrompts[strings.ToLower(strings.TrimSpace(tc.Prompt))] = true
	}

	addedCount := 0
	for _, nc := range newCases {
		promptKey := strings.ToLower(strings.TrimSpace(nc.Prompt))
		if !existingPrompts[promptKey] {
			suite.Tests = append(suite.Tests, nc)
			existingPrompts[promptKey] = true
			addedCount++
		}
	}

	// If no items were added, we skip writing to disk to prevent redundant touch
	if addedCount == 0 {
		return 0, nil
	}

	// Wait, we need to save as YAML
	file, err := os.Create(suitePath)
	if err != nil {
		return 0, fmt.Errorf("failed to open file for saving: %w", err)
	}
	defer file.Close()

	// Let's write the suite back in beautiful, clean YAML format.
	return addedCount, writeYAML(file, suite)
}

func writeYAML(file *os.File, suite *config.TestSuite) error {
	encoder := yaml.NewEncoder(file)
	defer encoder.Close()
	encoder.SetIndent(2)
	return encoder.Encode(suite)
}
