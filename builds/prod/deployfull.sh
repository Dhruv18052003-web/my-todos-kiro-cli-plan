#!/bin/bash
set -e

echo "=========================================="
echo "PRODUCTION - FULL DEPLOYMENT"
echo "=========================================="
echo "⚠️  WARNING: This will delete all data!"
echo "Note: Run this script from project root"
read -p "Are you sure? (yes/no): " confirm
if [ "$confirm" != "yes" ]; then
    echo "Deployment cancelled."
    exit 1
fi

pkill -f "builds/prod/todo-api" 2>/dev/null || true
sleep 2

echo "→ Cleaning storage..."
rm -rf storage/api-logs/*.log storage/uploads/*
touch storage/api-logs/.gitkeep storage/uploads/.gitkeep

echo "→ Rolling back migrations..."
make migrate-down || true

echo "→ Running migrations..."
make migrate-up

echo "→ Building optimized binary..."
make backend-build-prod

echo "→ Starting backend..."
./builds/prod/todo-api > /tmp/prod-backend.log 2>&1 &
sleep 3

echo "→ Health check..."
curl -s http://localhost:8000/api/health | jq . || echo "Health check failed"

echo "=========================================="
echo "✅ PRODUCTION - Full deployment complete!"
echo "=========================================="
