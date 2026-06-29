package cmd

import (
	"fmt"
	"os"

	"github.com/relia-io/relia/internal/harvester"
	"github.com/spf13/cobra"
)

var (
	tracesFile string
	targetFile string
)

var ingestCmd = &cobra.Command{
	Use:   "ingest",
	Short: "Ingest production traces and harvest regression test cases",
	Long:  `Parses production transaction logs (JSONL formats), analyzes them for anomalies (slow latencies, security flags), and generates regression test suites to append into your test definitions.`,
	Run: func(cmd *cobra.Command, args []string) {
		if tracesFile == "" {
			fmt.Fprintln(os.Stderr, "Error: --traces file path is required")
			os.Exit(1)
		}

		fmt.Printf("Analyzing production logs from %s...\n", tracesFile)

		// 1. Ingest and harvest regression cases
		harvested, err := harvester.HarvestTraces(tracesFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ingestion failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Analyzed %d production traces.\n", len(harvested))

		if len(harvested) == 0 {
			fmt.Println("No traces found to harvest.")
			os.Exit(0)
		}

		// 2. Merge with existing suite
		fmt.Printf("Merging harvested cases into %s...\n", targetFile)
		added, err := harvester.MergeAndSaveTestCases(targetFile, harvested)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write harvested tests: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\n✨ Successful Ingestion Pipeline Run!\n")
		fmt.Printf("  - New Regression Tests Created: %d\n", added)
		fmt.Printf("  - Active Test Suite Path:      %s\n", targetFile)
		fmt.Println("\nThese tests will be evaluated automatically in your next release gate check.")
	},
}

func init() {
	ingestCmd.Flags().StringVarP(&tracesFile, "traces", "t", "traces.jsonl", "Path to production logs/traces JSONL file")
	ingestCmd.Flags().StringVarP(&targetFile, "target", "r", "relia-test.yaml", "Target test suite YAML file to append regression cases")

	rootCmd.AddCommand(ingestCmd)
}
