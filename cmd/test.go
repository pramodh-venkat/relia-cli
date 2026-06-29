package cmd

import (
	"fmt"
	"os"

	"github.com/relia-io/relia/internal/config"
	"github.com/relia-io/relia/internal/reporter"
	"github.com/relia-io/relia/internal/runner"
	"github.com/spf13/cobra"
)

var (
	testConfigFile string
	outputFile     string
	concurrency    int
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Run declarative LLM test suites",
	Long:  `Loads a declarative YAML test suite, queries the LLM in parallel, runs evaluations, and saves a JSON result snapshot.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Loading test suite from %s...\n", testConfigFile)
		suite, err := config.LoadTestSuite(testConfigFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading test suite: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Running suite '%s' using %s (parallelism: %d)...\n", suite.Suite, suite.Provider.Model, concurrency)
		snapshot, err := runner.RunSuite(suite, concurrency)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Execution failure: %v\n", err)
			os.Exit(1)
		}

		reporter.PrintTestSummary(snapshot)

		fmt.Printf("Saving run snapshot to %s...\n", outputFile)
		if err := config.SaveSnapshot(snapshot, outputFile); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to save snapshot: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Test run completed successfully!")
	},
}

func init() {
	testCmd.Flags().StringVarP(&testConfigFile, "config", "c", "relia-test.yaml", "Path to test suite YAML file")
	testCmd.Flags().StringVarP(&outputFile, "output", "o", "relia-snapshot.json", "Output JSON path for the execution snapshot")
	testCmd.Flags().IntVarP(&concurrency, "concurrency", "p", 4, "Number of concurrent workers for LLM requests")
	rootCmd.AddCommand(testCmd)
}
