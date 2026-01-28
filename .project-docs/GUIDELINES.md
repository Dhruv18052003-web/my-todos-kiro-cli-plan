# Implementation Guidelines & Rules

**Last Updated:** 2026-01-27 17:14 IST

---

## Core Principles

### 1. Minimal Code Philosophy
- Write ONLY the absolute minimal code needed
- Avoid verbose implementations
- No unnecessary abstractions
- No code that doesn't directly contribute to the solution
- Keep functions focused and concise

### 2. Hexagonal Architecture (Backend)
- **Domain Layer:** Pure business logic, no external dependencies
- **Ports:** Interface definitions (contracts)
- **Adapters:** External implementations (HTTP, DB, services)
- **Use Cases:** Application business logic
- Clear separation of concerns

### 3. Type Safety
- Use SQLc for type-safe database queries
- TypeScript for frontend (strict mode)
- Proper error handling everywhere
- No `any` types in TypeScript

---

## Backend Guidelines

### Project Structure
```
backend/
├── cmd/api/              # Entry point, dependency injection
├── internal/
│   ├── domain/           # Entities, validation, errors
│   ├── ports/            # Repository & service interfaces
│   ├── adapters/
│   │   ├── http/         # Handlers & middleware
│   │   ├── repositories/ # PostgreSQL implementations
│   │   └── services/     # JWT, password, storage
│   └── usecases/         # Business logic
├── db/
│   ├── migrations/       # SQL migrations
│   ├── queries/          # SQLc queries
│   └── sqlc/             # Generated code
└── ...

storage/
├── api-logs/             # Application logs
└── uploads/              # Local file storage
```

### Database Rules
1. **Always use SQLc** for database queries
2. **UUID for all IDs** (use `uuid.UUID` type)
3. **Proper NULL handling** with `sql.Null*` types
4. **Migrations:** Up and down files for every change
5. **Indexes:** Add for foreign keys and frequently queried columns
6. **Constraints:** Use database constraints (NOT NULL, UNIQUE, CHECK)

### SQLc Patterns
```sql
-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: ListTodosByUserID :many
SELECT * FROM todos WHERE user_id = $1 ORDER BY created_at DESC;

-- name: CreateTodo :one
INSERT INTO todos (...) VALUES (...) RETURNING *;
```

### Repository Pattern
- Always return domain entities, not SQLc models
- Convert UUIDs properly: `pgtype.UUID{Bytes: id, Valid: true}`
- Handle NULL values with proper conversions
- Return `domain.ErrNotFound` for missing records

### Use Case Pattern
- Accept context as first parameter
- Validate inputs using domain validation
- Check authorization (user owns resource)
- Return domain errors
- Keep logic focused and testable

### Handler Pattern
- Extract user from context: `middleware.GetUserID(c)`
- Parse and validate request body
- Call use case
- Return appropriate HTTP status codes
- Use `gin.H{}` for JSON responses

### Error Handling
- Use domain errors: `domain.ErrNotFound`, `domain.ErrUnauthorized`
- Wrap errors with context: `fmt.Errorf("failed to X: %w", err)`
- Check ALL error returns (lint requirement)
- Use `_ = func()` for intentionally ignored errors

### Middleware Stack
```go
r.Use(middleware.PanicRecovery())     // First: catch panics
r.Use(middleware.APILogger())          // Second: log requests
r.Use(cors.New(...))                   // Third: CORS
r.Use(middleware.RateLimitMiddleware()) // Fourth: rate limit
// Protected routes use middleware.AuthMiddleware(tokenService)
```

### Environment Variables
- Use `.env` for local development
- Use `.env.example` as template (no secrets)
- Load with `godotenv.Load()`
- Provide sensible defaults
- Document all variables in README

---

## Frontend Guidelines (For Future Implementation)

