package cmd

import (
	"fmt"
	"os"

	"github.com/relia-io/relia/internal/config"
	"github.com/relia-io/relia/internal/policy"
	"github.com/relia-io/relia/internal/reporter"
	"github.com/spf13/cobra"
)

var (
	baselineFile string
	candidateFile string
	policyFile    string
	markdownFile  string
)

var gateCmd = &cobra.Command{
	Use:   "gate",
	Short: "Evaluate quality policies on snapshot comparisons",
	Long:  `Compares a candidate run snapshot to a baseline run snapshot under a declared YAML policy. Decides whether to ALLOW or BLOCK.`,
	Run: func(cmd *cobra.Command, args []string) {
		if candidateFile == "" {
			fmt.Fprintln(os.Stderr, "Error: --candidate is required")
			os.Exit(1)
		}

		fmt.Printf("Loading candidate snapshot from %s...\n", candidateFile)
		candidate, err := config.LoadSnapshot(candidateFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading candidate: %v\n", err)
			os.Exit(1)
		}

		var baseline *config.RunSnapshot
		if baselineFile != "" {
			fmt.Printf("Loading baseline snapshot from %s...\n", baselineFile)
			base, err := config.LoadSnapshot(baselineFile)
			if err != nil {
				fmt.Printf("Warning: Failed to load baseline (%v). Running in zero-baseline mode.\n", err)
			} else {
				baseline = base
			}
		}

		fmt.Printf("Loading policy boundaries from %s...\n", policyFile)
		pol, err := config.LoadPolicyConfig(policyFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading policy configuration: %v\n", err)
			os.Exit(1)
		}

		// Perform policy gate check
		result := policy.Evaluate(pol, baseline, candidate)

		// Print terminal report
		reporter.PrintGateSummary(result)

		// Generate markdown report if path specified
		if markdownFile != "" {
			fmt.Printf("Generating markdown action report at %s...\n", markdownFile)
			md := reporter.GenerateMarkdownReport(result, baseline, candidate)
			if err := os.WriteFile(markdownFile, []byte(md), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to write markdown report: %v\n", err)
			}
		}

		if !result.Passed {
			fmt.Println("❌ RELEASE BLOCKED: One or more policy thresholds failed.")
			os.Exit(1)
		}

		fmt.Println("✅ RELEASE ALLOWED: All criteria satisfied!")
		os.Exit(0)
	},
}

func init() {
	gateCmd.Flags().StringVarP(&baselineFile, "baseline", "b", "", "Path to baseline run snapshot JSON")
	gateCmd.Flags().StringVarP(&candidateFile, "candidate", "d", "relia-snapshot.json", "Path to candidate run snapshot JSON")
	gateCmd.Flags().StringVarP(&policyFile, "policy", "p", "relia-policy.yaml", "Path to policy definition YAML")
	gateCmd.Flags().StringVarP(&markdownFile, "markdown", "m", "", "Output path for markdown summary report (useful for CI comments)")
	rootCmd.AddCommand(gateCmd)
}
