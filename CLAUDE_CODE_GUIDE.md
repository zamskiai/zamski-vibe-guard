# Using Zamski Vibe Guard with Claude Code

This guide shows you how to use Zamski Vibe Guard in a Claude Code session.

## Prerequisites

You've already:
1. Cloned the repo
2. Built the Docker image: `docker build -t zamskiai/vibe-guard .`

## Starting a Claude Code Session

```bash
cd ~/dev/zamski-vibe-guard/examples
claude-code
```

## Example Prompts for Claude Code

### 1. Run Demo
```
"Run the Zamski Vibe Guard demo using Docker"
```

Claude Code will execute:
```bash
docker run zamskiai/vibe-guard demo
```

### 2. Full Workflow Test
```
"Run a k6 performance test and verify it against our goals using the Docker image"
```

Claude Code will execute:
```bash
docker run --entrypoint="" -v $(pwd):/repo -w /repo zamskiai/vibe-guard bash -c "
  k6 run --summary-export=k6_summary.json test.js && \
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
"
```

### 3. Iterative Testing
```
"Run the k6 test, check if it meets our goals. If it fails, suggest ways to improve the test or adjust the goals."
```

Claude Code will:
1. Run the k6 test
2. Verify against goals
3. Analyze failures
4. Suggest improvements

### 4. Test with Stricter Goals
```
"Modify goals.yml to have a stricter latency target of 200ms, then run the test and see if it passes"
```

Claude Code will:
1. Edit `goals.yml`
2. Run the workflow
3. Show you if it passes or fails with the new target

## Expected Output

### Successful Test
```
Vibe Guard - Evaluation Results
================================

  [+] checkout_latency_p95: PASS
      Actual: 39.44ms | Target: <= 1000.00ms

================================
[PASS] All goals met
```

### Failed Test
```
Vibe Guard - Evaluation Results
================================

  [x] checkout_latency_p95: FAIL
      Actual: 1200.00ms | Target: <= 500.00ms
      Reason: Checkout response time ≤ 500ms is 1200.00ms, exceeds target of <= 500.00ms
      Fix: Consider optimizing database queries, adding caching, or using async operations

================================
[FAIL] Some goals not met
```

## Files in This Directory

- `goals.yml` - Performance goals (latency budgets)
- `test.js` - k6 load test script
- `quickstart.sh` - Interactive demo script
- `k6_summary.json` - Generated metrics (created after test runs)

## Common Tasks

### Check Current Goals
```
"Show me what goals are defined in goals.yml"
```

### Run Just the Verification
```
"Verify the existing k6_summary.json against our goals"
```

Claude Code will run:
```bash
docker run --entrypoint="" -v $(pwd):/repo -w /repo zamskiai/vibe-guard \
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
```

### Get JSON Output (for Integration)
```
"Run the verification and give me the JSON output"
```

Claude Code will add `--format json` to get machine-readable output.

## Tips

1. **Always be in the examples directory** when running tests
2. **Docker includes k6** - no need to install locally
3. **Goals are version-controlled** - edit them in your repo
4. **k6_summary.json is generated** - don't commit it (add to .gitignore)

## Troubleshooting

### "Docker image not found"
```bash
docker build -t zamskiai/vibe-guard .
```

### "Permission denied"
```bash
chmod +x quickstart.sh
```

### "Test runs but verification fails with 'no metrics found'"
Check that the goal's `metric` name matches what k6 generates. Common metrics:
- `http_req_duration_p95` - 95th percentile latency
- `http_req_duration_mean` - Average latency
- `http_req_failed_rate` - Error rate

## Next Steps

1. Modify `test.js` to test your own API
2. Adjust `goals.yml` to your performance budgets
3. Integrate into CI/CD (see main README)
