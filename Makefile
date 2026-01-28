.PHONY: help migrate-up migrate-down migrate-create sqlc-gen backend-run backend-build backend-build-dev backend-build-sandbox backend-build-demo backend-build-prod frontend-run dev

help:
	@echo "Available commands:"
	@echo "  make migrate-up          - Run database migrations"
	@echo "  make migrate-down        - Rollback database migrations"
	@echo "  make migrate-create      - Create new migration (name=migration_name)"
	@echo "  make sqlc-gen            - Generate SQLc code"
	@echo "  make backend-run         - Run backend server"
	@echo "  make backend-build-dev   - Build backend for development"
	@echo "  make backend-build-sandbox - Build backend for sandbox"
	@echo "  make backend-build-demo  - Build backend for demo"
	@echo "  make backend-build-prod  - Build backend for production"
	@echo "  make frontend-run        - Run frontend dev server"
	@echo "  make dev                 - Run both backend and frontend"

migrate-up:
	cd backend && migrate -path db/migrations -database "postgresql://postgres:1234@localhost:5434/todo_app?sslmode=disable" up

migrate-down:
	cd backend && migrate -path db/migrations -database "postgresql://postgres:1234@localhost:5434/todo_app?sslmode=disable" down

migrate-create:
	cd backend && migrate create -ext sql -dir db/migrations -seq $(name)

sqlc-gen:
	cd backend && sqlc generate

backend-run:
	cd backend && go run cmd/api/main.go

backend-build-dev:
	@echo "Building for development..."
	cd backend && go build -o ../builds/dev/todo-api ./cmd/api
	@echo "✅ Development build: builds/dev/todo-api"

backend-build-sandbox:
	@echo "Building for sandbox..."
	cd backend && go build -o ../builds/sandbox/todo-api ./cmd/api
	@echo "✅ Sandbox build: builds/sandbox/todo-api"

backend-build-demo:
	@echo "Building for demo..."
	cd backend && go build -o ../builds/demo/todo-api ./cmd/api
	@echo "✅ Demo build: builds/demo/todo-api"

backend-build-prod:
	@echo "Building for production..."
	cd backend && go build -ldflags="-s -w" -o ../builds/prod/todo-api ./cmd/api
	@echo "✅ Production build: builds/prod/todo-api"

frontend-run:
	cd frontend && npm run dev

dev:
	@echo "Starting backend and frontend..."
	@make backend-run & make frontend-run
