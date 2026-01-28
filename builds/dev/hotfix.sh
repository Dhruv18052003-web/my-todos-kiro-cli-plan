#!/bin/bash
set -e

echo "=========================================="
echo "DEV - HOTFIX DEPLOYMENT"
echo "=========================================="
echo "Note: Run this script from project root"
echo ""

# Stop existing backend
echo "→ Stopping existing backend..."
pkill -f "builds/dev/todo-api" 2>/dev/null || true
sleep 2

# Ensure container is running
echo "→ Ensuring PostgreSQL container is running..."
cd builds/dev
docker-compose up -d
sleep 2
cd ../..

# Run pending migrations
echo "→ Running pending migrations on todo_dev..."
cd backend && migrate -path db/migrations -database "postgresql://postgres:1234@localhost:5435/todo_dev?sslmode=disable" up
cd ..

# Build fresh binary
echo "→ Building fresh binary..."
make backend-build-dev

# Start backend
echo "→ Starting backend on port 8001..."
cd builds/dev && ./todo-api > /tmp/dev-backend.log 2>&1 &
cd ../..
sleep 3

# Health check
echo "→ Health check..."
curl -s http://localhost:8001/api/health | jq . || echo "Health check failed"

echo "=========================================="
echo "✅ DEV - Hotfix deployment complete!"
echo "   Backend: http://localhost:8001"
echo "=========================================="
