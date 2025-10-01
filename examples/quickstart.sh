#!/bin/bash
# Quickstart script for Zamski Vibe Guard
# Shows complete workflow: goals → test → evaluate

set -e

echo "========================================"
echo "Zamski Vibe Guard - Quickstart Demo"
echo "========================================"
echo ""
echo "This will demonstrate:"
echo "  1. Defining performance goals"
echo "  2. Running k6 load test"
echo "  3. Evaluating metrics against goals"
echo ""

# Step 1: Show goals
echo "Step 1: Performance Goals"
echo "-----------------------------"
echo ""
cat goals.yml
echo ""
read -p "Press Enter to continue..."
echo ""

# Step 2: Run k6 performance test
echo "Step 2: Running k6 Performance Test"
echo "---------------------------------------"
echo ""

if command -v k6 &> /dev/null; then
    echo "Using local k6..."
    k6 run --summary-export=k6_summary.json test.js
elif command -v docker &> /dev/null; then
    echo "Using Docker k6..."
    docker run --rm -v $(pwd):/app -w /app grafana/k6 run --summary-export=k6_summary.json test.js
else
    echo "Warning: k6 not found. Using pre-generated metrics..."
    echo ""
fi

echo ""
read -p "Press Enter to continue..."
echo ""

# Step 3: Verify against goals
echo "Step 3: Verifying Against Goals"
echo "----------------------------------"
echo ""

if command -v zamski-vibe-guard &> /dev/null; then
    zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json
else
    echo "ERROR: zamski-vibe-guard not found. Please run: go build -o zamski-vibe-guard"
    exit 1
fi

echo ""
echo "========================================"
echo "Quickstart Complete!"
echo "========================================"
echo ""
echo "Next steps:"
echo "  - Modify goals.yml to change targets"
echo "  - Edit test.js to test your own API"
echo "  - Run: zamski-vibe-guard verify --goals goals.yml --metrics k6_summary.json --format json"
echo ""
