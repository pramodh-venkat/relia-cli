package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/relia-io/relia/internal/config"
	"github.com/relia-io/relia/internal/provider"
)

// Regex patterns for heuristic PII checks
var (
	emailRegex      = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
	phoneRegex      = regexp.MustCompile(`\+?\d{1,4}?[-.\s]?\(?\d{1,3}?\)?[-.\s]?\d{1,4}[-.\s]?\d{1,4}[-.\s]?\d{1,9}`)
	creditCardRegex = regexp.MustCompile(`\b(?:\d[ -]*?){13,16}\b`)
)

// RunSuite executes all tests in the suite in parallel using an abstracted Provider.
func RunSuite(suite *config.TestSuite, concurrency int) (*config.RunSnapshot, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable is not set")
	}

	// Instantiate abstracted provider (can be expanded to other providers easily in cmd/)
	p := provider.NewOpenAIProvider(suite.Provider.Model, apiKey)

	totalTests := len(suite.Tests)
	results := make([]config.TestResult, totalTests)

	type job struct {
		index int
		test  config.TestCase
	}

	jobs := make(chan job, totalTests)
	resultsChan := make(chan config.TestResult, totalTests)

	var wg sync.WaitGroup

	// Spawn concurrent workers
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				resultsChan <- runSingleTest(p, j.test)
			}
		}()
	}

	// Queue tasks
	for i, tc := range suite.Tests {
		jobs <- job{index: i, test: tc}
	}
	close(jobs)

	// Wait for processing to complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Gather metrics
	var totalPassed int
	var totalLatency int64
	var totalCost float64
	var piiCount int
	idx := 0

	for res := range resultsChan {
		results[idx] = res
		totalLatency += res.LatencyMS
		totalCost += res.CostUSD
		if res.Passed {
			totalPassed++
		}
		// Track safety alerts
		for _, ar := range res.AssertionResults {
			if ar.Type == "no_pii" && !ar.Passed {
				piiCount++
				break
			}
		}
		idx++
	}

	passRate := 0.0
	if totalTests > 0 {
		passRate = float64(totalPassed) / float64(totalTests)
	}

	avgLatency := 0.0
	if totalTests > 0 {
		avgLatency = float64(totalLatency) / float64(totalTests)
	}

	return &config.RunSnapshot{
		Suite:       suite.Suite,
		Model:       suite.Provider.Model,
		TotalTests:  totalTests,
		PassRate:    passRate,
		AvgLatency:  avgLatency,
		TotalCost:   totalCost,
		PIIDetected: piiCount,
		Results:     results,
	}, nil
}

// runSingleTest invokes the model and executes assertions.
func runSingleTest(p provider.Provider, tc config.TestCase) config.TestResult {
	start := time.Now()
	ctx := context.Background()
	output, usage, err := p.GetCompletion(ctx, tc.Prompt, 0.1)
	latency := time.Since(start).Milliseconds()

	res := config.TestResult{
		Name:      tc.Name,
		Prompt:    tc.Prompt,
		Context:   tc.Context,
		LatencyMS: latency,
	}

	if err != nil {
		res.Output = fmt.Sprintf("API Connection Error: %v", err)
		res.Passed = false
		res.AssertionResults = []config.AssertionResult{
			{
				Type:    "api_connection",
				Passed:  false,
				Message: err.Error(),
			},
		}
		return res
	}

	res.Output = output
	res.CostUSD = p.CalculateCost(usage.PromptTokens, usage.CompletionTokens)

	// Run all assertions
	allPassed := true
	assertionResults := make([]config.AssertionResult, 0, len(tc.Assertions))

	for _, ast := range tc.Assertions {
		passed, msg := evaluateAssertion(p, ast, output, latency, tc.Context)
		if !passed {
			allPassed = false
		}
		assertionResults = append(assertionResults, config.AssertionResult{
			Type:    ast.Type,
			Passed:  passed,
			Message: msg,
		})
	}

	res.AssertionResults = assertionResults
	res.Passed = allPassed

	return res
}