### Project Structure
```
frontend/
├── src/
│   ├── components/       # Reusable UI components
│   ├── features/         # Feature-based modules
│   │   ├── auth/         # Auth slice, components, hooks
│   │   ├── todos/        # Todo slice, components, hooks
│   │   ├── categories/   # Category slice, components, hooks
│   │   └── attachments/  # Attachment slice, components, hooks
│   ├── store/            # Redux store configuration
│   ├── api/              # RTK Query API definitions
│   ├── hooks/            # Custom React hooks
│   ├── utils/            # Utility functions
│   └── types/            # TypeScript type definitions
```

### Redux Toolkit + RTK Query
- Use RTK Query for all API calls
- Define API slices per feature
- Use `createApi` with `fetchBaseQuery`
- Implement optimistic updates for better UX
- Cache management with tags

### Component Guidelines
- Use Shadcn/ui components (consistent design)
- Functional components with hooks
- Props interface for every component
- Keep components small and focused
- Extract reusable logic to custom hooks

### State Management
- Server state: RTK Query (API data)
- Client state: Redux slices (UI state)
- Local state: useState (component-specific)
- Form state: React Hook Form (if needed)

### Authentication Flow
1. Login/Register → Get tokens
2. Store access token in memory (state)
3. Store refresh token in httpOnly cookie or localStorage
4. Axios interceptor for token refresh
5. Protected routes check auth state
6. Redirect to login if unauthorized

---

## Testing Strategy

### Backend Testing (Future)
- Unit tests for use cases
- Integration tests for repositories
- Handler tests with httptest
- Mock external dependencies
- Test authorization logic

### Frontend Testing (Future)
- Component tests with React Testing Library
- Integration tests for features
- E2E tests with Playwright/Cypress
- Mock API responses

---

## Code Quality Rules

### Linting
- Run `golangci-lint run` before commits
- Run `go vet ./...` to catch issues
- Run `go fmt ./...` to format code
- Fix ALL lint errors (zero tolerance)

### Error Checking
- Check ALL error returns
- Use `_ = func()` for intentionally ignored errors
- Never silently ignore errors
- Log errors appropriately

### Naming Conventions
- **Go:** PascalCase for exported, camelCase for unexported
- **TypeScript:** camelCase for variables/functions, PascalCase for types/components
- **Files:** snake_case for Go, kebab-case for TypeScript
- **Database:** snake_case for tables and columns

### Comments
- Document exported functions/types
- Explain WHY, not WHAT
- Keep comments concise
- Update comments when code changes

---

## Git Workflow

### Commit Messages
- Use conventional commits: `feat:`, `fix:`, `docs:`, `refactor:`
- Be descriptive but concise
- Reference task numbers when applicable

### Branch Strategy
- `main` - production-ready code
- Feature branches for new work
- Merge when task is complete and tested

---

## Security Best Practices

### Authentication
- Use bcrypt for password hashing (cost 10)
- JWT with short expiry (15m access, 7d refresh)
- Validate tokens on every protected request
- Implement logout (invalidate refresh tokens)

### Authorization
- Always check user owns resource
- Use middleware for route protection
- Validate user context in use cases
- Return 403 for unauthorized access

### Input Validation
- Validate all user inputs
- Use domain validation functions
- Sanitize file uploads
- Limit file sizes (10MB max)
- Check MIME types for uploads

### SQL Injection Prevention
- Use SQLc parameterized queries (automatic)
- Never concatenate SQL strings
- Validate UUIDs before queries

### CORS
- Whitelist specific origins (no `*` in production)
- Enable credentials for cookies
- Limit allowed methods and headers

### Rate Limiting
- Implement per-IP rate limiting
- Use token bucket algorithm
- Return 429 for exceeded limits
- Log rate limit violations

---

## Performance Optimization

### Database
- Use connection pooling (pgxpool)
- Add indexes for frequently queried columns
- Use LIMIT for large result sets
- Avoid N+1 queries

### API
- Implement pagination for lists
- Use filtering to reduce data transfer
- Compress responses (gzip)
- Cache static responses

