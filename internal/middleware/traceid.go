package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

const (
	// TraceIDHeader is the HTTP header name for trace ID
	TraceIDHeader = "X-Trace-ID"
)

// TraceID is a middleware that extracts or generates a trace ID for each request
// and attaches it to the request context.
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to extract trace ID from header
		traceID := c.GetHeader(TraceIDHeader)

		// If not present, generate a new one
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// Attach trace ID to context
		ctx := logger.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)

		// Set trace ID in response header for client tracking
		c.Header(TraceIDHeader, traceID)

		c.Next()
	}
}
