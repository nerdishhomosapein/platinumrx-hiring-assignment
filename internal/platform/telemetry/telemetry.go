// Package telemetry provides hooks for observability (metrics, traces, etc.)
package telemetry

import (
	"context"
)

// Provider represents a telemetry provider interface.
// This can be implemented with OpenTelemetry, Prometheus, etc.
type Provider interface {
	// Shutdown gracefully shuts down the telemetry provider
	Shutdown(ctx context.Context) error
}

// NoOpProvider is a no-op implementation for when telemetry is disabled.
type NoOpProvider struct{}

// Shutdown does nothing for the no-op provider.
func (n *NoOpProvider) Shutdown(ctx context.Context) error {
	return nil
}

// NewNoOpProvider creates a new no-op telemetry provider.
func NewNoOpProvider() Provider {
	return &NoOpProvider{}
}

// TODO: Add OpenTelemetry implementation
// type OTelProvider struct {
//     tracerProvider *sdktrace.TracerProvider
//     meterProvider  *sdkmetric.MeterProvider
// }
