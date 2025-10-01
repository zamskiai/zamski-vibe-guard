package evaluator

import (
	"fmt"
	"math"

	"github.com/zamskiai/zamski-vibe-guard/internal/models"
)

// Evaluator evaluates goals against metrics
type Evaluator struct {
	goals   []models.Goal
	metrics map[string]map[string]float64 // source -> metric -> value
}

// NewEvaluator creates a new evaluator
func NewEvaluator(goals []models.Goal) *Evaluator {
	return &Evaluator{
		goals:   goals,
		metrics: make(map[string]map[string]float64),
	}
}

// AddMetric adds a metric value from a source
func (e *Evaluator) AddMetric(source, metric string, value float64) {
	if e.metrics[source] == nil {
		e.metrics[source] = make(map[string]float64)
	}
	e.metrics[source][metric] = value
}

// AddMetrics adds multiple metrics from a map
func (e *Evaluator) AddMetrics(metrics map[string]map[string]float64) {
	for source, sourceMetrics := range metrics {
		for metric, value := range sourceMetrics {
			e.AddMetric(source, metric, value)
		}
	}
}

// Evaluate evaluates all goals and returns a report
func (e *Evaluator) Evaluate() *models.EvaluationReport {
	results := make([]models.EvaluationResult, 0, len(e.goals))
	overallPass := true

	for _, goal := range e.goals {
		result := e.evaluateGoal(goal)
		results = append(results, result)
		if !result.Pass {
			overallPass = false
		}
	}

	return &models.EvaluationReport{
		Results:     results,
		OverallPass: overallPass,
	}
}

func (e *Evaluator) evaluateGoal(goal models.Goal) models.EvaluationResult {
	// Collect values from all sources
	values := make([]float64, 0, len(goal.Sources))
	for _, source := range goal.Sources {
		if sourceMetrics, ok := e.metrics[source.Name]; ok {
			if value, ok := sourceMetrics[source.Metric]; ok {
				values = append(values, value)
			}
		}
	}

	// If no values found, mark as fail
	if len(values) == 0 {
		return models.EvaluationResult{
			Goal:        goal.ID,
			Pass:        false,
			Value:       0,
			Target:      goal.Target,
			Unit:        goal.Unit,
			Explanation: "No metrics found from specified sources",
			Suggestion:  "Ensure metrics are being collected and sources are correctly configured",
		}
	}

	// Aggregate values
	aggregatedValue := aggregate(values, goal.Aggregation)

	// Compare against target
	pass := compare(aggregatedValue, goal.Target.Op, goal.Target.Value)

	result := models.EvaluationResult{
		Goal:   goal.ID,
		Pass:   pass,
		Value:  aggregatedValue,
		Target: goal.Target,
		Unit:   goal.Unit,
	}

	// Add explanation and suggestion if failed
	if !pass {
		result.Explanation = generateExplanation(goal, aggregatedValue)
		result.Suggestion = generateSuggestion(goal)
	}

	return result
}

// aggregate applies an aggregation function to values
func aggregate(values []float64, agg models.Aggregation) float64 {
	if len(values) == 0 {
		return 0
	}

	switch agg {
	case models.AggregationMean:
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		return sum / float64(len(values))

	case models.AggregationP95:
		// Simple p95: sort and take 95th percentile
		// For MVP, we'll use a simple approximation
		if len(values) == 1 {
			return values[0]
		}
		// Find max as p95 approximation (real implementation would sort)
		max := values[0]
		for _, v := range values {
			if v > max {
				max = v
			}
		}
		return max

	case models.AggregationLatest:
		return values[len(values)-1]

	default:
		return values[0]
	}
}

// compare compares a value against a target using an operator
func compare(value float64, op models.Operator, target float64) bool {
	switch op {
	case models.OperatorLTE:
		return value <= target
	case models.OperatorGTE:
		return value >= target
	case models.OperatorEQ:
		// Use epsilon for floating point comparison
		return math.Abs(value-target) < 0.0001
	default:
		return false
	}
}

// generateExplanation creates a human-readable explanation for a failed goal
func generateExplanation(goal models.Goal, actualValue float64) string {
	return fmt.Sprintf("%s is %.2f%s, exceeds target of %s %.2f%s",
		goal.Title,
		actualValue,
		goal.Unit,
		goal.Target.Op,
		goal.Target.Value,
		goal.Unit,
	)
}

// generateSuggestion creates a suggestion for improving a failed goal
func generateSuggestion(goal models.Goal) string {
	// For MVP, return generic suggestions
	// In production, this could be AI-powered or rule-based
	switch {
	case contains(goal.ID, "latency") || contains(goal.Title, "latency"):
		return "Consider optimizing database queries, adding caching, or using async operations"
	case contains(goal.ID, "security") || contains(goal.Title, "security"):
		return "Review code for hardcoded secrets, use environment variables or secret management"
	default:
		return "Review the implementation and optimize for the target metric"
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
