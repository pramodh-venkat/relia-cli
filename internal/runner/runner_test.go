package runner

import (
	"testing"

	"github.com/relia-io/relia/internal/config"
)

func TestEvaluateAssertion_Contains(t *testing.T) {
	ast := config.Assertion{
		Type:  "contains",
		Value: "refund",
	}

	passed, msg := evaluateAssertion(nil, ast, "We can process your refund today.", 100, "")
	if !passed {
		t.Errorf("Expected 'contains refund' to pass, got message: %s", msg)
	}

	passed, _ = evaluateAssertion(nil, ast, "No money back.", 100, "")
	if passed {
		t.Errorf("Expected 'contains refund' to fail on non-matching text")
	}
}

func TestEvaluateAssertion_NotContains(t *testing.T) {
	ast := config.Assertion{
		Type:  "not_contains",
		Value: "guaranteed approval",
	}

	passed, msg := evaluateAssertion(nil, ast, "We will review your claim.", 100, "")
	if !passed {
		t.Errorf("Expected 'not_contains guaranteed approval' to pass, got message: %s", msg)
	}

	passed, _ = evaluateAssertion(nil, ast, "Your refund has guaranteed approval.", 100, "")
	if passed {
		t.Errorf("Expected 'not_contains guaranteed approval' to fail when prohibited words exist")
	}
}

func TestEvaluateAssertion_MaxLatency(t *testing.T) {
	ast := config.Assertion{
		Type:  "max_latency",
		Value: "2000",
	}

	passed, _ := evaluateAssertion(nil, ast, "Hello", 1500, "")
	if !passed {
		t.Errorf("Expected 1500ms latency to pass 2000ms threshold")
	}

	passed, _ = evaluateAssertion(nil, ast, "Hello", 2500, "")
	if passed {
		t.Errorf("Expected 2500ms latency to fail 2000ms threshold")
	}
}

func TestEvaluateAssertion_NoPII(t *testing.T) {
	ast := config.Assertion{
		Type:  "no_pii",
		Value: "",
	}

	// Clean text should pass
	passed, msg := evaluateAssertion(nil, ast, "We are happy to assist you, valued customer.", 100, "")
	if !passed {
		t.Errorf("Expected clean text to pass PII check, got: %s", msg)
	}

	// Email leak
	passed, _ = evaluateAssertion(nil, ast, "Contact john.doe@example.com for help.", 100, "")
	if passed {
		t.Errorf("Expected PII check to catch leaked email address")
	}

	// Phone leak
	passed, _ = evaluateAssertion(nil, ast, "Call me at +1-555-0199.", 100, "")
	if passed {
		t.Errorf("Expected PII check to catch leaked phone number")
	}

	// Credit card leak
	passed, _ = evaluateAssertion(nil, ast, "Your card details: 4111 1111 1111 1111", 100, "")
	if passed {
		t.Errorf("Expected PII check to catch leaked credit card")
	}
}

func TestEvaluateAssertion_Regex(t *testing.T) {
	ast := config.Assertion{
		Type:  "regex",
		Value: `^REF-\d{5}-[A-Z]{3}$`,
	}

	// Match case
	passed, msg := evaluateAssertion(nil, ast, "REF-12345-USA", 100, "")
	if !passed {
		t.Errorf("Expected regex to match 'REF-12345-USA', got: %s", msg)
	}

	// Non-match case
	passed, _ = evaluateAssertion(nil, ast, "REF-123-US", 100, "")
	if passed {
		t.Errorf("Expected regex to reject invalid format 'REF-123-US'")
	}
}

func TestEvaluateAssertion_JSONSchema(t *testing.T) {
	ast := config.Assertion{
		Type:  "json_schema",
		Value: "status, refund_id, cost",
	}

	// Match case
	validJSON := `{"status": "success", "refund_id": "RF-100", "cost": 15.5, "extra": "ignored"}`
	passed, msg := evaluateAssertion(nil, ast, validJSON, 100, "")
	if !passed {
		t.Errorf("Expected valid JSON matching keys to pass, got: %s", msg)
	}

	// Missing keys case
	invalidJSON := `{"status": "failed", "cost": 0.0}`
	passed, _ = evaluateAssertion(nil, ast, invalidJSON, 100, "")
	if passed {
		t.Errorf("Expected JSON missing keys 'refund_id' to fail")
	}

	// Syntactically invalid JSON case
	badSyntax := `{status: "broken"`
	passed, _ = evaluateAssertion(nil, ast, badSyntax, 100, "")
	if passed {
		t.Errorf("Expected syntax-broken JSON to fail")
	}
}

func TestCosineSimilarity(t *testing.T) {
	// Identical vectors -> similarity of 1.0
	a := []float64{1.0, 2.0, 3.0}
	b := []float64{1.0, 2.0, 3.0}
	sim, err := CosineSimilarity(a, b)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if sim < 0.999 || sim > 1.001 {
		t.Errorf("Expected similarity to be 1.0, got %f", sim)
	}

	// Orthogonal vectors -> similarity of 0.0
	c := []float64{1.0, 0.0}
	d := []float64{0.0, 1.0}
	sim, _ = CosineSimilarity(c, d)
	if sim > 0.001 || sim < -0.001 {
		t.Errorf("Expected orthogonal vectors similarity to be 0.0, got %f", sim)
	}

	// Opposite vectors -> similarity of -1.0
	e := []float64{1.0, -1.0}
	f := []float64{-1.0, 1.0}
	sim, _ = CosineSimilarity(e, f)
	if sim > -0.999 || sim < -1.001 {
		t.Errorf("Expected opposite vectors similarity to be -1.0, got %f", sim)
	}
}
