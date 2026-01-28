# Knowledge Base

**Last Updated:** 2026-01-28 14:03 IST

---

## CRITICAL PROJECT RULES

### PostgreSQL Database
- **ALWAYS use existing container:** `bfd6639eafe8` (short ID from bfd6639eafe88059f47afc3d66475ddbbec39ee9a0f29ff4fe7a47b5fece9e6c)
- **NEVER create new PostgreSQL containers**
- **Database:** todo_app
- **Port:** 5434
- **Start command:** `docker start bfd6639eafe8`

### Port Configuration
- **Backend:** Port **8080** (NOT 8000)
- **Frontend:** Port **5173**
- **Frontend API URL:** http://localhost:8080

### Environment Files
- `backend/.env`: SERVER_PORT=8080
- `frontend/.env`: VITE_API_URL=http://localhost:8080

### Storage Directories
**CRITICAL: Storage must be in project root, NOT in backend folder**

- **Logs:** `/storage/api-logs/` (NOT `backend/storage/api-logs/`)
- **Uploads:** `/storage/uploads/` (NOT `backend/storage/uploads/`)

**Backend Configuration:**
- `logsDir := "../storage/api-logs"` in `backend/cmd/api/main.go`
- `UPLOAD_DIR=../storage/uploads` in `backend/.env`

**Why:** Storage should be separate from source code for:
- Easy backup/restore
- Deployment flexibility
- Clean separation of concerns
- Avoid including in version control

### UI Component Standards

#### Dropdown (SelectContent) Theme
**ALWAYS use this theme for ALL dropdowns:**
```tsx
<SelectContent 
  position="popper" 
  className="bg-slate-900 border-white/20 text-white"
  style={{ zIndex: 9999 }} // Adjust z-index as needed
>
  <SelectItem value="...">...</SelectItem>
</SelectContent>
```

**Key Properties:**
- `position="popper"` - Renders outside dialog stacking context
- `bg-slate-900` - Solid dark background (matches glassmorphism theme)
- `border-white/20` - Subtle white border
- `text-white` - White text for visibility
- High z-index for proper layering

**Applied to:**
- Category dropdowns (create/edit forms)
- Status dropdowns (filters, edit form)
- Priority dropdowns (filters, create/edit forms)
- All future dropdowns

---

## Backend Completion Checklist

**Standard procedure for completing backend work:**

1. **Code Review**
   ```bash
   cd backend && go vet ./...
   ```
   - Must return no issues

2. **Lint Check**
   ```bash
   cd backend && golangci-lint run ./...
   ```
   - Must show "0 issues"

3. **Compilation Test**
   ```bash
   cd backend && go build -o /tmp/test-build ./cmd/api
   ```
   - Must compile successfully

4. **Prepare Build**
   ```bash
   cd backend && go build -o ../builds/dev/todo-api ./cmd/api
   ```
   - Creates production-ready binary

5. **Hotfix Deployment**
   ```bash
   bash builds/dev/hotfix.sh
   ```
   - Stops old backend
   - Runs migrations
   - Rebuilds binary
   - Starts new backend
   - Verifies health check

6. **Stop & Restart Backend on Port 8080**
   ```bash
   pkill -9 -f "go run.*main.go"
   cd backend && go run cmd/api/main.go > /tmp/backend.log 2>&1 &
   sleep 3
   curl -s http://localhost:8080/api/health
   ```
   - Confirms backend is running on port 8080

**Note:** Always follow this sequence before considering backend work complete.

---

## Frontend Completion Checklist

**Standard procedure for completing frontend work:**

1. **Code Review**
   ```bash
   cd frontend && npx tsc --noEmit
   ```
   - Must return no type errors

2. **Lint Check**
   ```bash
   cd frontend && npm run lint
   ```
   - Must show no errors

3. **Compile & Prepare Build**
   ```bash
   cd frontend && npm run build
   ```
   - Must compile successfully
   - Creates optimized bundle in `dist/`

4. **Stop & Restart Frontend on Port 5173**
   ```bash
   pkill -f "vite"
   cd frontend && npm run dev > /tmp/frontend.log 2>&1 &
   sleep 4
   curl -s http://localhost:5173 | head -5
   ```
   - Confirms frontend is serving on port 5173
   - Hot reload enabled

