package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "relia",
	Short: "Relia.io - CI/CD Release Gates and Governance for reliable LLM Applications",
	Long: `Relia is a high-performance, developer-first command-line tool 
that runs LLM evaluations in CI/CD and enforces quality, cost, latency, 
and safety boundaries (Release Gates) before production deployments.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flag definition can be placed here if needed.
}
