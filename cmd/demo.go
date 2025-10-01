package cmd

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/zamskiai/zamski-vibe-guard/internal/collectors/k6"
	"github.com/zamskiai/zamski-vibe-guard/internal/config"
	"github.com/zamskiai/zamski-vibe-guard/internal/evaluator"
	"github.com/zamskiai/zamski-vibe-guard/internal/output"
)

//go:embed demo/*
var demoFiles embed.FS

// demoCmd represents the demo command
var demoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Run a demo with bundled examples",
	Long: `Demo runs a zero-setup demonstration using bundled example files.

This shows how Zamski Vibe Guard evaluates metrics against goals without
requiring any setup. Perfect for understanding how the tool works.

Example:
  zamski-vibe-guard demo

The demo will:
1. Use bundled goals.yml (checkout latency goal)
2. Use bundled k6_summary.json (sample metrics)
3. Evaluate and display results`,
	RunE: runDemo,
}

func runDemo(cmd *cobra.Command, args []string) error {
	fmt.Println("Running Vibe Guard Demo")
	fmt.Println("=======================\n")

	// Create temp directory for demo files
	tmpDir, err := os.MkdirTemp("", "zamski-demo-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Extract demo files
	goalsPath := filepath.Join(tmpDir, "goals.yml")
	metricsPath := filepath.Join(tmpDir, "k6_summary.json")

	goalsData, err := demoFiles.ReadFile("demo/goals.yml")
	if err != nil {
		return fmt.Errorf("failed to read demo goals: %w", err)
	}

	metricsData, err := demoFiles.ReadFile("demo/k6_summary.json")
	if err != nil {
		return fmt.Errorf("failed to read demo metrics: %w", err)
	}

	if err := os.WriteFile(goalsPath, goalsData, 0644); err != nil {
		return fmt.Errorf("failed to write demo goals: %w", err)
	}

	if err := os.WriteFile(metricsPath, metricsData, 0644); err != nil {
		return fmt.Errorf("failed to write demo metrics: %w", err)
	}

	fmt.Println("Goal: Checkout latency <= 1000ms (p95)")
	fmt.Println("Source: k6 performance test\n")

	// Parse goals
	goalsConfig, err := config.ParseGoalsFile(goalsPath)
	if err != nil {
		return fmt.Errorf("failed to parse demo goals: %w", err)
	}

	// Create evaluator
	eval := evaluator.NewEvaluator(goalsConfig.Goals)

	// Collect metrics
	collector := k6.NewCollector("k6_checkout")
	metrics, err := collector.CollectFromFile(metricsPath)
	if err != nil {
		return fmt.Errorf("failed to collect demo metrics: %w", err)
	}

	// Add metrics to evaluator
	eval.AddMetrics(metrics)

	// Evaluate
	report := eval.Evaluate()

	// Format output
	formatter := output.NewFormatter(output.FormatConsole)
	if err := formatter.Format(report, os.Stdout); err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	fmt.Println("Next Steps:")
	fmt.Println("  1. Create your own goals.yml file")
	fmt.Println("  2. Run your performance tests (e.g., k6)")
	fmt.Println("  3. Run: zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json")
	fmt.Println()

	// Exit with appropriate code
	if !report.OverallPass {
		os.Exit(1)
	}

	return nil
}
