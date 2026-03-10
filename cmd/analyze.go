package cmd

import (
	"fmt"
	"os"

	"github.com/VatsalP117/cachescope/internal/analysis"
	"github.com/VatsalP117/cachescope/internal/measurement"
	"github.com/VatsalP117/cachescope/output"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var requestCount int

var analyzeCmd = &cobra.Command{
	Use:   "analyze [url]",
	Short: "Analyze caching and performance of a URL",
	Args:  cobra.ExactArgs(1),
	Example: `  cachescope analyze https://example.com
  cachescope analyze https://example.com --requests 5`,
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]

		color.New(color.Faint).Printf("\n  Sending %d request(s) to %s...\n", requestCount, url)

		results := measurement.RunMultiple(url, requestCount)

		// Check if all requests failed
		allFailed := true
		for _, r := range results {
			if r.Error == nil {
				allFailed = false
				break
			}
		}
		if allFailed {
			fmt.Fprintf(os.Stderr, "  Error: all requests failed — is the URL reachable?\n")
			if len(results) > 0 && results[0].Error != nil {
				fmt.Fprintf(os.Stderr, "  Details: %v\n\n", results[0].Error)
			}
			os.Exit(1)
		}

		// Filter out failed requests
		var good []measurement.Result
		for _, r := range results {
			if r.Error == nil {
				good = append(good, r)
			}
		}

		report := analysis.Build(url, good)
		output.PrintReport(report)
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
	analyzeCmd.Flags().IntVarP(&requestCount, "requests", "r", 3,
		"Number of requests to send (more = better cache pattern detection)")
}
