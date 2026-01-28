#!/bin/bash
set -e

echo "=========================================="
echo "SANDBOX - HOTFIX DEPLOYMENT"
echo "=========================================="
echo "Note: Run this script from project root"
echo ""

pkill -f "builds/sandbox/todo-api" 2>/dev/null || true
sleep 2

echo "→ Running pending migrations..."
make migrate-up

echo "→ Building fresh binary..."
make backend-build-sandbox

echo "→ Starting backend..."
./builds/sandbox/todo-api > /tmp/sandbox-backend.log 2>&1 &
sleep 3

echo "→ Health check..."
curl -s http://localhost:8000/api/health | jq . || echo "Health check failed"

echo "=========================================="
echo "✅ SANDBOX - Hotfix deployment complete!"
echo "=========================================="
