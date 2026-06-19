#!/bin/bash
# Script to compare responses between Go service and n8n
# Usage: ./scripts/compare-with-n8n.sh [go_url] [n8n_url]

GO_URL="${1:-http://localhost:5678}"
N8N_URL="${2:-http://localhost:5678}"

PAYLOAD='{
  "input_data": {
    "login": {
      "title": "Iniciar sesión",
      "username": "Nombre de usuario",
      "password": "Contraseña"
    },
    "errors": {
      "invalid_credentials": "Credenciales inválidas"
    }
  },
  "input_language": "es",
  "target_languages": ["en"]
}'

echo "=== Go Service ($GO_URL) ==="
GO_RESPONSE=$(curl -s -X POST "$GO_URL/webhook/translate" \
  -H "Content-Type: application/json" -d "$PAYLOAD")
echo "$GO_RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$GO_RESPONSE"

echo ""
echo "=== n8n ($N8N_URL) ==="
N8N_RESPONSE=$(curl -s -X POST "$N8N_URL/webhook/translate" \
  -H "Content-Type: application/json" -d "$PAYLOAD")
echo "$N8N_RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$N8N_RESPONSE"

echo ""
echo "=== Structural Comparison ==="
echo "Go service keys:"
echo "$GO_RESPONSE" | python3 -c "
import sys, json
data = json.load(sys.stdin)
if data.get('data'):
    for item in data['data']:
        print(f\"  {item['language']}: {list(item['output_data'].keys())}\")
" 2>/dev/null || echo "  (could not parse)"

echo ""
echo "n8n keys:"
echo "$N8N_RESPONSE" | python3 -c "
import sys, json
data = json.load(sys.stdin)
if data.get('data'):
    for item in data['data']:
        print(f\"  {item['language']}: {list(item['output_data'].keys())}\")
" 2>/dev/null || echo "  (could not parse)"
