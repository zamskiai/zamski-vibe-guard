# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Zamski Vibe Guard** is an open-source CLI tool that acts as a guardrail for AI-assisted coding sessions and CI/CD pipelines. It evaluates code against organization-defined goals (latency, security, quality) and provides structured feedback.

**Tagline**: "Open-source guardrail for AI-assisted coding. Define your goals once, enforce them live in vibe coding sessions and CI/CD."

## Build Commands

```bash
# Build the binary
go build -o zamski-vibe-guard

# Run tests (currently basic integration tests)
go test ./...

# Run the demo
./zamski-vibe-guard demo

# Run verify with examples
./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json

# Build Docker image
docker build -t zamskiai/vibe-guard .

# Run in Docker
docker run zamskiai/vibe-guard demo
```

## Architecture Overview

### High-Level Flow

```
Goals Definition (goals.yml)
    ↓
Config Parser (validates schema)
    ↓
Metrics Collection (k6, etc.)
    ↓
Evaluation Engine (compare metrics vs targets)
    ↓
Output Formatter (console [+]/[x] or JSON)
```

### Directory Structure

```
zamski-vibe-guard/
├── cmd/                    # CLI commands (Cobra)
│   ├── root.go            # Root command & CLI setup
│   ├── verify.go          # Verify command (main use case)
│   ├── demo.go            # Demo command (zero-setup)
│   └── demo/              # Embedded demo files
│       ├── goals.yml
│       └── k6_summary.json
├── internal/              # Private application code
│   ├── models/            # Domain models
│   │   └── models.go      # Goal, Target, EvaluationResult, etc.
│   ├── config/            # Configuration parsing
│   │   └── parser.go      # Parse & validate goals.yml
│   ├── evaluator/         # Core evaluation logic
│   │   └── engine.go      # Compare metrics vs goals
│   ├── collectors/        # Metrics collectors (plugins)
│   │   └── k6/
│   │       └── collector.go # k6 JSON parser
│   └── output/            # Output formatters
│       └── formatter.go   # Console & JSON formatters
├── examples/              # User-facing examples
│   ├── goals.yml
│   ├── k6_summary.json
│   └── demo.sh
├── main.go                # Entry point
├── go.mod                 # Go module definition
├── Dockerfile             # Docker image
└── .github/workflows/     # CI/CD pipelines
    ├── ci.yml             # Build & test
    └── release.yml        # Release binaries & Docker
```

### Core Components

#### 1. Models (`internal/models/models.go`)

Defines the domain model:
- `Goal`: Engineering goal definition (id, title, unit, target, aggregation, sources)
- `Target`: Target value with operator (`<=`, `>=`, `==`)
- `EvaluationResult`: Result of evaluating a goal (pass/fail, value, explanation, suggestion)
- `EvaluationReport`: Overall report with all results

#### 2. Config Parser (`internal/config/parser.go`)

- Parses `goals.yml` using Viper
- Validates schema (required fields, valid operators, valid aggregations)
- Supported operators: `<=`, `>=`, `==`
- Supported aggregations: `mean`, `p95`, `latest`

#### 3. Evaluation Engine (`internal/evaluator/engine.go`)

Core logic that:
- Collects metric values from sources
- Aggregates values (mean, p95, latest)
- Compares against targets using operators
- Generates pass/fail results with explanations
- Creates suggestions for failed goals (latency → caching, security → env vars, etc.)

**Key functions**:
- `NewEvaluator(goals)`: Create evaluator with goals
- `AddMetric(source, metric, value)`: Add metric data
- `Evaluate()`: Run evaluation and return report

#### 4. Collectors (`internal/collectors/k6/collector.go`)

Metrics collectors are plugins that parse tool-specific output:
- **k6 collector**: Parses k6 JSON summary
  - Extracts trend metrics: `p95`, `mean`, `max`, `min`
  - Extracts counter metrics: `count`
  - Extracts rate metrics: `rate`

**Pattern for adding new collectors**:
1. Create `internal/collectors/{tool}/collector.go`
2. Implement `CollectFromFile(path) (map[string]map[string]float64, error)`
3. Register in verify command

#### 5. Output Formatters (`internal/output/formatter.go`)

Two formatters:
- **Console**: Human-friendly with status markers ([+]/[x]), explanations, suggestions
- **JSON**: Machine-readable for Claude/Cursor integration

### CLI Commands (Cobra)

#### `verify` - Main Command

