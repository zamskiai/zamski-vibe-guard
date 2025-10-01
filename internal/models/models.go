package models

// Operator represents a comparison operator
type Operator string

const (
	OperatorLTE Operator = "<="
	OperatorGTE Operator = ">="
	OperatorEQ  Operator = "=="
)

// Aggregation represents how to aggregate metrics
type Aggregation string

const (
	AggregationMean   Aggregation = "mean"
	AggregationP95    Aggregation = "p95"
	AggregationLatest Aggregation = "latest"
)

// Target defines the goal target with operator and value
type Target struct {
	Op    Operator `yaml:"op" json:"op"`
	Value float64  `yaml:"value" json:"value"`
}

// Source defines where to get metrics from
type Source struct {
	Name   string `yaml:"name" json:"name"`
	Metric string `yaml:"metric" json:"metric"`
}

// Goal represents a single engineering goal
type Goal struct {
	ID          string      `yaml:"id" json:"id"`
	Title       string      `yaml:"title" json:"title"`
	Unit        string      `yaml:"unit" json:"unit"`
	Target      Target      `yaml:"target" json:"target"`
	Aggregation Aggregation `yaml:"aggregation" json:"aggregation"`
	Sources     []Source    `yaml:"sources" json:"sources"`
}

// GoalsConfig is the root configuration structure
type GoalsConfig struct {
	Goals []Goal `yaml:"goals" json:"goals"`
}

// EvaluationResult represents the result of evaluating a goal
type EvaluationResult struct {
	Goal        string   `json:"goal"`
	Pass        bool     `json:"pass"`
	Value       float64  `json:"value"`
	Target      Target   `json:"target"`
	Unit        string   `json:"unit,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
	Suggestion  string   `json:"suggestion,omitempty"`
}

// EvaluationReport is the overall evaluation report
type EvaluationReport struct {
	Results     []EvaluationResult `json:"results"`
	OverallPass bool               `json:"overall_pass"`
}

// MetricValue represents a single metric from a source
type MetricValue struct {
	Source string  `json:"source"`
	Metric string  `json:"metric"`
	Value  float64 `json:"value"`
}
