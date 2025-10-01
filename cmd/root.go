package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "zamski-vibe-guard",
	Short: "Open-source guardrail for AI-assisted coding",
	Long: `Zamski Vibe Guard is the open-source guardrail for AI-assisted coding.

Define your goals once, and we'll enforce them live in vibe coding sessions and in CI/CD.

Evaluate code against engineering goals (latency, security, quality) by:
- Parsing goals-as-code (goals.yml)
- Collecting metrics from tests (k6, etc.)
- Comparing metrics against targets
- Providing actionable feedback

Perfect for Claude, Cursor, and CI/CD pipelines.`,
	Version: version,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(verifyCmd)
	rootCmd.AddCommand(demoCmd)
}
