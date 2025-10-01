# When to Run Vibe Guard

Zamski Vibe Guard is designed to give you **continuous feedback** throughout your development workflow. Here's when to run it:

## Recommended Checkpoints

### 1. After Every Significant Code Change
Run Vibe Guard after completing a logical unit of work:

```bash
# Just added caching layer
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json

# Just optimized database query
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
```

**Claude Code Example:**
```
"I just added Redis caching to the checkout endpoint.
Run k6 and verify if this improved our p95 latency."
```

### 2. Before Every Commit
Make it a habit - similar to running tests:

```bash
# Pre-commit workflow
k6 run --summary-export=k6_summary.json test.js
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
git commit -m "Optimize checkout endpoint"
```

**Claude Code Example:**
```
"I'm ready to commit this optimization.
Run the performance test and verify goals before I commit."
```

### 3. During Active Development (Live Feedback)
When iterating on performance-sensitive code:

```bash
# Watch mode (manual loop)
while true; do
  k6 run --summary-export=k6_summary.json test.js
  zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
  sleep 30
done
```

**Claude Code Example:**
```
"I'm working on optimizing the checkout flow.
After each change I make, automatically run k6 and show me if we're getting closer to our 500ms goal."
```

### 4. Pull Request / Code Review
Before requesting review or merging:

```bash
# In CI/CD
- name: Performance Gate
  run: |
    k6 run --summary-export=k6_summary.json tests/perf.js
    zamski-vibe-guard verify --goals .vibe-guard/goals.yml --metrics k6_summary.json
```

**Exit code 1 = blocks merge** if goals fail.

### 5. After Dependencies Update
When you update libraries or frameworks:

```bash
npm update
k6 run --summary-export=k6_summary.json test.js
zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
```

**Claude Code Example:**
```
"I just updated our dependencies.
Check if this affected our performance goals."
```

## Development Phases

### Phase 1: Initial Development (Baseline)
**When:** First time implementing a feature

```
"I just built the initial checkout endpoint.
Run k6 to establish a baseline and see where we stand against our 1000ms goal."
```

**Goal:** Establish baseline metrics

### Phase 2: Optimization (Iteration)
**When:** Actively working on performance improvements

```
"I added database connection pooling.
Re-run the test and compare to the previous run - did it help?"
```

**Goal:** Measure impact of each change

### Phase 3: Validation (Pre-Merge)
**When:** Feature complete, ready for review

```
"The feature is done.
Run a final performance check with 50 VUs for 60s to make sure it passes under load."
```

**Goal:** Final verification before merge

### Phase 4: Regression Prevention (Post-Merge)
**When:** After merge, in CI/CD

```yaml
# .github/workflows/perf-check.yml
on: [push, pull_request]
```

**Goal:** Catch performance regressions early

## Continuous Feedback Loops

### Tight Loop (Active Development)
**Every 1-5 minutes** while coding:
```
Claude: "I changed the query. Test it."
→ Shows: p95 went from 800ms → 450ms [PASS]

Claude: "I added a JOIN. Test it."
→ Shows: p95 went from 450ms → 900ms [FAIL]

Claude: "I'll optimize that JOIN. Test it."
→ Shows: p95 went from 900ms → 520ms [PASS]
```

### Medium Loop (Feature Development)
**Every 30-60 minutes** or after each milestone:
```
- Implemented endpoint → Test
- Added caching → Test
- Optimized queries → Test
- Feature complete → Final test
```

### Long Loop (CI/CD)
**Every commit/PR** automatically:
```
git push → CI runs → Vibe Guard verifies → Blocks if fails
```

## Claude Code Integration Patterns

### Pattern 1: After Each Code Change
```
User: "Add caching to this function"
Claude: [writes code]
Claude: [automatically runs] "k6 test + vibe guard verify"
Claude: "p95 latency improved from 850ms to 320ms. Goal met!"
```

### Pattern 2: Iterative Optimization
```
User: "Optimize this endpoint until it meets our 500ms goal"
Claude: [tries optimization 1] → Tests → 750ms [FAIL]
Claude: [tries optimization 2] → Tests → 620ms [FAIL]
Claude: [tries optimization 3] → Tests → 480ms [PASS]
Claude: "Goal achieved with async queue pattern!"
```

### Pattern 3: Comparison Testing
```
User: "Compare performance of approach A vs approach B"
Claude: [implements A] → Tests → 850ms
Claude: [implements B] → Tests → 420ms
Claude: "Approach B is 2x faster. Recommend using B."
```

## Quick Reference

| Scenario | Frequency | Command |
|----------|-----------|---------|
| **Active coding** | Every code change | `verify --goals goals.yml --metrics k6.json` |
| **Before commit** | Every commit | `k6 run && verify` |
| **During PR** | Once per PR | CI/CD runs automatically |
| **Dependency update** | After updates | `k6 run && verify` |
| **Production release** | Before deploy | `k6 run --vus 100 --duration 5m && verify` |

## Pro Tips

### 1. Keep Tests Fast During Development
```javascript
// Quick feedback during dev
export const options = {
  vus: 5,
  duration: '5s',  // Fast iteration
};
```

### 2. More Thorough Before Commit
```javascript
// Confidence before commit
export const options = {
  vus: 20,
  duration: '30s',  // More realistic
};
```

### 3. Stress Test Before Release
```javascript
// Validate at scale
export const options = {
  vus: 100,
  duration: '5m',  // Production-like
};
```

## Automation Examples

### Git Pre-Commit Hook
```bash
#!/bin/bash
# .git/hooks/pre-commit

k6 run --summary-export=k6_summary.json tests/perf.js
if ! zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json; then
  echo "Performance goals not met. Commit blocked."
  exit 1
fi
```

### VS Code Task
```json
{
  "label": "Test Performance",
  "type": "shell",
  "command": "k6 run --summary-export=k6.json test.js && zamski-vibe-guard verify --goals goals.yml --metrics k6.json"
}
```

### Watch Script
```bash
#!/bin/bash
# watch-perf.sh

fswatch -o src/ | while read; do
  echo "File changed, running tests..."
  k6 run --summary-export=k6.json test.js
  zamski-vibe-guard verify --goals goals.yml --metrics k6.json
done
```

## The Golden Rule

**Run Vibe Guard as frequently as you run your unit tests.**

If you wouldn't commit code without running tests, don't commit without checking performance goals.

---

**Remember:** Vibe Guard is designed for **fast feedback loops**. The more often you run it, the faster you catch issues, the less time you waste optimizing the wrong things.