5. **Verification**
   ```bash
   tail -5 /tmp/frontend.log
   ```
   - Confirms Vite started successfully

**Note:** Always follow this sequence before considering frontend work complete.

---

## Project Context

### What We're Building
A production-ready full-stack todo application with:
- Modern React frontend with TypeScript
- Go backend with hexagonal architecture
- PostgreSQL database
- JWT authentication
- File attachments (local + S3)
- Categories and advanced filtering
- Comprehensive logging and monitoring

### Why This Architecture
- **Hexagonal Architecture:** Clean separation, testable, maintainable
- **SQLc:** Type-safe queries, no ORM overhead
- **JWT:** Stateless authentication, scalable
- **Redux Toolkit:** Predictable state management
- **Shadcn/ui:** Consistent, accessible components

---

## Key Decisions Made

### Backend Decisions

**1. Port 8000 Instead of 8080**
- Reason: Port 8080 conflicted with Docker
- Impact: Updated .env and documentation

**2. Existing PostgreSQL Container**
- Container ID: bfd6639eafe88059f47afc3d66475ddbbec39ee9a0f29ff4fe7a47b5fece9e6c
- Port: 5434 (not default 5432)
- Reason: User already had PostgreSQL running
- Impact: No docker-compose.yml needed

**3. Storage Directory Structure**
- Centralized storage directory outside source code
- `storage/api-logs/` for application logs
- `storage/uploads/` for file uploads
- Reason: Clean separation of code and runtime data
- Impact: Easier deployment, volume mounting, backups

**4. Storage Factory Pattern**
- Local storage for development
- S3 storage for production
- Switch via STORAGE_TYPE env var
- Reason: Easy development, production-ready

**5. Logging Strategy**
- API logs: 1000 lines per file
- Error logs: 100 lines per file
- Daily rotation with file numbering
- Stored in `storage/api-logs/`
- Reason: Manageable file sizes, easy debugging, separated from code

**6. Rate Limiting: 100 req/s per IP**
- Burst capacity: 200 requests
- Reason: Prevent abuse, allow legitimate bursts

**7. JWT Expiry**
- Access token: 15 minutes
- Refresh token: 7 days
- Reason: Security vs UX balance

**8. File Upload Limit: 10MB**
- Reason: Reasonable for documents/images, prevents abuse

**9. Builds Directory Structure**
- Separate directories for dev, sandbox, demo, prod builds
- Production builds use `-ldflags="-s -w"` (30MB vs 44MB)
- Reason: Environment-specific deployments, smaller production binaries

### Frontend Decisions (Planned)

**1. Redux Toolkit + RTK Query**
- Reason: Built-in caching, optimistic updates, less boilerplate

**2. Shadcn/ui Components**
- Reason: Accessible, customizable, modern design

**3. Token Storage**
- Access token: Memory (Redux state)
- Refresh token: localStorage or httpOnly cookie
- Reason: Security best practice

---

## Technical Patterns

### UUID Handling
```go
// Domain uses uuid.UUID
type User struct {
    ID uuid.UUID
}

// SQLc uses pgtype.UUID
type User struct {
    ID pgtype.UUID
}

// Conversion
pgUUID := pgtype.UUID{Bytes: domainUUID, Valid: true}
domainUUID := uuid.UUID(pgUUID.Bytes)
```

### NULL Handling
```go
// Database allows NULL
category_id UUID NULL

// SQLc generates
CategoryID pgtype.UUID

// Domain uses pointer
CategoryID *uuid.UUID

// Conversion
if sqlcModel.CategoryID.Valid {
    catID := uuid.UUID(sqlcModel.CategoryID.Bytes)
    domain.CategoryID = &catID
}
```

### Authorization Pattern
```go
// In use case
func (uc *GetTodoUseCase) Execute(ctx context.Context, userID, todoID uuid.UUID) (*domain.Todo, error) {
    todo, err := uc.todoRepo.GetByID(ctx, todoID)
    if err != nil {
        return nil, err
    }
    
    // Check ownership
    if todo.UserID != userID {
        return nil, domain.ErrUnauthorized
    }
    
    return todo, nil
}
```

