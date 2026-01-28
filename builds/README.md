# Builds Directory

This directory contains compiled backend binaries for different environments.

## Structure

```
builds/
├── dev/
│   ├── deployfull.sh   # Full deployment (clean + rebuild)
│   ├── hotfix.sh       # Hotfix deployment (migrations + rebuild)
│   └── todo-api        # Binary (gitignored)
├── sandbox/
│   ├── deployfull.sh
│   ├── hotfix.sh
│   └── todo-api
├── demo/
│   ├── deployfull.sh
│   ├── hotfix.sh
│   └── todo-api
└── prod/
    ├── deployfull.sh   # Full deployment (with confirmation)
    ├── hotfix.sh       # Hotfix deployment
    └── todo-api        # Optimized binary
```

## Deployment Scripts

### deployfull.sh - Full Deployment
Performs a complete clean deployment:
1. Stops existing backend
2. Cleans storage (logs, uploads)
3. Rolls back all migrations
4. Runs all migrations fresh
5. Builds fresh binary
6. Starts backend
7. Health check

**Use when:** Fresh start, major changes, testing from scratch

### hotfix.sh - Hotfix Deployment
Performs a quick update deployment:
1. Stops existing backend
2. Runs pending migrations only
3. Builds fresh binary
4. Starts backend
5. Health check

**Use when:** Bug fixes, minor updates, new features

## Usage

### Manual Build Commands

### Build for Development
```bash
cd backend
go build -o ../builds/dev/todo-api ./cmd/api
```

### Build for Sandbox
```bash
cd backend
go build -o ../builds/sandbox/todo-api ./cmd/api
```

### Build for Demo
```bash
cd backend
go build -o ../builds/demo/todo-api ./cmd/api
```

### Build for Production
```bash
cd backend
go build -ldflags="-s -w" -o ../builds/prod/todo-api ./cmd/api
```

### Deployment Scripts

### Development Environment
```bash
# Full deployment (clean slate)
./builds/dev/deployfull.sh

# Hotfix deployment (quick update)
./builds/dev/hotfix.sh
```

### Sandbox Environment
```bash
# Full deployment
./builds/sandbox/deployfull.sh

# Hotfix deployment
./builds/sandbox/hotfix.sh
```

### Demo Environment
```bash
# Full deployment
./builds/demo/deployfull.sh

# Hotfix deployment
./builds/demo/hotfix.sh
```

### Production Environment
```bash
# Full deployment (requires confirmation)
./builds/prod/deployfull.sh

# Hotfix deployment
./builds/prod/hotfix.sh
```

## Build Flags

- **Development:** Standard build with debug symbols
- **Production:** `-ldflags="-s -w"` removes debug info and symbol table (smaller binary)

## Environment-Specific Builds

Each environment should use its own `.env` file:
- `backend/.env.dev`
- `backend/.env.sandbox`
- `backend/.env.demo`
- `backend/.env.prod`

## Deployment

Copy the binary and environment file to the target server:
```bash
# Example for production
scp builds/prod/todo-api user@server:/opt/todo-app/
scp backend/.env.prod user@server:/opt/todo-app/.env
```

Or use the deployment scripts for local environments.

## Script Customization

For remote deployments, modify the scripts to:
- Use remote database connection strings
- Deploy to remote servers via SSH
- Use systemd for service management
- Add backup steps before deployment
- Send notifications on completion

## Notes

- Binaries are gitignored (not committed to repository)
- Build for target OS/architecture if deploying to different platform
- Use `GOOS` and `GOARCH` for cross-compilation
