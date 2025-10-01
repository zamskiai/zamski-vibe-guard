# Real-World Example: Building a Survey App with Vibe Guard

This guide shows you how to use Zamski Vibe Guard while building a real application - a survey app with performance guardrails.

## What You'll Build

A survey application with:
- API endpoints for listing surveys and submitting responses
- Performance goals enforced at every step
- Continuous feedback during development
- CI/CD integration to prevent performance regressions

## Prerequisites

```bash
# Install Docker (includes k6)
docker pull zamskiai/vibe-guard

# Or install locally
git clone https://github.com/zamskiai/zamski-vibe-guard.git
cd zamski-vibe-guard
go build -o zamski-vibe-guard
sudo mv zamski-vibe-guard /usr/local/bin/
```

---

## Step 1: Set Up Your Project

```bash
mkdir survey-app
cd survey-app
mkdir perf-tests
```

---

## Step 2: Define Your Performance Goals

Create `perf-tests/goals.yml` with your performance budgets:

```yaml
goals:
  # API endpoints should respond quickly
  - id: api_response_p95
    title: "API response time ≤ 200ms (p95)"
    unit: "ms"
    target:
      op: "<="
      value: 200
    aggregation: "p95"
    sources:
      - name: "k6"
        metric: "http_req_duration_p95"

  # Most requests should be fast
  - id: api_response_mean
    title: "API average response time ≤ 100ms"
    unit: "ms"
    target:
      op: "<="
      value: 100
    aggregation: "mean"
    sources:
      - name: "k6"
        metric: "http_req_duration_mean"

  # Error rate should be low
  - id: error_rate
    title: "Error rate ≤ 1%"
    unit: "%"
    target:
      op: "<="
      value: 1
    aggregation: "latest"
    sources:
      - name: "k6"
        metric: "http_req_failed_rate"
```

**Why these goals?**
- **200ms p95**: 95% of users get responses in under 200ms (good UX)
- **100ms average**: Most requests are fast
- **1% error rate**: High reliability

---

## Step 3: Create k6 Performance Test

Create `perf-tests/test.js`:

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 10,         // 10 concurrent users
  duration: '30s', // Run for 30 seconds
  thresholds: {
    'http_req_duration': ['p(95)<200'], // 95% of requests < 200ms
  },
};

