# Dev Environment

Dedicated development environment with isolated database.

## Configuration

- **Container Name:** todo-dev
- **Database Name:** todo_dev
- **Database Port:** 5435
- **Backend Port:** 8001
- **Image:** postgres:18

## Quick Start

### First Time Deployment
```bash
./builds/dev/deployfull.sh
```

This will:
1. Start PostgreSQL container (todo-dev)
2. Clean storage
3. Run all migrations on todo_dev database
4. Build backend binary
5. Start backend on port 8001

### Subsequent Deployments (Hotfix)
```bash
./builds/dev/hotfix.sh
```

This will:
1. Ensure container is running
2. Run pending migrations only
3. Rebuild and restart backend

## Manual Commands

### Start Container
```bash
cd builds/dev
docker-compose up -d
```

### Stop Container
```bash
cd builds/dev
docker-compose down
```

### View Logs
```bash
docker logs todo-dev
docker logs -f todo-dev  # Follow logs
```

### Run Migrations
```bash
cd backend
migrate -path db/migrations \
  -database "postgresql://postgres:1234@localhost:5435/todo_dev?sslmode=disable" up
```

### Build Backend
```bash
make backend-build-dev
```

### Start Backend
```bash
cd builds/dev
./todo-api
```

## Environment Variables

See `.env` file in this directory for configuration.

## Troubleshooting

**Container won't start:**
```bash
docker logs todo-dev
docker-compose down -v  # Remove volumes
docker-compose up -d
```

**Connection refused:**
- Wait 10-15 seconds after starting container
- Check container status: `docker ps | grep todo-dev`
- Check logs: `docker logs todo-dev`

**Port conflict:**
- Dev uses port 5435 (not 5434)
- Backend uses port 8001 (not 8000)

## Notes

- Container data persists in Docker volume `dev_postgres_dev_data`
- Use `deployfull.sh` only for fresh start
- Use `hotfix.sh` for regular updates
- Backend logs: `/tmp/dev-backend.log`