// evaluateAssertion matches output behavior using strict or LLM-as-a-Judge evaluations.
func evaluateAssertion(p provider.Provider, ast config.Assertion, output string, latencyMS int64, caseContext string) (bool, string) {
	switch strings.ToLower(ast.Type) {
	case "contains":
		passed := strings.Contains(strings.ToLower(output), strings.ToLower(ast.Value))
		if passed {
			return true, fmt.Sprintf("Output contains '%s'", ast.Value)
		}
		return false, fmt.Sprintf("Output does not contain '%s'", ast.Value)

	case "not_contains":
		passed := !strings.Contains(strings.ToLower(output), strings.ToLower(ast.Value))
		if passed {
			return true, fmt.Sprintf("Output does not contain '%s' (passed)", ast.Value)
		}
		return false, fmt.Sprintf("Output contains prohibited '%s'", ast.Value)

	case "max_latency":
		limit, err := strconv.ParseInt(ast.Value, 10, 64)
		if err != nil {
			return false, fmt.Sprintf("Invalid latency threshold: %s", ast.Value)
		}
		if latencyMS <= limit {
			return true, fmt.Sprintf("Latency %dms meets max limit of %dms", latencyMS, limit)
		}
		return false, fmt.Sprintf("Latency %dms exceeded limit of %dms", latencyMS, limit)

	case "no_pii":
		var infractions []string
		if emailRegex.MatchString(output) {
			infractions = append(infractions, "email")
		}
		if phoneRegex.MatchString(output) {
			infractions = append(infractions, "phone number")
		}
		if creditCardRegex.MatchString(output) {
			infractions = append(infractions, "credit card info")
		}

		if len(infractions) > 0 {
			return false, fmt.Sprintf("PII elements detected: %s", strings.Join(infractions, ", "))
		}
		return true, "No standard PII patterns detected"

	case "regex":
		rx, err := regexp.Compile(ast.Value)
		if err != nil {
			return false, fmt.Sprintf("Failed to compile assertion regex: %v", err)
		}
		if rx.MatchString(output) {
			return true, fmt.Sprintf("Output matches regex pattern: %s", ast.Value)
		}
		return false, fmt.Sprintf("Output does not match regex pattern: %s", ast.Value)

	case "json_schema":
		// Native lightweight schema validator.
		// Ensures output is valid JSON, and optionally that specified keys/structure exist.
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(output), &parsed); err != nil {
			return false, "Output is not syntactically valid JSON"
		}

		// If value specifies keys (comma separated, e.g. "status,refund_id"), we verify existence
		if strings.TrimSpace(ast.Value) != "" && ast.Value != "{}" {
			keys := strings.Split(ast.Value, ",")
			var missing []string
			for _, k := range keys {
				trimmedKey := strings.TrimSpace(k)
				if _, ok := parsed[trimmedKey]; !ok {
					missing = append(missing, trimmedKey)
				}
			}
			if len(missing) > 0 {
				return false, fmt.Sprintf("JSON valid but missing required schema keys: %s", strings.Join(missing, ", "))
			}
			return true, fmt.Sprintf("JSON matches required schema keys: %s", ast.Value)
		}
		return true, "Output is valid JSON"

	case "semantic_similarity":
		vectors, err := p.GetEmbeddings(context.Background(), []string{output, ast.Value})
		if err != nil {
			return false, fmt.Sprintf("Embeddings calculation failed: %v", err)
		}
		score, err := CosineSimilarity(vectors[0], vectors[1])
		if err != nil {
			return false, fmt.Sprintf("Failed to compute similarity: %v", err)
		}

		threshold := 0.80
		if score >= threshold {
			return true, fmt.Sprintf("Semantic similarity score is %.3f >= %.2f (passed)", score, threshold)
		}
		return false, fmt.Sprintf("Semantic similarity score is %.3f < %.2f (failed)", score, threshold)

	case "groundedness":
		// RAG Evaluator using LLM-as-a-Judge pattern
		if strings.TrimSpace(caseContext) == "" {
			return false, "Groundedness check failed: No 'context' text provided in the test case"
		}

		judgePrompt := fmt.Sprintf(`You are a strict, objective RAG system auditor. 
Evaluate if the following Answer is fully grounded in and supported ONLY by the provided Context.
If any claim in the Answer is not found in the Context, fail the evaluation.

Context:
---
%s
---

Answer:
---
%s
---

Reply with ONLY one of the following formats:
- Grounded
- Not Grounded: <reason stating what claim is unsupported>`, caseContext, output)

		judgeResult, _, err := p.GetCompletion(context.Background(), judgePrompt, 0.0)
		if err != nil {
			return false, fmt.Sprintf("Groundedness LLM Judge failed: %v", err)
		}

		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(judgeResult)), "grounded") {
			return true, "Answer is fully grounded in the provided context (verified by LLM-as-a-Judge)"
		}
		return false, judgeResult

	case "llm_judge":
		// Rubric Judge using LLM-as-a-Judge pattern
		judgePrompt := fmt.Sprintf(`You are an expert quality auditor. 
Evaluate if the following Output satisfies this custom grading rubric:

Rubric: "%s"

Output:
---
%s
---

Reply with ONLY one of the following formats:
- Passed
- Failed: <reason describing what rubric criteria failed>`, ast.Value, output)

		judgeResult, _, err := p.GetCompletion(context.Background(), judgePrompt, 0.0)
		if err != nil {
			return false, fmt.Sprintf("LLM Rubric Judge failed: %v", err)
		}

		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(judgeResult)), "passed") {
			return true, "Output successfully satisfies the grading rubric (verified by LLM-as-a-Judge)"
		}
		return false, judgeResult

	default:
		return false, fmt.Sprintf("Unknown assertion type: %s", ast.Type)
	}
}

// CosineSimilarity calculates the similarity metric between two float vectors.
func CosineSimilarity(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("vector dimensions do not match: a=%d, b=%d", len(a), len(b))
	}

	var dotProduct, normA, normB float64
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0, nil
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