### Error Handling Pattern
```go
// Domain errors
var (
    ErrNotFound = errors.New("resource not found")
    ErrUnauthorized = errors.New("unauthorized access")
)

// Repository
if err == pgx.ErrNoRows {
    return nil, domain.ErrNotFound
}

// Handler
if errors.Is(err, domain.ErrNotFound) {
    c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
    return
}
```

---

## Database Schema

### Users Table
```sql
id UUID PRIMARY KEY
email VARCHAR(255) UNIQUE NOT NULL
password_hash VARCHAR(255) NOT NULL
name VARCHAR(255) NOT NULL
created_at TIMESTAMP DEFAULT NOW()
updated_at TIMESTAMP DEFAULT NOW()
```

### Categories Table
```sql
id UUID PRIMARY KEY
user_id UUID NOT NULL REFERENCES users(id)
name VARCHAR(100) NOT NULL
color VARCHAR(7) NULL
created_at TIMESTAMP DEFAULT NOW()
updated_at TIMESTAMP DEFAULT NOW()
UNIQUE(user_id, name)
```

### Todos Table
```sql
id UUID PRIMARY KEY
user_id UUID NOT NULL REFERENCES users(id)
category_id UUID NULL REFERENCES categories(id)
title VARCHAR(255) NOT NULL
description TEXT NULL
status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'in_progress', 'completed'))
priority VARCHAR(20) NOT NULL CHECK (priority IN ('low', 'medium', 'high'))
due_date TIMESTAMP NULL
completed_at TIMESTAMP NULL
created_at TIMESTAMP DEFAULT NOW()
updated_at TIMESTAMP DEFAULT NOW()
```

### Attachments Table
```sql
id UUID PRIMARY KEY
todo_id UUID NOT NULL REFERENCES todos(id) ON DELETE CASCADE
filename VARCHAR(255) NOT NULL
original_filename VARCHAR(255) NOT NULL
file_size BIGINT NOT NULL
mime_type VARCHAR(100) NOT NULL
storage_path VARCHAR(500) NOT NULL
created_at TIMESTAMP DEFAULT NOW()
```

### Refresh Tokens Table
```sql
id UUID PRIMARY KEY
user_id UUID NOT NULL REFERENCES users(id)
token VARCHAR(500) NOT NULL UNIQUE
expires_at TIMESTAMP NOT NULL
created_at TIMESTAMP DEFAULT NOW()
```

---

## API Request/Response Examples

### Register
```bash
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}

Response 201:
{
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "name": "John Doe"
  }
}
```

### Login
```bash
POST /api/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}

Response 200:
{
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc..."
}
```

### Create Todo
```bash
POST /api/todos
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "priority": "high",
  "due_date": "2026-01-28T10:00:00Z",
  "category_id": "uuid"
}

Response 201:
{
  "id": "uuid",
  "user_id": "uuid",
  "category_id": "uuid",
  "title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "status": "pending",
  "priority": "high",
  "due_date": "2026-01-28T10:00:00Z",
  "completed_at": null,
  "created_at": "2026-01-27T17:00:00Z",
  "updated_at": "2026-01-27T17:00:00Z"
}
```

### List Todos with Filters
```bash
GET /api/todos?status=pending&priority=high&search=groceries
Authorization: Bearer <access_token>

Response 200:
[
  {
    "id": "uuid",
    "title": "Buy groceries",
    ...
  }
]
```

### Upload Attachment
```bash
POST /api/todos/:id/attachments
Authorization: Bearer <access_token>
Content-Type: multipart/form-data

file: <binary data>

Response 201:
{
  "id": "uuid",
  "todo_id": "uuid",
  "filename": "abc123.pdf",
  "original_filename": "document.pdf",
  "file_size": 1024000,
  "mime_type": "application/pdf",
  "storage_path": "uploads/2026/01/27/abc123.pdf",
  "created_at": "2026-01-27T17:00:00Z"
}
```

---

## Environment Variables Reference