### File Storage
- Stream large files (don't load in memory)
- Use presigned URLs for S3 (future)
- Implement file size limits
- Clean up orphaned files

---

## Logging Strategy

### API Logs
- Log all requests (method, path, status, latency, IP)
- Rotate daily or at 1000 lines
- Format: `[timestamp] method path status latency ip`

### Error Logs
- Log all panics with full stack traces
- Rotate daily or at 100 lines
- Include context (user, request, error)

### Log Levels (Future)
- DEBUG: Development only
- INFO: Normal operations
- WARN: Recoverable issues
- ERROR: Errors requiring attention

---

## Deployment Checklist

### Pre-Production
- [ ] All tests passing
- [ ] Lint checks clean
- [ ] Environment variables documented
- [ ] Database migrations tested
- [ ] Secrets rotated (JWT_SECRET)
- [ ] CORS origins updated
- [ ] Rate limits configured
- [ ] Logging configured

### Production
- [ ] Use PostgreSQL with backups
- [ ] Use S3 for file storage
- [ ] Enable HTTPS
- [ ] Set up reverse proxy (nginx/caddy)
- [ ] Configure log rotation
- [ ] Monitor error logs
- [ ] Set up health checks
- [ ] Configure auto-restart (systemd/docker)

---

## Common Patterns

### UUID Conversion (Go)
```go
// String to pgtype.UUID
pgtype.UUID{Bytes: uuid.MustParse(str), Valid: true}

// pgtype.UUID to uuid.UUID
uuid.UUID(pgUUID.Bytes)
```

### NULL Handling (Go)
```go
// sql.NullString to *string
var result *string
if nullStr.Valid {
    result = &nullStr.String
}

// *string to sql.NullString
sql.NullString{String: *str, Valid: str != nil}
```

### Error Response (Gin)
```go
c.JSON(http.StatusBadRequest, gin.H{"error": "message"})
```

### Protected Route (Gin)
```go
protected := r.Group("/api")
protected.Use(middleware.AuthMiddleware(tokenService))
protected.POST("/todos", handler.Create)
```

---

## Troubleshooting

### Common Issues

**Port already in use:**
```bash
lsof -ti:8000 | xargs kill -9
```

**Database connection failed:**
- Check PostgreSQL is running
- Verify port, password, database name
- Check .env file

**SQLc generation failed:**
- Verify SQL syntax
- Check sqlc.yaml configuration
- Ensure queries have proper annotations

**JWT validation failed:**
- Check JWT_SECRET matches
- Verify token expiry
- Check Authorization header format

---

## Resources

### Documentation
- Go: https://go.dev/doc/
- Gin: https://gin-gonic.com/docs/
- SQLc: https://docs.sqlc.dev/
- pgx: https://pkg.go.dev/github.com/jackc/pgx/v5
- React: https://react.dev/
- Redux Toolkit: https://redux-toolkit.js.org/

### Tools
- golangci-lint: https://golangci-lint.run/
- migrate: https://github.com/golang-migrate/migrate
- Vite: https://vitejs.dev/
- Shadcn/ui: https://ui.shadcn.com/

---

## Notes for AI Assistant

### When Resuming Work
1. Read `.project-docs/STATUS.md` first
2. Check which tasks are completed
3. Identify next task to work on
4. Review relevant guidelines in this file
5. Follow minimal code philosophy

### When Implementing Features
1. Follow hexagonal architecture
2. Use existing patterns from completed tasks
3. Write minimal, focused code
4. Check errors properly
5. Test after implementation
6. Update STATUS.md when complete

### When Debugging
1. Check logs in `storage/api-logs/`
2. Verify environment variables
3. Check database connection
4. Review error messages carefully
5. Use minimal fixes

### Code Style
- Prefer simplicity over cleverness
- Write self-documenting code
- Keep functions small
- Avoid premature optimization
- Follow Go/TypeScript idioms
