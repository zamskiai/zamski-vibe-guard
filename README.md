# Zamski Vibe Guard

[![Build Status](https://github.com/zamskiai/zamski-vibe-guard/actions/workflows/ci.yml/badge.svg)](https://github.com/zamskiai/zamski-vibe-guard/actions)
[![Release](https://img.shields.io/github/v/release/zamskiai/zamski-vibe-guard)](https://github.com/zamskiai/zamski-vibe-guard/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

> **Open-source guardrail for AI-assisted coding.**
> Define your goals once, and enforce them live in vibe coding sessions and CI/CD pipelines.

Zamski Vibe Guard is a lightweight CLI tool that lets engineering teams declare **Goals-as-Code** and automatically evaluate code against them.
It integrates seamlessly with AI coding agents (Claude, Cursor) via JSON output and blocks bad merges in CI/CD.

---

## Features

- **Goals-as-Code**: declarative YAML goals (like Terraform for OKRs)
- **K6 Integration**: enforce latency/perf budgets
- **Evaluation Engine**: operators `<=, >=, ==` and aggregations `mean, p95, latest`
- **Multi-format Output**: human-friendly console + machine-friendly JSON
- **Zero-Setup Demo**: run `demo` for an instant "aha" moment
- **CI/CD Ready**: exit codes for merge blocking, Docker support

---

## Quickstart

### Try it in 30 seconds (zero setup)

```bash
# Option 1: Docker (fastest)
docker run --rm zamskiai/vibe-guard demo

# Option 2: Build from source
git clone https://github.com/zamskiai/zamski-vibe-guard.git
cd zamski-vibe-guard
go build -o zamski-vibe-guard
./zamski-vibe-guard demo
```

Output:
```
Running Vibe Guard Demo
=======================

Goal: Checkout latency <= 1000ms (p95)
Source: k6 performance test

Vibe Guard - Evaluation Results
================================

  [+] checkout_latency_p95: PASS
      Actual: 850.70ms | Target: <= 1000.00ms

================================
[PASS] All goals met
```

### Full Workflow Example (with k6)

```bash
cd examples

# Using Docker (includes k6 built-in)
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6_summary.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"

# Or run the interactive quickstart script
./quickstart.sh
```

### Real-World Example

See **[EXAMPLE_SURVEY_APP.md](EXAMPLE_SURVEY_APP.md)** for a complete walkthrough of building a survey app with Vibe Guard integrated at every step.

### Installation Options

```bash
# Option 1: Build from source
git clone https://github.com/zamskiai/zamski-vibe-guard.git
cd zamski-vibe-guard
go build -o zamski-vibe-guard
sudo mv zamski-vibe-guard /usr/local/bin/

# Option 2: Docker (includes k6)
docker pull zamskiai/vibe-guard

# Option 3: Download pre-built binaries
# See https://github.com/zamskiai/zamski-vibe-guard/releases
```

---

## Usage

### 1. Define Your Goals

Create a `goals.yml` file:

```yaml
goals:
  - id: checkout_latency_p95
    title: "Checkout response time ≤ 1s"
    unit: "ms"
    target:
      op: "<="
      value: 1000
    aggregation: "p95"
    sources:
      - name: "k6"
        metric: "http_req_duration_p95"
```

**Supported operators**: `<=`, `>=`, `==`
**Supported aggregations**: `mean`, `p95`, `latest`

### 2. Run Your Tests

Run your performance tests (e.g., k6) and generate metrics:

```bash
k6 run --summary-export=k6_summary.json test.js
```

### 3. Verify Against Goals

```bash
./zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
```

Output:
```
Vibe Guard - Evaluation Results
================================

  [+] checkout_latency_p95: PASS
      Actual: 850.70ms | Target: <= 1000.00ms

================================
[PASS] All goals met
```

### 4. Use JSON Output (for Claude/AI Integration)

```bash
./zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json --format json
```

Output:
```json
{
  "results": [
    {
      "goal": "checkout_latency_p95",
      "pass": true,
      "value": 850.7,
      "target": {
        "op": "<=",
        "value": 1000
      },
      "unit": "ms"
    }
  ],
  "overall_pass": true
}
```

## Commands

### `verify`

Compare metrics against goals:

```bash
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json [--format console|json]
```

**Flags**:
- `--goals, -g`: Path to goals.yml file (default: `goals.yml`)
- `--metrics, -m`: Path to metrics JSON file (required)
- `--format, -f`: Output format: `console` or `json` (default: `console`)

**Exit codes**:
- `0`: All goals passed
- `1`: One or more goals failed

### `demo`

Run a zero-setup demo with bundled examples:

```bash
zamski-vibe-guard demo
```

## CI/CD Integration

### GitHub Actions

```yaml
name: Verify Goals
on: [pull_request]

jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Install Zamski Vibe Guard
        run: |
          wget https://github.com/zamskiai/zamski-vibe-guard/releases/latest/download/zamski-vibe-guard-linux-amd64
          chmod +x zamski-vibe-guard-linux-amd64
          sudo mv zamski-vibe-guard-linux-amd64 /usr/local/bin/zamski-vibe-guard

      - name: Run performance tests
        run: k6 run --summary-export=k6_summary.json test.js

      - name: Verify goals
        run: zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
```

### Docker (with k6 included)

The Docker image includes k6 for performance testing:

```bash
# Run demo
docker run zamskiai/vibe-guard demo

# Run k6 test and verify in one command
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard bash -c "
  k6 run --summary-export=k6_summary.json test.js && \
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
"
```

**Image variants:**
- `zamskiai/vibe-guard:latest` - Standard (includes k6)
- `zamskiai/vibe-guard:full` - All plugins (k6, gitleaks, etc.)

See [PLUGINS.md](PLUGINS.md) for details on available plugins and extending the Docker image.

## Claude/Cursor Integration

Zamski Vibe Guard is designed to integrate with Claude and Cursor as a tool call.

### Claude Tool Spec

```json
{
  "name": "zamski_eval",
  "description": "Evaluate code against engineering goals by running tests and comparing metrics",
  "parameters": {
    "type": "object",
    "properties": {
      "goals_file": {"type": "string", "description": "Path to goals.yml"},
      "metrics_file": {"type": "string", "description": "Path to metrics JSON file"}
    },
    "required": ["goals_file", "metrics_file"]
  }
}
```

### Example Workflow

1. Claude writes code
2. Claude calls `zamski_eval` tool
3. Zamski evaluates metrics against goals
4. Claude receives structured JSON feedback
5. Claude adjusts code if goals fail
6. Repeat until all goals pass

## Architecture

```
┌─────────────────┐
│   goals.yml     │  Goals-as-Code
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Config Parser  │  Parse & validate goals
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Metrics         │  Collect from k6, etc.
│ Collectors      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Evaluation     │  Compare metrics vs targets
│  Engine         │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Output         │  Console ([+]/[x]) or JSON
│  Formatter      │
└─────────────────┘
```

## Supported Metrics Sources

### k6 (Performance Testing)

Zamski automatically extracts metrics from k6 JSON summary output:

- **Trend metrics**: `p95`, `mean`, `max`, `min`
- **Counter metrics**: `count`
- **Rate metrics**: `rate`

Example k6 metric mapping:
- `http_req_duration` → `http_req_duration_p95`, `http_req_duration_mean`, etc.

## Examples & Guides

- **[EXAMPLE_SURVEY_APP.md](EXAMPLE_SURVEY_APP.md)** - Complete real-world example: building a survey app with Vibe Guard
- **[WHEN_TO_RUN.md](WHEN_TO_RUN.md)** - When to run Vibe Guard in your development workflow
- **[CLAUDE_CODE_GUIDE.md](CLAUDE_CODE_GUIDE.md)** - Using Vibe Guard with Claude Code
- **`examples/`** directory:
  - `goals.yml` - Sample goals definition
  - `test.js` - Sample k6 performance test
  - `k6_summary.json` - Sample k6 metrics
  - `quickstart.sh` - Interactive demo script

## Roadmap

### v0.1 (MVP) - Completed
- Goals-as-Code parser
- k6 metrics collector
- Evaluation engine
- Console & JSON output
- `verify` and `demo` commands

### v0.2 - Coming Soon
- Gitleaks integration (security metrics)
- `eval` command with `--run` flag
- Multi-source aggregation
- Custom metric mappings

### v0.3 - Future
- `dev` watch mode
- Additional metrics sources (JUnit, SonarQube, etc.)
- AI-powered suggestions
- Web dashboard

## Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Add tests
4. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Credits

Built by the Zamski team to make AI-assisted coding safer and more aligned with engineering goals.

---

**Tagline**: Zamski writes the code. Vibe Guard judges it. You ship with confidence.
