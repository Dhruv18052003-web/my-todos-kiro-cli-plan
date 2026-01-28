#!/bin/bash
set -e

echo "=========================================="
echo "PRODUCTION - HOTFIX DEPLOYMENT"
echo "=========================================="
echo "Note: Run this script from project root"
echo ""

pkill -f "builds/prod/todo-api" 2>/dev/null || true
sleep 2

echo "→ Running pending migrations..."
make migrate-up

echo "→ Building optimized binary..."
make backend-build-prod

echo "→ Starting backend..."
./builds/prod/todo-api > /tmp/prod-backend.log 2>&1 &
sleep 3

echo "→ Health check..."
curl -s http://localhost:8000/api/health | jq . || echo "Health check failed"

echo "=========================================="
echo "✅ PRODUCTION - Hotfix deployment complete!"
echo "=========================================="
