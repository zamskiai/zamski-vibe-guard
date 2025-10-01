# Examples

This directory contains ready-to-run examples demonstrating Zamski Vibe Guard workflows.

## Quick Start

### Option 1: Interactive Quickstart (Recommended)

```bash
./quickstart.sh
```

This will walk you through:
1. Viewing performance goals
2. Running a k6 load test
3. Evaluating metrics against goals

### Option 2: Docker (All-in-One)

```bash
docker run -v $(pwd):/repo -w /repo zamskiai/vibe-guard bash -c "
  k6 run --summary-export=k6_summary.json test.js && \
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
"
```

### Option 3: Step-by-Step

```bash
# 1. Run k6 test (requires k6 installed)
k6 run --summary-export=k6_summary.json test.js

# 2. Verify against goals
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json

# 3. Get JSON output (for CI/CD or Claude Code)
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json --format json
```

## Files

### `goals.yml`
Performance goals definition:
- Checkout latency must be ≤ 1000ms (p95)

### `test.js`
k6 load test script:
- Tests a public API endpoint
- Runs 10 virtual users for 10 seconds
- Generates metrics compatible with goals.yml

### `k6_summary.json`
Pre-generated k6 metrics (for demo without k6 installed)

### `quickstart.sh`
Interactive demonstration script

### `demo.sh`
Original demo script (legacy)

## Modifying for Your Use Case

### Change Performance Targets

Edit `goals.yml`:
```yaml
goals:
  - id: checkout_latency_p95
    target:
      op: "<="
      value: 500  # Change from 1000ms to 500ms
```

### Test Your Own API

Edit `test.js`:
```javascript
export default function () {
  const res = http.get('https://your-api.com/endpoint');
  // ... rest of test
}
```

### Add More Goals

Edit `goals.yml`:
```yaml
goals:
  - id: api_latency_p95
    title: "API response time ≤ 1000ms"
    unit: "ms"
    target: {op: "<=", value: 1000}
    aggregation: "p95"
    sources:
      - name: "k6"
        metric: "http_req_duration_p95"

  - id: error_rate
    title: "Error rate ≤ 1%"
    unit: "%"
    target: {op: "<=", value: 1}
    aggregation: "latest"
    sources:
      - name: "k6"
        metric: "http_req_failed_rate"
```

## Expected Output

### When Goals Pass:
```
Vibe Guard - Evaluation Results
================================

  [+] checkout_latency_p95: PASS
      Actual: 850.70ms | Target: <= 1000.00ms

================================
[PASS] All goals met
```

### When Goals Fail:
```
Vibe Guard - Evaluation Results
================================

  [x] checkout_latency_p95: FAIL
      Actual: 1200.00ms | Target: <= 1000.00ms
      Reason: Checkout response time ≤ 1s is 1200.00ms, exceeds target of <= 1000.00ms
      Fix: Consider optimizing database queries, adding caching, or using async operations

================================
[FAIL] Some goals not met
```

## Use with Claude Code

In a Claude Code session:

```
"Go to the examples directory and run the k6 performance test.
Verify the results against goals.yml and tell me if we pass or fail."
```

Claude Code will execute the workflow and provide feedback.

## Troubleshooting

### k6 not found?
- Use Docker: `docker run --rm -v $(pwd):/app -w /app grafana/k6 run test.js`
- Or install k6: https://k6.io/docs/get-started/installation/

### zamski-vibe-guard not found?
```bash
cd ..
go build -o zamski-vibe-guard
sudo mv zamski-vibe-guard /usr/local/bin/
```

### Test fails with network errors?
The test uses `https://test-api.k6.io` which requires internet. Update `test.js` to test localhost if needed.
