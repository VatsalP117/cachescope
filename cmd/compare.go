package cmd

import (
	"fmt"
	"os"
	"sync"

	"github.com/VatsalP117/cachescope/internal/analysis"
	"github.com/VatsalP117/cachescope/internal/measurement"
	"github.com/VatsalP117/cachescope/output"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:   "compare [url-a] [url-b]",
	Short: "Compare performance and caching between two URLs",
	Args:  cobra.ExactArgs(2),
	Example: `  cachescope compare http://localhost:3000 https://myprod.com
  cachescope compare https://old.example.com https://new.example.com`,
	Run: func(cmd *cobra.Command, args []string) {
		urlA, urlB := args[0], args[1]

		color.New(color.Faint).Printf("\n  Comparing:\n  A: %s\n  B: %s\n\n", urlA, urlB)

		// Run both URLs concurrently — this is the Go concurrency model in action.
		// sync.WaitGroup waits for both goroutines to finish before we proceed.
		var wg sync.WaitGroup
		var resultsA, resultsB []measurement.Result

		wg.Add(2)
		go func() {
			defer wg.Done()
			resultsA = measurement.RunMultiple(urlA, requestCount)
		}()
		go func() {
			defer wg.Done()
			resultsB = measurement.RunMultiple(urlB, requestCount)
		}()
		wg.Wait()

		// Validate results
		if len(resultsA) == 0 || resultsA[0].Error != nil {
			fmt.Fprintf(os.Stderr, "  Error fetching URL A: %v\n", resultsA[0].Error)
			os.Exit(1)
		}
		if len(resultsB) == 0 || resultsB[0].Error != nil {
			fmt.Fprintf(os.Stderr, "  Error fetching URL B: %v\n", resultsB[0].Error)
			os.Exit(1)
		}

		reportA := analysis.Build(urlA, resultsA)
		reportB := analysis.Build(urlB, resultsB)

		output.PrintCompareReport("A ("+urlA+")", "B ("+urlB+")", reportA, reportB)
	},
}

func init() {
	rootCmd.AddCommand(compareCmd)
	compareCmd.Flags().IntVarP(&requestCount, "requests", "r", 3, "Requests per URL")
}
