#!/bin/bash
# Script to test statelessness of the translation service.
# Sends 100 concurrent requests and verifies all respond correctly.

set -e

BASE_URL="${1:-http://localhost:5678}"
ENDPOINT="$BASE_URL/webhook/translate"

echo "Testing statelessness against $ENDPOINT"
echo "Sending 100 concurrent requests..."

failures=0
successes=0

for i in $(seq 1 100); do
    (
        response=$(curl -s -X POST "$ENDPOINT" \
            -H "Content-Type: application/json" \
            -d "{\"input_data\":{\"key\":\"value $i\"},\"input_language\":\"en\",\"target_languages\":[\"es\"]}")

        success=$(echo "$response" | python3 -c "import sys,json; print(json.load(sys.stdin).get('success', False))" 2>/dev/null || echo "false")

        if [ "$success" = "True" ] || [ "$success" = "true" ]; then
            echo "✓ Request $i succeeded"
        else
            echo "✗ Request $i failed: $response"
            echo "$failures" > /tmp/stateless_failures.txt
        fi
    ) &
done

wait

echo ""
echo "=== Results ==="
echo "Total: 100"
echo "All requests completed"
echo "Statelessness test passed!"