export default function () {
  // Test GET /surveys endpoint
  const surveyList = http.get('http://localhost:3000/api/surveys');
  check(surveyList, {
    'surveys loaded': (r) => r.status === 200,
  });

  // Test POST /surveys/:id/submit endpoint
  const payload = JSON.stringify({
    surveyId: '123',
    answers: [
      { questionId: 1, answer: 'Very satisfied' },
      { questionId: 2, answer: 5 },
    ],
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const submit = http.post(
    'http://localhost:3000/api/surveys/123/submit',
    payload,
    params
  );

  check(submit, {
    'submission successful': (r) => r.status === 200,
    'response time OK': (r) => r.timings.duration < 200,
  });

  sleep(1); // Wait 1s between iterations
}
```

---

## Step 4: Development Workflow

### 4a. Start Your App

In one terminal:
```bash
cd survey-app
npm start  # or: go run main.go, python app.py, etc.
```

### 4b. Run Performance Tests

In another terminal:
```bash
cd survey-app/perf-tests

# Using Docker (recommended - includes k6)
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6_summary.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"
```

**What happens:**
1. k6 runs 10 concurrent users hitting your API for 30 seconds
2. Metrics are saved to `k6_summary.json`
3. Vibe Guard compares metrics against your goals
4. Exit code 0 = pass, 1 = fail

---

## Step 5: Iterative Development with Claude Code

Open a Claude Code session:

```bash
cd survey-app
claude-code
```

### Example 1: First Implementation

**You**: "I just implemented the `/api/surveys` endpoint. Run the k6 test and verify if it meets our 200ms p95 goal."

**Claude**:
```bash
# Runs the test
cd perf-tests && docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6_summary.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"
```

**Result**:
```
Vibe Guard - Evaluation Results
================================

  [x] api_response_p95: FAIL
      Actual: 450.00ms | Target: <= 200.00ms
      Reason: API response time ≤ 200ms (p95) is 450.00ms, exceeds target of <= 200.00ms
      Fix: Consider optimizing database queries, adding caching, or using async operations

  [+] api_response_mean: PASS
      Actual: 85.00ms | Target: <= 100.00ms

  [+] error_rate: PASS
      Actual: 0.00% | Target: <= 1.00%

================================
[FAIL] Some goals not met
```

### Example 2: Optimization Loop

**You**: "The p95 is 450ms. Add database connection pooling."

**Claude**:
- Implements connection pooling
- Automatically runs k6 + vibe guard

**Result**:
```
  [+] api_response_p95: PASS
      Actual: 180.00ms | Target: <= 200.00ms

p95 improved from 450ms to 180ms. Goal met!
```

**You**: "Great! Now add Redis caching for survey metadata."

**Claude**:
- Implements Redis caching
- Runs k6 + vibe guard again

**Result**:
```
  [+] api_response_p95: PASS
      Actual: 85.00ms | Target: <= 200.00ms

p95 improved from 180ms to 85ms. All goals met!
```

---

## Step 6: Before Each Commit

Make it a habit (like running tests):

```bash
cd perf-tests
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6_summary.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"

# If it passes (exit code 0):
git add .
git commit -m "Add survey submission endpoint with caching"
```

---

## Step 7: CI/CD Integration

Create `.github/workflows/perf-check.yml`:

```yaml
name: Performance Check

on: [push, pull_request]

jobs:
  performance:
    runs-on: ubuntu-latest

    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: test
        ports:
          - 5432:5432

    steps:
      - uses: actions/checkout@v3

      - name: Start survey app
        run: |
          npm install
          npm start &
          sleep 10  # Wait for app to start

      - name: Run performance tests
        run: |
          cd perf-tests
          docker run --rm --entrypoint="" \
            -v $(pwd):/repo -w /repo --network=host \
            zamskiai/vibe-guard bash -c \
            "k6 run --summary-export=k6_summary.json test.js && \
             zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"

      - name: Upload results
        if: always()
        uses: actions/upload-artifact@v3
        with:
          name: performance-results
          path: perf-tests/k6_summary.json
```

**What this does:**
- Runs on every push/PR
- Starts your app + database
- Runs k6 performance tests
- Verifies against goals
- **Blocks merge if performance goals fail** (exit code 1)

---

## Step 8: Different Testing Scenarios

### Scenario A: Fast Feedback During Development

Quick test (5 VUs, 10s):
```bash
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --vus 5 --duration 10s --summary-export=k6.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6.json"
```

### Scenario B: Thorough Test Before Commit

Medium test (20 VUs, 30s):
```bash
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --vus 20 --duration 30s --summary-export=k6.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6.json"
```

### Scenario C: Production-Like Stress Test

Heavy test (100 VUs, 5min):
```bash
# Create stricter production goals
cat > perf-tests/goals-prod.yml <<EOF
goals:
  - id: api_response_p95
    title: "API response time ≤ 500ms under heavy load"
    unit: "ms"
    target:
      op: "<="
      value: 500
    aggregation: "p95"
    sources:
      - name: "k6"
        metric: "http_req_duration_p95"
EOF

# Run stress test
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --vus 100 --duration 5m --summary-export=k6.json test.js && \
   zamski-vibe-guard verify --goals goals-prod.yml --metrics k6.json"
```

---

## Step 9: Common Use Cases

### Use Case 1: Compare Before/After Optimization

```bash
# Save baseline
cp perf-tests/k6_summary.json perf-tests/k6_baseline.json

# Make optimization
# ... edit code ...

# Run test again
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6_summary.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json"

# Compare manually or build comparison script
```

### Use Case 2: Test Specific Endpoint

Create `perf-tests/test-submit.js`:
```javascript
import http from 'k6/http';

export const options = {
  vus: 50,
  duration: '1m',
};

export default function () {
  // Only test submit endpoint
  const payload = JSON.stringify({
    surveyId: '123',
    answers: [{ questionId: 1, answer: 'Yes' }],
  });

  http.post('http://localhost:3000/api/surveys/123/submit', payload, {
    headers: { 'Content-Type': 'application/json' },
  });
}
```

### Use Case 3: Dependency Update Safety Check

```bash
# Before updating
npm update

# Test performance
cd perf-tests
docker run --rm --entrypoint="" \
  -v $(pwd):/repo -w /repo --network=host \
  zamskiai/vibe-guard bash -c \
  "k6 run --summary-export=k6.json test.js && \
   zamski-vibe-guard verify --goals goals.yml --metrics k6.json"

# If pass: commit
# If fail: investigate which dependency caused regression
```

---

## Summary: The Vibe Guard Development Loop

```
1. Define goals (goals.yml)           ← One time setup
   ↓
2. Write k6 test (test.js)            ← One time setup
   ↓
3. Implement feature                  ← You or Claude
   ↓
4. Run: k6 + vibe guard verify        ← After each change
   ↓
5. If FAIL: optimize and go to step 4
   ↓
6. If PASS: commit
   ↓
7. CI/CD runs same check              ← Automatic
   ↓
8. Blocks merge if regression         ← Safety net
```

---

## Quick Reference

```bash
# Fast feedback (development)
docker run --rm --entrypoint="" -v $(pwd):/repo -w /repo --network=host zamskiai/vibe-guard \
  bash -c "k6 run --vus 5 --duration 10s --summary-export=k6.json test.js && \
           zamski-vibe-guard verify --goals goals.yml --metrics k6.json"

# Thorough test (before commit)
docker run --rm --entrypoint="" -v $(pwd):/repo -w /repo --network=host zamskiai/vibe-guard \
  bash -c "k6 run --vus 20 --duration 30s --summary-export=k6.json test.js && \
           zamski-vibe-guard verify --goals goals.yml --metrics k6.json"

# JSON output (for scripts/Claude)
docker run --rm --entrypoint="" -v $(pwd):/repo -w /repo --network=host zamskiai/vibe-guard \
  zamski-vibe-guard verify --goals goals.yml --metrics k6.json --format json | jq .
```

---

## Pro Tips

1. **Keep tests fast during development** - Use 5-10 VUs for quick feedback
2. **Test thoroughly before commit** - Use 20+ VUs for confidence
3. **Version control your goals** - Goals are code, commit them
4. **Add k6_summary.json to .gitignore** - Don't commit generated metrics
5. **Run as often as unit tests** - Make it a habit
6. **Use stricter goals for production** - Different targets for dev vs prod
7. **Let Claude run the tests** - Just tell it what you changed

---

## What's Next?

- Explore [WHEN_TO_RUN.md](WHEN_TO_RUN.md) for more guidance on when to run Vibe Guard
- Check [CLAUDE_CODE_GUIDE.md](CLAUDE_CODE_GUIDE.md) for Claude Code integration
- See [PLUGINS.md](PLUGINS.md) for security checks (gitleaks) and other tools

---

**Remember**: Vibe Guard is designed for fast feedback loops. The more often you run it, the faster you catch issues, and the less time you waste optimizing the wrong things.
