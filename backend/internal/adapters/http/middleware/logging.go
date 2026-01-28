package middleware

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	apiLogger   *RotatingLogger
	errorLogger *RotatingLogger
)

func InitLoggers(logsDir string) error {
	var err error

	apiLogger, err = NewRotatingLogger(logsDir, "api", 1000)
	if err != nil {
		return fmt.Errorf("failed to create API logger: %w", err)
	}

	errorLogger, err = NewRotatingLogger(logsDir, "error", 100)
	if err != nil {
		return fmt.Errorf("failed to create error logger: %w", err)
	}

	return nil
}

func LogError(message string) {
	if errorLogger != nil {
		_ = errorLogger.Log(message)
	}
}

func CloseLoggers() {
	if apiLogger != nil {
		_ = apiLogger.Close()
	}
	if errorLogger != nil {
		_ = errorLogger.Close()
	}
}

func APILogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()

		logMsg := fmt.Sprintf("%s %s %s?%s - Status: %d - Latency: %v - IP: %s",
			method, path, path, query, statusCode, latency, clientIP)

		if apiLogger != nil {
			_ = apiLogger.Log(logMsg)
		}
	}
}

func PanicRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stackTrace := string(debug.Stack())

				errorMsg := fmt.Sprintf("PANIC: %v\nStack Trace:\n%s", err, stackTrace)

				if errorLogger != nil {
					_ = errorLogger.Log(errorMsg)
				}

				c.JSON(500, gin.H{
					"error":       "Internal server error",
					"message":     fmt.Sprintf("%v", err),
					"stack_trace": stackTrace,
				})

				c.Abort()
			}
		}()

		c.Next()
	}
}