Compare metrics against goals:
```bash
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json [--format console|json]
```

**Flow**:
1. Parse goals.yml
2. Collect metrics from file (auto-detect k6 format)
3. Evaluate metrics against goals
4. Format output (console or JSON)
5. Exit with code 0 (pass) or 1 (fail)

#### `demo` - Zero-Setup Demo

Runs bundled example:
```bash
zamski-vibe-guard demo
```

**Uses embedded files** (`//go:embed demo/*`) for instant demo without setup.

## Development Workflow

### Adding a New Goal Operator

1. Add operator constant to `internal/models/models.go`:
   ```go
   OperatorNE Operator = "!="
   ```

2. Update validation in `internal/config/parser.go`:
   ```go
   func isValidOperator(op models.Operator) bool {
       return op == models.OperatorLTE || ... || op == models.OperatorNE
   }
   ```

3. Add comparison logic in `internal/evaluator/engine.go`:
   ```go
   case models.OperatorNE:
       return math.Abs(value-target) > 0.0001
   ```

### Adding a New Metrics Collector

1. Create `internal/collectors/{tool}/collector.go`
2. Implement collector interface:
   ```go
   type Collector struct {
       sourceName string
   }

   func NewCollector(sourceName string) *Collector
   func (c *Collector) CollectFromFile(path string) (map[string]map[string]float64, error)
   ```

3. Update `cmd/verify.go` to support new tool (for MVP, k6 is hardcoded)

### Adding a New Aggregation

1. Add to `internal/models/models.go`:
   ```go
   AggregationP99 Aggregation = "p99"
   ```

2. Update validation in `internal/config/parser.go`

3. Implement in `internal/evaluator/engine.go`:
   ```go
   case models.AggregationP99:
       return calculateP99(values)
   ```

## Key Dependencies

- **github.com/spf13/cobra**: CLI framework
- **github.com/spf13/viper**: Configuration management
- **gopkg.in/yaml.v3**: YAML parsing for goals.yml

## Goals-as-Code Schema

```yaml
goals:
  - id: string              # Unique identifier
    title: string           # Human-readable description
    unit: string            # Unit of measurement (ms, count, %)
    target:
      op: string           # Operator: <=, >=, ==
      value: number        # Target value
    aggregation: string    # Aggregation: mean, p95, latest
    sources:
      - name: string       # Source name (matches collector source)
        metric: string     # Metric name to extract
```

## Claude/Cursor Integration

Zamski is designed to be called as a tool by Claude/Cursor:

**Tool Spec**:
```json
{
  "name": "zamski_eval",
  "description": "Evaluate code against engineering goals",
  "parameters": {
    "goals_file": {"type": "string"},
    "metrics_file": {"type": "string"}
  }
}
```

**Workflow**:
1. Claude writes code
2. Claude calls `zamski_eval` tool
3. Zamski returns JSON with pass/fail + suggestions
4. Claude adjusts code based on feedback
5. Repeat until goals pass

## Testing

### Integration Tests
Run built-in examples to verify functionality:
```bash
./zamski-vibe-guard demo
./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json
```

### Manual Testing
Create test scenarios with different goal values:
```bash
# Test passing scenario
./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json

# Test failing scenario (edit goals.yml to set stricter target)
# Change target value to 500ms, then run verify again
```

## Release Process

1. Tag version: `git tag v0.1.0`
2. Push tag: `git push origin v0.1.0`
3. GitHub Actions automatically:
   - Builds binaries for Linux/macOS/Windows
   - Creates GitHub release
   - Builds and pushes Docker image

## Future Enhancements (v0.2+)

- **Gitleaks collector**: Security metrics (secrets found)
- **eval command with --run**: Execute build/run commands before verification
- **dev watch mode**: Continuous evaluation during development
- **Multi-source aggregation**: Combine metrics from multiple sources
- **Custom metric mappings**: Map tool-specific names to generic names

## Common Patterns

### Exit Codes
- Always use exit code 0 for pass, 1 for fail
- This allows CI/CD to block on failures

### Error Handling
- Use `fmt.Errorf` with `%w` for error wrapping
- Return errors up the stack to CLI layer for display

### Console Output
- Use clean, professional formatting with `[+]` for pass, `[x]` for fail
- Provide actionable suggestions for failures (labeled as "Fix:")
- Use clear section headers with equals signs for visual separation

### JSON Output
- Always valid JSON (test with `jq`)
- Include all relevant fields for programmatic consumption
