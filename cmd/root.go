package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd is the base command. When you type `cachescope` with no subcommand, this runs.
var rootCmd = &cobra.Command{
	Use:   "cachescope",
	Short: "Analyze caching and performance of web endpoints",
	Long: `
 ██████╗ █████╗  ██████╗██╗  ██╗███████╗███████╗ ██████╗ ██████╗ ██████╗ ███████╗
██╔════╝██╔══██╗██╔════╝██║  ██║██╔════╝██╔════╝██╔════╝██╔═══██╗██╔══██╗██╔════╝
██║     ███████║██║     ███████║█████╗  ███████╗██║     ██║   ██║██████╔╝█████╗
██║     ██╔══██║██║     ██╔══██║██╔══╝  ╚════██║██║     ██║   ██║██╔═══╝ ██╔══╝
╚██████╗██║  ██║╚██████╗██║  ██║███████╗███████║╚██████╗╚██████╔╝██║     ███████╗
 ╚═════╝╚═╝  ╚═╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚══════╝ ╚═════╝ ╚═════╝ ╚═╝     ╚══════╝

CacheScope - Debug CDN caching and latency like a pro.

Examples:
  cachescope analyze https://example.com
  cachescope analyze https://example.com --requests 5
  cachescope compare http://localhost:3000 https://example.com`,
}

// Execute is called by main.go — it kicks off the whole CLI
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
