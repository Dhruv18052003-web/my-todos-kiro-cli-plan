#!/bin/bash
set -e

echo "=========================================="
echo "SANDBOX - FULL DEPLOYMENT"
echo "=========================================="
echo "Note: Run this script from project root"
echo ""

pkill -f "builds/sandbox/todo-api" 2>/dev/null || true
sleep 2

echo "→ Cleaning storage..."
rm -rf storage/api-logs/*.log storage/uploads/*
touch storage/api-logs/.gitkeep storage/uploads/.gitkeep

echo "→ Rolling back migrations..."
make migrate-down || true

echo "→ Running migrations..."
make migrate-up

echo "→ Building fresh binary..."
make backend-build-sandbox

echo "→ Starting backend..."
./builds/sandbox/todo-api > /tmp/sandbox-backend.log 2>&1 &
sleep 3

echo "→ Health check..."
curl -s http://localhost:8000/api/health | jq . || echo "Health check failed"

echo "=========================================="
echo "✅ SANDBOX - Full deployment complete!"
echo "=========================================="
