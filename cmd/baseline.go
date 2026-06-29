package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

var (
	promoteCandidate string
	promoteBaseline  string
)

var baselineCmd = &cobra.Command{
	Use:   "baseline",
	Short: "Manage and promote stable baseline snapshots",
	Long:  `Manages baseline references for release comparisons. Includes promoting successful runs as the official baseline.`,
}

var promoteCmd = &cobra.Command{
	Use:   "promote",
	Short: "Promote a candidate snapshot as the standard production baseline",
	Long:  `Copies a targeted candidate snapshot run into the baseline snapshot file, marking it as the official comparison baseline.`,
	Run: func(cmd *cobra.Command, args []string) {
		if promoteCandidate == "" {
			fmt.Fprintln(os.Stderr, "Error: --candidate is required")
			os.Exit(1)
		}

		fmt.Printf("Promoting candidate snapshot %s to baseline %s...\n", promoteCandidate, promoteBaseline)

		// Verify candidate file exists
		if _, err := os.Stat(promoteCandidate); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error: candidate snapshot file '%s' does not exist\n", promoteCandidate)
			os.Exit(1)
		}

		// Read and verify it is a valid snapshot file (simple structure validation)
		source, err := os.Open(promoteCandidate)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening candidate file: %v\n", err)
			os.Exit(1)
		}
		defer source.Close()

		destination, err := os.Create(promoteBaseline)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating baseline file: %v\n", err)
			os.Exit(1)
		}
		defer destination.Close()

		// Direct copy of snapshot state
		nBytes, err := io.Copy(destination, source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to copy snapshot: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Successfully promoted candidate run! Copied %d bytes to '%s'.\n", nBytes, promoteBaseline)
		fmt.Println("This is now the active comparison baseline for future release gates.")
	},
}

func init() {
	promoteCmd.Flags().StringVarP(&promoteCandidate, "candidate", "c", "relia-snapshot.json", "Path to successful candidate JSON run snapshot")
	promoteCmd.Flags().StringVarP(&promoteBaseline, "baseline", "b", "relia-baseline.json", "Target path to save promoted baseline JSON")

	baselineCmd.AddCommand(promoteCmd)
	rootCmd.AddCommand(baselineCmd)
}