### Backend (.env)
```bash
# Database Configuration
DB_HOST=localhost              # PostgreSQL host
DB_PORT=5434                   # PostgreSQL port (not default 5432)
DB_USER=postgres               # Database user
DB_PASSWORD=1234               # Database password
DB_NAME=todo_app               # Database name
DB_SSLMODE=disable             # SSL mode (disable for local)

# JWT Configuration
JWT_SECRET=your-secret-key-change-in-production  # MUST change in production
JWT_ACCESS_EXPIRY=15m          # Access token expiry (15 minutes)
JWT_REFRESH_EXPIRY=168h        # Refresh token expiry (7 days)

# Server Configuration
SERVER_PORT=8000               # Backend server port

# Storage Configuration
STORAGE_TYPE=local             # Storage type: 'local' or 's3'
UPLOAD_DIR=./storage/uploads   # Local storage directory
MAX_UPLOAD_SIZE=10485760       # Max file size in bytes (10MB)

# AWS S3 Configuration (for production)
AWS_REGION=us-east-1           # AWS region
AWS_BUCKET=todo-app-attachments # S3 bucket name
# AWS credentials via ~/.aws/credentials or IAM role
```

### Frontend (.env)
```bash
VITE_API_URL=http://localhost:8000  # Backend API URL
```

---

## Common Commands

### Backend
```bash
# Start backend
cd backend && go run cmd/api/main.go

# Build for development
make backend-build-dev

# Build for production
make backend-build-prod

# Run migrations
make migrate-up

# Rollback migrations
make migrate-down

# Generate SQLc code
make sqlc-gen

# Create new migration
make migrate-create name=add_something

# Run linter
cd backend && golangci-lint run

# Format code
cd backend && go fmt ./...

# Run tests (when implemented)
cd backend && go test ./...
```

### Frontend
```bash
# Start frontend dev server
cd frontend && npm run dev

# Build for production
cd frontend && npm run build

# Run linter
cd frontend && npm run lint

# Run tests (when implemented)
cd frontend && npm test
```

### Database
```bash
# Connect to PostgreSQL
docker exec -it bfd6639eafe8 psql -U postgres -d todo_app

# List tables
\dt

# Describe table
\d users

# Run query
SELECT * FROM users;
```

---

## Troubleshooting Guide

### Backend Won't Start

**Error: Port already in use**
```bash
lsof -ti:8000 | xargs kill -9
```

**Error: Database connection failed**
- Check PostgreSQL is running: `docker ps`
- Verify credentials in .env
- Check port (5434, not 5432)
- Test connection: `psql -h localhost -p 5434 -U postgres -d todo_app`

