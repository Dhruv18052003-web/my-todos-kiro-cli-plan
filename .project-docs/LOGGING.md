# Logging System Documentation

## Overview
The application implements a comprehensive logging system with rotating log files and custom panic handling.

## Features

### 1. API Logging
- **Location**: `storage/api-logs/api_YYYY-MM-DD_NNN.log`
- **Max Lines**: 1000 lines per file
- **Rotation**: Daily basis, creates new file when limit reached
- **Content**: All API requests with:
  - HTTP method and path
  - Query parameters
  - Status code
  - Response latency
  - Client IP address
  - Timestamp

**Example Log Entry:**
```
[2026-01-27 16:48:22] POST /api/auth/login /api/auth/login? - Status: 200 - Latency: 116.129625ms - IP: ::1
```

### 2. Error Logging
- **Location**: `storage/api-logs/error_YYYY-MM-DD_NNN.log`
- **Max Lines**: 100 lines per file
- **Rotation**: Daily basis, creates new file when limit reached
- **Content**: Panic errors with:
  - Error message
  - Complete stack trace
  - Timestamp

**Example Log Entry:**
```
[2026-01-27 16:49:03] PANIC: This is a test panic!
Stack Trace:
goroutine 4 [running]:
runtime/debug.Stack()
...
```

### 3. Custom Panic Handler
- **Behavior**: Catches all panics in HTTP handlers
- **Logging**: Writes full stack trace to error log
- **Response**: Returns JSON with:
  - Error message
  - Panic details
  - Complete stack trace
  - HTTP 500 status code

**Example Response:**
```json
{
  "error": "Internal server error",
  "message": "This is a test panic!",
  "stack_trace": "goroutine 4 [running]:\n..."
}
```

## File Naming Convention
- API logs: `api_YYYY-MM-DD_NNN.log` (e.g., `api_2026-01-27_001.log`)
- Error logs: `error_YYYY-MM-DD_NNN.log` (e.g., `error_2026-01-27_001.log`)
- NNN is a 3-digit sequential number (001, 002, 003, etc.)

## Rotation Logic
1. Logs are rotated daily (new date = new file)
2. When a file reaches max lines, a new file is created with incremented number
3. Old files are preserved for historical reference
4. Files are created in `storage/api-logs/` directory

## Implementation Details

### Middleware Stack
```go
r := gin.New()
r.Use(middleware.PanicRecovery())  // Must be first
r.Use(middleware.APILogger())       // Logs all requests
```

### Initialization
```go
// In main.go
if err := middleware.InitLoggers("./storage/api-logs"); err != nil {
    log.Fatal("Failed to initialize loggers:", err)
}
defer middleware.CloseLoggers()
```

## Production Considerations
1. **Log Retention**: Implement log rotation/cleanup policy
2. **Monitoring**: Set up alerts for error log entries
3. **Performance**: Logging is asynchronous and non-blocking
4. **Security**: Stack traces in responses can be disabled for production
5. **Storage**: Monitor disk space for log files

## Configuration
All logging is configured in:
- `backend/internal/adapters/http/middleware/logger.go` - Rotating logger
- `backend/internal/adapters/http/middleware/logging.go` - Middleware
- `backend/cmd/api/main.go` - Initialization

## Testing
To test the logging system:
1. Make API requests to see API logs
2. Trigger a panic to see error logs and panic handler response
3. Check log files in `storage/api-logs/` directory
