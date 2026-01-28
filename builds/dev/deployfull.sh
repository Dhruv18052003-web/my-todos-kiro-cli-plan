#!/bin/bash
set -e

echo "=========================================="
echo "DEV - FULL DEPLOYMENT (First Time)"
echo "=========================================="
echo "Note: Run this script from project root"
echo ""

# Stop existing backend
echo "→ Stopping existing backend..."
pkill -f "builds/dev/todo-api" 2>/dev/null || true
sleep 2

# Start Docker container
echo "→ Starting PostgreSQL container (todo-dev)..."
cd builds/dev
docker-compose down 2>/dev/null || true
docker-compose up -d
echo "   Waiting for PostgreSQL to be ready (15s)..."
sleep 15
cd ../..

# Clean storage
echo "→ Cleaning storage..."
rm -rf storage/api-logs/*.log storage/uploads/*
touch storage/api-logs/.gitkeep storage/uploads/.gitkeep

# Run all migrations
echo "→ Running migrations on todo_dev database..."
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
echo "✅ DEV - Full deployment complete!"
echo "   Database: todo_dev (port 5435)"
echo "   Backend: http://localhost:8001"
echo "   Container: todo-dev"
echo "=========================================="
