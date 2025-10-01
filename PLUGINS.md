# Zamski Vibe Guard - Plugin System

The Zamski Vibe Guard Docker images come with integrated testing and security tools, eliminating the need for separate installations.

## Available Docker Images

### Standard Image (k6 only)
```bash
docker pull zamskiai/vibe-guard:latest
```
**Includes:**
- Zamski Vibe Guard CLI
- k6 (performance testing)
- Basic utilities (curl, bash, jq)

### Full Image (all plugins)
```bash
docker pull zamskiai/vibe-guard:full
```
**Includes:**
- Everything in standard image
- Gitleaks (security scanning)
- Git
- Additional utilities

## Using Plugins

### k6 Performance Testing

Run k6 tests and verify results in one container:

```bash
# Run k6 test and verify in Docker
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard:latest bash -c "
  k6 run --summary-export=k6_summary.json test.js && \
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
"
```

### Gitleaks Security Scanning (Full Image)

```bash
# Run gitleaks and verify in Docker
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard:full bash -c "
  gitleaks detect --report-format json --report-path gitleaks.json && \
  zamski-vibe-guard verify --goals security-goals.yml --metrics gitleaks.json
"
```

## Adding Custom Plugins

### Method 1: Extend the Dockerfile

Create your own Dockerfile extending ours:

```dockerfile
FROM zamskiai/vibe-guard:latest

# Add your custom plugin
RUN apk add --no-cache nodejs npm
RUN npm install -g lighthouse

# Or install from binary
RUN curl -L https://example.com/tool.tar.gz | tar -xz -C /usr/local/bin/
```

Build:
```bash
docker build -t my-vibe-guard:custom .
```

### Method 2: Multi-stage Build

```dockerfile
FROM zamskiai/vibe-guard:latest AS base

FROM alpine:latest
COPY --from=base /usr/local/bin/zamski-vibe-guard /usr/local/bin/
COPY --from=base /usr/bin/k6 /usr/bin/

# Add your tools
RUN apk add --no-cache python3 py3-pip
RUN pip3 install pytest

ENTRYPOINT ["zamski-vibe-guard"]
```

## Supported Plugins (Current)

### k6 - Performance Testing
- **What it does**: Load testing, API performance
- **Metrics**: latency (p95, p99, mean), throughput, error rates
- **Usage**: `k6 run --summary-export=k6_summary.json test.js`
- **Docs**: https://k6.io/docs/

### Gitleaks - Security Scanning (Full image only)
- **What it does**: Detects secrets, credentials, API keys in code
- **Metrics**: secrets found, severity levels
- **Usage**: `gitleaks detect --report-format json`
- **Docs**: https://github.com/gitleaks/gitleaks

## Planned Plugins (v0.2+)

### JUnit - Test Coverage
- **Metrics**: test pass rate, coverage percentage
- **Integration**: Parse JUnit XML reports

### SonarQube - Code Quality
- **Metrics**: code smells, bugs, vulnerabilities
- **Integration**: Parse SonarQube JSON API

### Lighthouse - Web Performance
- **Metrics**: page load time, accessibility score
- **Integration**: Parse Lighthouse JSON reports

## Plugin Architecture

Vibe Guard uses a **collector pattern** for plugins:

```go
// Example: Adding a new collector
type MyToolCollector struct {
    sourceName string
}

func (c *MyToolCollector) CollectFromFile(path string) (map[string]map[string]float64, error) {
    // Parse your tool's output
    // Return normalized metrics
}
```

See `internal/collectors/k6/collector.go` for reference.

## Contributing Plugins

Want to add a new plugin? See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on:
1. Creating a new collector
2. Adding it to the Dockerfile
3. Updating documentation
4. Submitting a PR

## Examples

### Example 1: Performance Budget Workflow

```bash
# goals.yml
goals:
  - id: api_latency
    target: {op: "<=", value: 500}
    sources: [{name: "k6", metric: "http_req_duration_p95"}]

# Run workflow
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard bash -c "
  k6 run --summary-export=k6_summary.json perf-test.js
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
"
```

### Example 2: Security Budget Workflow (Full Image)

```bash
# security-goals.yml
goals:
  - id: no_secrets
    target: {op: "==", value: 0}
    sources: [{name: "gitleaks", metric: "secrets_found"}]

# Run workflow
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard:full bash -c "
  gitleaks detect --report-format json --report-path gitleaks.json
  zamski-vibe-guard verify --goals security-goals.yml --metrics gitleaks.json
"
```

### Example 3: Multi-Stage CI/CD

```yaml
# .github/workflows/quality-gates.yml
- name: Run Vibe Guard with k6
  run: |
    docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard bash -c "
      k6 run --summary-export=k6.json tests/perf.js
      zamski-vibe-guard verify --goals .vibe-guard/perf-goals.yml --metrics k6.json
    "
```

## FAQ

**Q: Do I need to install k6 separately?**
A: No, it's included in the Docker image.

**Q: Can I use my locally installed k6?**
A: Yes, just run `zamski-vibe-guard verify` directly with your local k6 output.

**Q: How do I add a plugin not listed here?**
A: Extend the Dockerfile or open an issue requesting official support.

**Q: Which image should I use?**
A: Use `:latest` for performance testing. Use `:full` if you need security scanning.
