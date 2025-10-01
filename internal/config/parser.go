package config

import (
	"fmt"
	"os"

	"github.com/zamskiai/zamski-vibe-guard/internal/models"
	"gopkg.in/yaml.v3"
)

// ParseGoalsFile reads and parses a goals.yml file
func ParseGoalsFile(path string) (*models.GoalsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read goals file: %w", err)
	}

	var config models.GoalsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse goals YAML: %w", err)
	}

	if err := ValidateGoals(&config); err != nil {
		return nil, fmt.Errorf("invalid goals configuration: %w", err)
	}

	return &config, nil
}

// ValidateGoals validates the goals configuration
func ValidateGoals(config *models.GoalsConfig) error {
	if len(config.Goals) == 0 {
		return fmt.Errorf("no goals defined")
	}

	for i, goal := range config.Goals {
		if err := validateGoal(&goal, i); err != nil {
			return err
		}
	}

	return nil
}

func validateGoal(goal *models.Goal, index int) error {
	// Validate required fields
	if goal.ID == "" {
		return fmt.Errorf("goal at index %d: id is required", index)
	}
	if goal.Title == "" {
		return fmt.Errorf("goal %s: title is required", goal.ID)
	}
	if goal.Unit == "" {
		return fmt.Errorf("goal %s: unit is required", goal.ID)
	}

	// Validate operator
	if !isValidOperator(goal.Target.Op) {
		return fmt.Errorf("goal %s: invalid operator '%s' (must be <=, >=, or ==)", goal.ID, goal.Target.Op)
	}

	// Validate aggregation
	if !isValidAggregation(goal.Aggregation) {
		return fmt.Errorf("goal %s: invalid aggregation '%s' (must be mean, p95, or latest)", goal.ID, goal.Aggregation)
	}

	// Validate sources
	if len(goal.Sources) == 0 {
		return fmt.Errorf("goal %s: at least one source is required", goal.ID)
	}

	for j, source := range goal.Sources {
		if source.Name == "" {
			return fmt.Errorf("goal %s: source at index %d: name is required", goal.ID, j)
		}
		if source.Metric == "" {
			return fmt.Errorf("goal %s: source at index %d: metric is required", goal.ID, j)
		}
	}

	return nil
}

func isValidOperator(op models.Operator) bool {
	return op == models.OperatorLTE || op == models.OperatorGTE || op == models.OperatorEQ
}

func isValidAggregation(agg models.Aggregation) bool {
	return agg == models.AggregationMean || agg == models.AggregationP95 || agg == models.AggregationLatest
}
