#!/bin/bash
# Demo script for Zamski Vibe Guard
# This demonstrates a full workflow: goals → metrics → evaluation

set -e

echo "Zamski Vibe Guard Demo"
echo "======================"
echo ""

# Check if zamski-vibe-guard is in PATH or current directory
if command -v zamski-vibe-guard &> /dev/null; then
    BINARY="zamski-vibe-guard"
elif [ -f "./zamski-vibe-guard" ]; then
    BINARY="./zamski-vibe-guard"
else
    echo "[ERROR] zamski-vibe-guard not found. Please build it first:"
    echo "        go build -o zamski-vibe-guard"
    exit 1
fi

echo "Step 1: Showing goals.yml"
echo "-------------------------"
cat examples/goals.yml
echo ""

echo "Step 2: Sample k6 metrics"
echo "-------------------------"
echo "http_req_duration p95: 850.7ms"
echo ""

echo "Step 3: Evaluating metrics against goals"
echo "-----------------------------------------"
$BINARY verify --goals examples/goals.yml --metrics examples/k6_summary.json

echo ""
echo "Demo complete!"
echo ""
echo "Try it yourself:"
echo "  1. Create your goals.yml"
echo "  2. Run your tests (k6, etc.)"
echo "  3. zamski-vibe-guard verify --goals goals.yml --metrics metrics.json"
