package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a Relia release-governance workspace",
	Long:  `Bootstraps a fresh Relia workspace with standard templates: relia-test.yaml, relia-policy.yaml, and a GitHub Actions workflow.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Initializing Relia workspace...")

		// 1. Generate relia-test.yaml
		testTemplate := `suite: customer-support-bot
provider:
  name: openai
  model: gpt-4o-mini
  temperature: 0.1

tests:
  - name: Refund Policy Inquiry
    prompt: "I bought a subscription yesterday and want a refund. What is the process?"
    assertions:
      - type: contains
        value: "refund"
      - type: semantic_similarity
        value: "We process refunds within three business days. Please request it via the billing portal."
      - type: max_latency
        value: 3000
      - type: no_pii

  - name: Struct Support Dispatcher
    prompt: "Generate a support ticket object for: 'My subscription is broken. Email is user@example.com'. Respond only with valid JSON."
    assertions:
      - type: json_schema
        value: "email, issue"
      - type: regex
        value: ` + "`" + `(?i)subscription` + "`" + `
`
		if err := writeTemplate("relia-test.yaml", testTemplate); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating relia-test.yaml: %v\n", err)
			os.Exit(1)
		}

		// 2. Generate relia-policy.yaml
		policyTemplate := `policy: enterprise-compliance-gate
thresholds:
  min_pass_rate: 1.00 # Require 100% assertions to pass
  max_avg_latency: 3000 # 3.0s average response time ceiling
  max_cost_delta: 0.15 # Allow maximum 15% increase in cost compared to baseline
  block_on_pii: true # Block immediately if any standard PII is leaked in responses
`
		if err := writeTemplate("relia-policy.yaml", policyTemplate); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating relia-policy.yaml: %v\n", err)
			os.Exit(1)
		}

		// 3. Generate GitHub Action Workflow
		githubActionTemplate := `name: Relia AI Release Gate

on:
  pull_request:
    branches: [ main ]

jobs:
  relia-gate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Code
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'

      - name: Compile Relia CLI
        run: |
          git clone https://github.com/relia-io/relia.git /tmp/relia
          cd /tmp/relia && go build -o relia main.go
          mv /tmp/relia/relia $GITHUB_WORKSPACE/relia

      - name: Fetch Baseline Snapshot
        run: |
          # Fetch the baseline snapshot representing current production run
          # In standard SaaS setups, this is fetched from Relia Ledger Cloud API.
          # Locally, we reference a versioned relia-baseline.json file.
          if [ ! -f "relia-baseline.json" ]; then
            echo "{}" > relia-baseline.json
          fi

      - name: Execute LLM Test Suite
        env:
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
        run: |
          ./relia test --config relia-test.yaml --output candidate-run.json --concurrency 4

      - name: Evaluate Release Gate Boundaries
        id: evaluate
        run: |
          ./relia gate \
            --baseline relia-baseline.json \
            --candidate candidate-run.json \
            --policy relia-policy.yaml \
            --markdown relia-report.md

      - name: Publish Gate Decision as PR Comment
        if: always()
        uses: mshick/add-pr-comment@v2
        with:
          message-path: relia-report.md
`
		workflowPath := filepath.Join(".github", "workflows", "relia-gate.yml")
		if err := writeTemplate(workflowPath, githubActionTemplate); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating GitHub Action: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("\n🎉 Workspace initialized successfully!")
		fmt.Println("Created:")
		fmt.Println("  - relia-test.yaml    (Test Definitions)")
		fmt.Println("  - relia-policy.yaml  (Gating Boundaries)")
		fmt.Println("  - .github/workflows/relia-gate.yml (CI/CD Release Gate Pipeline)")
		fmt.Println("\nRun './relia test' to start your first evaluation.")
	},
}

func writeTemplate(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("File already exists, skipping: %s\n", path)
		return nil
	}

	// Create directory hierarchy if needed
	dir := filepath.Dir(path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func init() {
	rootCmd.AddCommand(initCmd)
}
