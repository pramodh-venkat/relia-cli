package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ProviderConfig defines the LLM provider details.
type ProviderConfig struct {
	Name        string  `yaml:"name" json:"name"`
	Model       string  `yaml:"model" json:"model"`
	Temperature float64 `yaml:"temperature" json:"temperature"`
}

// Assertion defines the evaluation rules for a test case.
type Assertion struct {
	Type  string `yaml:"type" json:"type"`   // "contains", "not_contains", "max_latency", "no_pii", "semantic_similarity", "regex", "json_schema", "groundedness", "llm_judge"
	Value string `yaml:"value" json:"value"` // Expected match, threshold, schema, or grading rubric
}

// TestCase represents an individual prompt, RAG context, and its assertions.
type TestCase struct {
	Name       string      `yaml:"name" json:"name"`
	Prompt     string      `yaml:"prompt" json:"prompt"`
	Context    string      `yaml:"context,omitempty" json:"context,omitempty"` // Context block for RAG/groundedness
	Assertions []Assertion `yaml:"assertions" json:"assertions"`
}

// TestSuite is the root structure of a relia-test.yaml file.
type TestSuite struct {
	Suite    string         `yaml:"suite" json:"suite"`
	Provider ProviderConfig `yaml:"provider" json:"provider"`
	Tests    []TestCase     `yaml:"tests" json:"tests"`
}

// Thresholds defines the release gating rules.
type Thresholds struct {
	MinPassRate   float64 `yaml:"min_pass_rate" json:"min_pass_rate"`     // e.g. 0.95
	MaxAvgLatency float64 `yaml:"max_avg_latency" json:"max_avg_latency"` // in milliseconds, e.g. 2000
	MaxCostDelta  float64 `yaml:"max_cost_delta" json:"max_cost_delta"`   // e.g. 0.20 for max 20% cost increase
	BlockOnPII    bool    `yaml:"block_on_pii" json:"block_on_pii"`       // True if any PII check fails
}

// PolicyConfig is the root structure of a relia-policy.yaml file.
type PolicyConfig struct {
	Policy     string     `yaml:"policy"`
	Thresholds Thresholds `yaml:"thresholds"`
}

// AssertionResult records the outcome of a single assertion evaluation.
type AssertionResult struct {
	Type    string `json:"type"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// TestResult records the execution outcome of a single TestCase.
type TestResult struct {
	Name             string            `json:"name"`
	Prompt           string            `json:"prompt"`
	Context          string            `json:"context,omitempty"`
	Output           string            `json:"output"`
	LatencyMS        int64             `json:"latency_ms"`
	CostUSD          float64           `json:"cost_usd"`
	Passed           bool              `json:"passed"`
	AssertionResults []AssertionResult `json:"assertion_results"`
}

// RunSnapshot is the full JSON payload exported after a test run.
type RunSnapshot struct {
	Suite       string       `json:"suite"`
	Model       string       `json:"model"`
	TotalTests  int          `json:"total_tests"`
	PassRate    float64      `json:"pass_rate"`
	AvgLatency  float64      `json:"avg_latency_ms"`
	TotalCost   float64      `json:"total_cost_usd"`
	PIIDetected int          `json:"pii_detected"`
	Results     []TestResult `json:"results"`
}

// Validate checks the TestSuite against schema rules and returns human-friendly errors.
func (ts *TestSuite) Validate() error {
	if strings.TrimSpace(ts.Suite) == "" {
		return fmt.Errorf("schema validation error: 'suite' identifier cannot be empty")
	}
	if strings.TrimSpace(ts.Provider.Name) == "" {
		return fmt.Errorf("schema validation error: provider 'name' is required (e.g. 'openai')")
	}
	if strings.TrimSpace(ts.Provider.Model) == "" {
		return fmt.Errorf("schema validation error: provider 'model' is required")
	}
	if len(ts.Tests) == 0 {
		return fmt.Errorf("schema validation error: 'tests' list must contain at least one TestCase")
	}

	validTypes := map[string]bool{
		"contains":            true,
		"not_contains":        true,
		"max_latency":         true,
		"no_pii":              true,
		"semantic_similarity": true,
		"regex":               true,
		"json_schema":         true,
		"groundedness":        true,
		"llm_judge":           true,
	}

	for i, tc := range ts.Tests {
		if strings.TrimSpace(tc.Name) == "" {
			return fmt.Errorf("schema validation error in Test [%d]: 'name' cannot be empty", i+1)
		}
		if strings.TrimSpace(tc.Prompt) == "" {
			return fmt.Errorf("schema validation error in Test [%d] ('%s'): 'prompt' cannot be empty", i+1, tc.Name)
		}
		for j, ast := range tc.Assertions {
			astType := strings.ToLower(ast.Type)
			if !validTypes[astType] {
				return fmt.Errorf("schema validation error in Test [%d] ('%s') Assertion [%d]: unknown assertion type '%s'", i+1, tc.Name, j+1, ast.Type)
			}
			if astType != "no_pii" && strings.TrimSpace(ast.Value) == "" {
				return fmt.Errorf("schema validation error in Test [%d] ('%s') Assertion [%d]: 'value' is required for assertion type '%s'", i+1, tc.Name, j+1, ast.Type)
			}
		}
	}
	return nil
}

// Validate checks the PolicyConfig against schema rules and returns human-friendly errors.
func (pc *PolicyConfig) Validate() error {
	if strings.TrimSpace(pc.Policy) == "" {
		return fmt.Errorf("schema validation error: 'policy' identifier cannot be empty")
	}
	if pc.Thresholds.MinPassRate < 0 || pc.Thresholds.MinPassRate > 1.0 {
		return fmt.Errorf("schema validation error: thresholds 'min_pass_rate' must be between 0.0 and 1.0")
	}
	if pc.Thresholds.MaxAvgLatency < 0 {
		return fmt.Errorf("schema validation error: thresholds 'max_avg_latency' cannot be negative")
	}
	if pc.Thresholds.MaxCostDelta < 0 {
		return fmt.Errorf("schema validation error: thresholds 'max_cost_delta' cannot be negative")
	}
	return nil
}

// LoadTestSuite reads and parses a YAML test suite file with schema validation.
func LoadTestSuite(path string) (*TestSuite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	var suite TestSuite
	if err := yaml.Unmarshal(data, &suite); err != nil {
		return nil, fmt.Errorf("invalid YAML format: %w", err)
	}
	if err := suite.Validate(); err != nil {
		return nil, err
	}
	return &suite, nil
}

// LoadPolicyConfig reads and parses a YAML policy configuration file with schema validation.
func LoadPolicyConfig(path string) (*PolicyConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	var policy PolicyConfig
	if err := yaml.Unmarshal(data, &policy); err != nil {
		return nil, fmt.Errorf("invalid YAML format: %w", err)
	}
	if err := policy.Validate(); err != nil {
		return nil, err
	}
	return &policy, nil
}

// LoadSnapshot reads and parses a JSON run snapshot file.
func LoadSnapshot(path string) (*RunSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	var snapshot RunSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("invalid JSON format: %w", err)
	}
	return &snapshot, nil
}

// SaveSnapshot serializes and writes a run snapshot to disk.
func SaveSnapshot(snapshot *RunSnapshot, path string) error {
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
