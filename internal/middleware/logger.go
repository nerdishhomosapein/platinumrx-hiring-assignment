package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// Logger returns a middleware that logs HTTP requests and responses.
func Logger(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get context for logging with trace ID
		ctx := c.Request.Context()

		// Log request details
		log.Info(ctx, "http request",
			"method", c.Request.Method,
			"path", path,
			"query", query,
			"status", c.Writer.Status(),
			"latency_ms", latency.Milliseconds(),
			"client_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
			"error", c.Errors.ByType(gin.ErrorTypePrivate).String(),
		)
	}
}
