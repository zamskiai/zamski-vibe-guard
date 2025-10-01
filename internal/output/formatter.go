package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/zamskiai/zamski-vibe-guard/internal/models"
)

// Format represents the output format type
type Format string

const (
	FormatConsole Format = "console"
	FormatJSON    Format = "json"
)

// Formatter formats evaluation results
type Formatter interface {
	Format(report *models.EvaluationReport, w io.Writer) error
}

// NewFormatter creates a formatter for the specified format
func NewFormatter(format Format) Formatter {
	switch format {
	case FormatJSON:
		return &JSONFormatter{}
	case FormatConsole:
		fallthrough
	default:
		return &ConsoleFormatter{}
	}
}

// ConsoleFormatter formats output for console display
type ConsoleFormatter struct{}

// Format writes the report in console-friendly format
func (f *ConsoleFormatter) Format(report *models.EvaluationReport, w io.Writer) error {
	fmt.Fprintln(w, "\nVibe Guard - Evaluation Results")
	fmt.Fprintln(w, "================================")

	for _, result := range report.Results {
		f.formatResult(&result, w)
	}

	fmt.Fprintln(w, "\n================================")
	if report.OverallPass {
		fmt.Fprintln(w, "[PASS] All goals met")
	} else {
		fmt.Fprintln(w, "[FAIL] Some goals not met")
	}
	fmt.Fprintln(w)

	return nil
}

func (f *ConsoleFormatter) formatResult(result *models.EvaluationResult, w io.Writer) {
	icon := "+"
	status := "PASS"
	if !result.Pass {
		icon = "x"
		status = "FAIL"
	}

	fmt.Fprintf(w, "\n  [%s] %s: %s\n", icon, result.Goal, status)
	fmt.Fprintf(w, "      Actual: %.2f%s | Target: %s %.2f%s\n",
		result.Value, result.Unit,
		result.Target.Op, result.Target.Value, result.Unit)

	if !result.Pass {
		if result.Explanation != "" {
			fmt.Fprintf(w, "      Reason: %s\n", result.Explanation)
		}
		if result.Suggestion != "" {
			fmt.Fprintf(w, "      Fix: %s\n", result.Suggestion)
		}
	}
}

// JSONFormatter formats output as JSON
type JSONFormatter struct{}

// Format writes the report in JSON format
func (f *JSONFormatter) Format(report *models.EvaluationReport, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
