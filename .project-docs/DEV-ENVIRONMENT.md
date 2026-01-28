# Dev Environment Setup

## Overview

The dev environment uses a dedicated Docker container and database to isolate development work from other environments.

## Configuration

| Component | Value |
|-----------|-------|
| Container Name | todo-dev |
| Database Name | todo_dev |
| Database Port | 5435 |
| Backend Port | 8001 |
| PostgreSQL Version | 18 |

## Files

- `builds/dev/docker-compose.yml` - Container configuration
- `builds/dev/.env` - Environment variables
- `builds/dev/deployfull.sh` - First-time deployment script
- `builds/dev/hotfix.sh` - Update deployment script
- `builds/dev/README.md` - Detailed documentation

## Deployment Strategy

### First Time: deployfull.sh
Use this for initial setup or when you need a clean slate:
```bash
./builds/dev/deployfull.sh
```

**What it does:**
1. Stops existing backend
2. Starts/restarts PostgreSQL container
3. Cleans storage (logs, uploads)
4. Runs all migrations from scratch
5. Builds fresh binary
6. Starts backend
7. Health check

### Subsequent Updates: hotfix.sh
Use this for regular development updates:
```bash
./builds/dev/hotfix.sh
```

**What it does:**
1. Stops existing backend
2. Ensures container is running
3. Runs pending migrations only
4. Builds fresh binary
5. Starts backend
6. Health check

## Quick Commands

```bash
# Start container
cd builds/dev && docker-compose up -d

# Stop container
cd builds/dev && docker-compose down

# View logs
docker logs todo-dev

# Check container status
docker ps | grep todo-dev

# Connect to database
docker exec -it todo-dev psql -U postgres -d todo_dev

# Test backend
curl http://localhost:8001/api/health
```

## Port Mapping

- **5435** → PostgreSQL (avoids conflict with main DB on 5434)
- **8001** → Backend API (avoids conflict with main backend on 8000)

## Data Persistence

Data is stored in Docker volume `dev_postgres_dev_data`. To reset:
```bash
cd builds/dev
docker-compose down -v
docker-compose up -d
```

## Troubleshooting

### Container keeps restarting
```bash
docker logs todo-dev
# Check for errors, usually volume issues
docker-compose down -v
docker-compose up -d
```

### Connection refused
- Wait 10-15 seconds after starting container
- PostgreSQL needs time to initialize
- Check logs: `docker logs todo-dev`

### Migration errors
```bash
# Check current migration version
cd backend
migrate -path db/migrations \
  -database "postgresql://postgres:1234@localhost:5435/todo_dev?sslmode=disable" version

# Force to specific version
migrate -path db/migrations \
  -database "postgresql://postgres:1234@localhost:5435/todo_dev?sslmode=disable" force VERSION
```

### Backend won't start
```bash
# Check logs
tail -50 /tmp/dev-backend.log

# Check if .env exists
ls -la builds/dev/.env

# Check if port is available
lsof -ti:8001
```

## Best Practices

1. **Always use hotfix.sh** for regular updates
2. **Use deployfull.sh** only when needed (fresh start, major changes)
3. **Keep container running** during development
4. **Check logs** if something fails
5. **Don't modify .env** in builds/dev directly (copy from .env.example)

## Integration with Main Development

The dev environment is completely isolated:
- Different database (todo_dev vs todo_app)
- Different ports (5435/8001 vs 5434/8000)
- Separate Docker container
- Independent data

You can run both environments simultaneously for testing.