**Error: SQLc generation failed**
- Check SQL syntax in queries/*.sql
- Verify sqlc.yaml configuration
- Ensure proper query annotations (-- name: QueryName :one/:many/:exec)

### Authentication Issues

**Error: Invalid token**
- Check JWT_SECRET matches between requests
- Verify token hasn't expired (15m for access)
- Check Authorization header format: `Bearer <token>`

**Error: Unauthorized**
- Verify user owns the resource
- Check user_id in token matches resource owner
- Ensure middleware is applied to route

### File Upload Issues

**Error: File too large**
- Check MAX_UPLOAD_SIZE in .env (default 10MB)
- Verify file size before upload

**Error: Failed to save file**
- Check UPLOAD_DIR exists and is writable
- Verify disk space
- For S3: Check AWS credentials and bucket permissions

### Database Issues

**Error: Migration failed**
- Check SQL syntax
- Verify migration order (sequential numbers)
- Check for conflicting migrations
- Rollback and retry: `make migrate-down && make migrate-up`

**Error: Duplicate key**
- Check UNIQUE constraints
- Verify data doesn't already exist
- Check for race conditions

---

## Performance Considerations

### Database
- Connection pooling configured (pgxpool)
- Indexes on foreign keys and frequently queried columns
- Use LIMIT for large result sets
- Pagination for list endpoints (future enhancement)

### API
- Rate limiting prevents abuse
- CORS configured for specific origins
- Graceful shutdown prevents data loss
- Logging doesn't block requests (async writes)

### File Storage
- Files streamed, not loaded in memory
- 10MB limit prevents resource exhaustion
- S3 for production scalability
- Cleanup on deletion prevents orphaned files

---

## Security Considerations

### Authentication
- Passwords hashed with bcrypt (cost 10)
- JWT tokens with short expiry
- Refresh tokens stored in database
- Logout invalidates refresh tokens

### Authorization
- Every protected endpoint checks ownership
- User context extracted from JWT
- Authorization in use cases, not just handlers
- 403 for unauthorized, 404 for not found (security through obscurity)

### Input Validation
- Email format validation
- Password minimum length (8 characters)
- File size limits
- MIME type checking (future enhancement)
- SQL injection prevented by SQLc parameterized queries

### CORS
- Specific origins whitelisted (no *)
- Credentials enabled for cookies
- Limited methods and headers

### Rate Limiting
- Per-IP rate limiting
- Token bucket algorithm
- 429 response for exceeded limits

---

## Testing Strategy (Future)

### Backend Tests
- Unit tests for use cases (business logic)
- Integration tests for repositories (database)
- Handler tests with httptest (HTTP layer)
- Mock external dependencies (storage, JWT)
- Test authorization logic thoroughly

### Frontend Tests
- Component tests (React Testing Library)
- Integration tests (feature flows)
- E2E tests (Playwright/Cypress)
- Mock API responses (MSW)

### Test Coverage Goals
- Use cases: 80%+
- Repositories: 70%+
- Handlers: 60%+
- Overall: 70%+

---

## Deployment Notes

### Development
- Local PostgreSQL container
- Local file storage
- Debug logging enabled
- CORS allows localhost origins

### Production
- Managed PostgreSQL (RDS, Cloud SQL, etc.)
- S3 for file storage
- Production logging (structured, centralized)
- CORS allows production domain only
- HTTPS required
- Environment variables from secrets manager
- Health checks configured
- Auto-restart on failure
- Log rotation and monitoring

---

## Future Enhancements

### Backend
- [ ] Pagination for list endpoints
- [ ] Sorting options
- [ ] Bulk operations
- [ ] Email notifications
- [ ] Webhook support
- [ ] API versioning
- [ ] GraphQL endpoint (optional)
- [ ] Metrics and monitoring (Prometheus)

### Frontend
- [ ] Dark mode
- [ ] Keyboard shortcuts
- [ ] Drag and drop for todos
- [ ] Calendar view
- [ ] Kanban board view
- [ ] Export to CSV/PDF
- [ ] Offline support (PWA)
- [ ] Real-time updates (WebSocket)

### DevOps
- [ ] Docker containerization
- [ ] CI/CD pipeline
- [ ] Automated testing
- [ ] Infrastructure as Code (Terraform)
- [ ] Monitoring and alerting
- [ ] Backup automation
- [ ] Load balancing
- [ ] CDN for static assets

---

## Lessons Learned

### What Worked Well
1. **Hexagonal architecture** - Clean separation made development easier
2. **SQLc** - Type safety caught many bugs early
3. **Minimal code approach** - Faster development, easier maintenance
4. **Comprehensive logging** - Debugging was straightforward
5. **Storage factory pattern** - Easy to switch between local and S3

### What Could Be Improved
1. **Testing** - Should have written tests alongside code
2. **Documentation** - Could have documented as we built
3. **Error messages** - Could be more user-friendly
4. **Validation** - Could be more comprehensive (MIME types, etc.)

### Key Takeaways
- Start with clear architecture
- Use type-safe tools (SQLc, TypeScript)
- Write minimal, focused code
- Test early and often
- Document decisions and patterns
- Security from the start, not as afterthought

---

## Contact & Resources

### Project Repository
- Location: `/Users/admin/Documents/Projects/go-lang/gin_hexa/sample_one`
- Documentation: `.project-docs/`

### External Resources
- Go Documentation: https://go.dev/doc/
- Gin Framework: https://gin-gonic.com/
- SQLc: https://docs.sqlc.dev/
- React: https://react.dev/
- Redux Toolkit: https://redux-toolkit.js.org/
- Shadcn/ui: https://ui.shadcn.com/

---

## Notes

This knowledge base should be updated as the project evolves. When implementing new features or making architectural decisions, document them here for future reference.
