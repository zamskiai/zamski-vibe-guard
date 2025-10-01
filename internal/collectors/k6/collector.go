package k6

import (
	"encoding/json"
	"fmt"
	"os"
)

// K6Summary represents the k6 JSON summary structure
type K6Summary struct {
	Metrics map[string]K6Metric `json:"metrics"`
}

// K6Metric represents a single k6 metric
// k6 outputs metrics as a flat map of float64 values
type K6Metric map[string]interface{}

// Collector collects metrics from k6 JSON output
type Collector struct {
	sourceName string
}

// NewCollector creates a new k6 collector
func NewCollector(sourceName string) *Collector {
	return &Collector{
		sourceName: sourceName,
	}
}

// CollectFromFile reads k6 metrics from a JSON file
func (c *Collector) CollectFromFile(path string) (map[string]map[string]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read k6 summary file: %w", err)
	}

	var summary K6Summary
	if err := json.Unmarshal(data, &summary); err != nil {
		return nil, fmt.Errorf("failed to parse k6 summary JSON: %w", err)
	}

	return c.extractMetrics(&summary), nil
}

// extractMetrics extracts relevant metrics from k6 summary
func (c *Collector) extractMetrics(summary *K6Summary) map[string]map[string]float64 {
	result := make(map[string]map[string]float64)
	result[c.sourceName] = make(map[string]float64)

	for metricName, metric := range summary.Metrics {
		// k6 metrics are a flat map - extract common percentiles and stats

		// Extract p95 (k6 format: "p(95)")
		if p95, ok := metric["p(95)"].(float64); ok {
			result[c.sourceName][metricName+"_p95"] = p95
		}

		// Extract p99
		if p99, ok := metric["p(99)"].(float64); ok {
			result[c.sourceName][metricName+"_p99"] = p99
		}

		// Extract p90
		if p90, ok := metric["p(90)"].(float64); ok {
			result[c.sourceName][metricName+"_p90"] = p90
		}

		// Extract mean/avg
		if mean, ok := metric["avg"].(float64); ok {
			result[c.sourceName][metricName+"_mean"] = mean
		}

		// Extract max
		if max, ok := metric["max"].(float64); ok {
			result[c.sourceName][metricName+"_max"] = max
		}

		// Extract min
		if min, ok := metric["min"].(float64); ok {
			result[c.sourceName][metricName+"_min"] = min
		}

		// Extract count (for counters)
		if count, ok := metric["count"].(float64); ok {
			result[c.sourceName][metricName+"_count"] = count
		}

		// Extract rate
		if rate, ok := metric["rate"].(float64); ok {
			result[c.sourceName][metricName+"_rate"] = rate
		}

		// Extract value (for gauges)
		if value, ok := metric["value"].(float64); ok {
			result[c.sourceName][metricName+"_value"] = value
		}
	}

	return result
}

// NormalizeMetrics converts k6 metrics to standard format
// This allows custom metric names to be mapped to goal sources
func NormalizeMetrics(metrics map[string]map[string]float64, mappings map[string]string) map[string]map[string]float64 {
	if len(mappings) == 0 {
		return metrics
	}

	result := make(map[string]map[string]float64)
	for source, sourceMetrics := range metrics {
		result[source] = make(map[string]float64)
		for metricName, value := range sourceMetrics {
			// Apply mapping if exists
			if mappedName, ok := mappings[metricName]; ok {
				result[source][mappedName] = value
			} else {
				result[source][metricName] = value
			}
		}
	}

	return result
}
