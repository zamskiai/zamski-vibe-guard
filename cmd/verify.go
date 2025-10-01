package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zamskiai/zamski-vibe-guard/internal/collectors/k6"
	"github.com/zamskiai/zamski-vibe-guard/internal/config"
	"github.com/zamskiai/zamski-vibe-guard/internal/evaluator"
	"github.com/zamskiai/zamski-vibe-guard/internal/output"
)

var (
	goalsFile   string
	metricsFile string
	outputFormat string
)

// verifyCmd represents the verify command
var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify metrics against goals",
	Long: `Verify compares collected metrics against defined goals.

Example:
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json

This will:
1. Parse your goals.yml file
2. Load metrics from k6_summary.json
3. Evaluate metrics against goals
4. Display results with pass/fail status`,
	RunE: runVerify,
}

func init() {
	verifyCmd.Flags().StringVarP(&goalsFile, "goals", "g", "goals.yml", "Path to goals.yml file")
	verifyCmd.Flags().StringVarP(&metricsFile, "metrics", "m", "", "Path to metrics JSON file (e.g., k6_summary.json)")
	verifyCmd.Flags().StringVarP(&outputFormat, "format", "f", "console", "Output format: console or json")
	verifyCmd.MarkFlagRequired("metrics")
}

func runVerify(cmd *cobra.Command, args []string) error {
	// Parse goals
	goalsConfig, err := config.ParseGoalsFile(goalsFile)
	if err != nil {
		return fmt.Errorf("failed to parse goals: %w", err)
	}

	// Create evaluator
	eval := evaluator.NewEvaluator(goalsConfig.Goals)

	// Collect metrics from k6 (assuming k6 format for now)
	// In the future, we'll auto-detect format or allow specifying collector type
	collector := k6.NewCollector("k6")
	metrics, err := collector.CollectFromFile(metricsFile)
	if err != nil {
		return fmt.Errorf("failed to collect metrics: %w", err)
	}

	// Add metrics to evaluator
	eval.AddMetrics(metrics)

	// Evaluate
	report := eval.Evaluate()

	// Format output
	var format output.Format
	if outputFormat == "json" {
		format = output.FormatJSON
	} else {
		format = output.FormatConsole
	}

	formatter := output.NewFormatter(format)
	if err := formatter.Format(report, os.Stdout); err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	// Exit with appropriate code
	if !report.OverallPass {
		os.Exit(1)
	}

	return nil
}
