package logger

import "context"

// traceIDKey is the key used to store the trace ID in the context.
type traceIDKey struct{}

// WithTraceID returns a new context with the trace ID attached.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

// GetTraceID extracts the trace ID from the context.
// Returns empty string if not found.
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDKey{}).(string); ok {
		return traceID
	}
	return ""
}
