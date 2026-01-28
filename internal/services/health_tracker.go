package services

import (
	"context"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// TransactionEvent represents a transaction event for health tracking.
type TransactionEvent struct {
	Gateway   domain.GatewayName
	Success   bool
	Timestamp time.Time
}

// HealthQuery represents a query for gateway health status.
type HealthQuery struct {
	Gateway  domain.GatewayName
	Response chan *domain.GatewayHealth
}

// AllHealthQuery represents a query for all gateway health statuses.
type AllHealthQuery struct {
	Response chan map[domain.GatewayName]*domain.GatewayHealth
}

// windowEntry represents a single entry in the sliding window.
type windowEntry struct {
	Success   bool
	Timestamp time.Time
}

// gatewayMetrics holds metrics for a single gateway.
type gatewayMetrics struct {
	Name            domain.GatewayName
	Window          []windowEntry
	CooldownUntil   time.Time
	UnhealthySince  time.Time
	WindowDuration  time.Duration
	CooldownDuration time.Duration
	SuccessThreshold float64
}

// HealthTracker tracks gateway health using channel-based actor pattern.
// All state is owned by a single goroutine, ensuring thread-safety without locks.
type HealthTracker struct {
	eventCh      chan TransactionEvent
	healthQuery  chan HealthQuery
	allHealthQuery chan AllHealthQuery
	shutdownCh   chan struct{}
	doneCh       chan struct{}
	log          *logger.Logger
	gateways     map[domain.GatewayName]*domain.Gateway
}

// NewHealthTracker creates a new channel-based health tracker.
func NewHealthTracker(gateways []*domain.Gateway, log *logger.Logger) *HealthTracker {
	gatewayMap := make(map[domain.GatewayName]*domain.Gateway)
	for _, gw := range gateways {
		gatewayMap[gw.Name] = gw
	}

	return &HealthTracker{
		eventCh:        make(chan TransactionEvent, 100), // Buffered for high throughput
		healthQuery:    make(chan HealthQuery),
		allHealthQuery: make(chan AllHealthQuery),
		shutdownCh:     make(chan struct{}),
		doneCh:         make(chan struct{}),
		log:            log,
		gateways:       gatewayMap,
	}
}

// Start starts the health tracker goroutine.
func (ht *HealthTracker) Start(ctx context.Context) {
	ht.log.Info(ctx, "starting health tracker")

	// Initialize metrics for each gateway
	metrics := make(map[domain.GatewayName]*gatewayMetrics)
	for _, gw := range ht.gateways {
		metrics[gw.Name] = &gatewayMetrics{
			Name:             gw.Name,
			Window:           make([]windowEntry, 0),
			WindowDuration:   gw.WindowDuration,
			CooldownDuration: gw.CooldownDuration,
			SuccessThreshold: gw.SuccessThreshold,
		}
	}

	// Start the actor goroutine
	go ht.run(ctx, metrics)
}

// run is the main actor loop that processes all events and queries.
func (ht *HealthTracker) run(ctx context.Context, metrics map[domain.GatewayName]*gatewayMetrics) {
	defer close(ht.doneCh)

	// Ticker for periodic cleanup of old entries
	cleanupTicker := time.NewTicker(30 * time.Second)
	defer cleanupTicker.Stop()

	for {
		select {
		case <-ht.shutdownCh:
			ht.log.Info(ctx, "health tracker shutting down")
			return

		case event := <-ht.eventCh:
			ht.handleTransactionEvent(ctx, metrics, event)

		case query := <-ht.healthQuery:
			query.Response <- ht.getGatewayHealth(ctx, metrics, query.Gateway)

		case query := <-ht.allHealthQuery:
			query.Response <- ht.getAllGatewayHealth(ctx, metrics)

		case <-cleanupTicker.C:
			ht.cleanupOldEntries(ctx, metrics)
		}
	}
}

// handleTransactionEvent processes a transaction event and updates metrics.
func (ht *HealthTracker) handleTransactionEvent(ctx context.Context, metrics map[domain.GatewayName]*gatewayMetrics, event TransactionEvent) {
	metric, exists := metrics[event.Gateway]
	if !exists {
		ht.log.Warn(ctx, "unknown gateway in transaction event", "gateway", event.Gateway)
		return
	}

	// Add entry to sliding window
	metric.Window = append(metric.Window, windowEntry{
		Success:   event.Success,
		Timestamp: event.Timestamp,
	})

	// Clean up old entries outside the window
	cutoff := time.Now().Add(-metric.WindowDuration)
	newWindow := make([]windowEntry, 0, len(metric.Window))
	for _, entry := range metric.Window {
		if entry.Timestamp.After(cutoff) {
			newWindow = append(newWindow, entry)
		}
	}
	metric.Window = newWindow

	// Calculate success rate and check if gateway should be marked unhealthy
	successRate := ht.calculateSuccessRate(metric)

	ht.log.Debug(ctx, "processed transaction event",
		"gateway", event.Gateway,
		"success", event.Success,
		"window_size", len(metric.Window),
		"success_rate", successRate,
	)

	// Check if we need to mark gateway as unhealthy
	now := time.Now()
	if successRate < metric.SuccessThreshold && len(metric.Window) >= 10 { // Minimum 10 samples
		if metric.UnhealthySince.IsZero() {
			metric.UnhealthySince = now
			metric.CooldownUntil = now.Add(metric.CooldownDuration)
			ht.log.Warn(ctx, "gateway marked unhealthy",
				"gateway", event.Gateway,
				"success_rate", successRate,
				"threshold", metric.SuccessThreshold,
				"cooldown_until", metric.CooldownUntil,
			)
		}
	} else if successRate >= metric.SuccessThreshold && now.After(metric.CooldownUntil) {
		// Gateway has recovered
		if !metric.UnhealthySince.IsZero() {
			ht.log.Info(ctx, "gateway recovered",
				"gateway", event.Gateway,
				"success_rate", successRate,
			)
			metric.UnhealthySince = time.Time{}
			metric.CooldownUntil = time.Time{}
		}
	}
}

// getGatewayHealth returns the health status of a specific gateway.
func (ht *HealthTracker) getGatewayHealth(ctx context.Context, metrics map[domain.GatewayName]*gatewayMetrics, gateway domain.GatewayName) *domain.GatewayHealth {
	metric, exists := metrics[gateway]
	if !exists {
		return nil
	}

	return ht.buildHealthStatus(metric)
}

// getAllGatewayHealth returns the health status of all gateways.
func (ht *HealthTracker) getAllGatewayHealth(ctx context.Context, metrics map[domain.GatewayName]*gatewayMetrics) map[domain.GatewayName]*domain.GatewayHealth {
	result := make(map[domain.GatewayName]*domain.GatewayHealth)
	for name, metric := range metrics {
		result[name] = ht.buildHealthStatus(metric)
	}
	return result
}

// buildHealthStatus constructs a GatewayHealth object from metrics.
func (ht *HealthTracker) buildHealthStatus(metric *gatewayMetrics) *domain.GatewayHealth {
	total := len(metric.Window)
	success := 0
	var lastFailure time.Time

	for _, entry := range metric.Window {
		if entry.Success {
			success++
		} else if entry.Timestamp.After(lastFailure) {
			lastFailure = entry.Timestamp
		}
	}

	failure := total - success
	successRate := ht.calculateSuccessRate(metric)

	// Gateway is healthy if:
	// 1. Not in cooldown period, AND
	// 2. Either has insufficient samples (< 10) to make a decision, OR success rate is above threshold
	notInCooldown := time.Now().After(metric.CooldownUntil)
	insufficientSamples := total < 10
	meetsThreshold := successRate >= metric.SuccessThreshold

	isHealthy := notInCooldown && (insufficientSamples || meetsThreshold)

	return &domain.GatewayHealth{
		Name:            metric.Name,
		IsHealthy:       isHealthy,
		SuccessRate:     successRate,
		TotalRequests:   total,
		SuccessRequests: success,
		FailureRequests: failure,
		LastFailureTime: lastFailure,
		UnhealthySince:  metric.UnhealthySince,
		CooldownUntil:   metric.CooldownUntil,
	}
}

// calculateSuccessRate calculates the success rate from the window.
func (ht *HealthTracker) calculateSuccessRate(metric *gatewayMetrics) float64 {
	if len(metric.Window) == 0 {
		return 1.0 // No data yet, assume healthy
	}

	success := 0
	for _, entry := range metric.Window {
		if entry.Success {
			success++
		}
	}

	return float64(success) / float64(len(metric.Window))
}

// cleanupOldEntries removes entries older than the window duration.
func (ht *HealthTracker) cleanupOldEntries(ctx context.Context, metrics map[domain.GatewayName]*gatewayMetrics) {
	for _, metric := range metrics {
		cutoff := time.Now().Add(-metric.WindowDuration)
		newWindow := make([]windowEntry, 0, len(metric.Window))
		for _, entry := range metric.Window {
			if entry.Timestamp.After(cutoff) {
				newWindow = append(newWindow, entry)
			}
		}
		metric.Window = newWindow
	}
}

// RecordTransaction records a transaction result for health tracking.
func (ht *HealthTracker) RecordTransaction(gateway domain.GatewayName, success bool) {
	event := TransactionEvent{
		Gateway:   gateway,
		Success:   success,
		Timestamp: time.Now(),
	}

	// Non-blocking send to avoid blocking callers
	select {
	case ht.eventCh <- event:
	default:
		// Channel full, log and drop event (or could block)
		// For production, might want to use a metric here
	}
}

// GetHealth returns the health status of a specific gateway.
// This is a blocking call that waits for the actor to respond.
func (ht *HealthTracker) GetHealth(gateway domain.GatewayName) *domain.GatewayHealth {
	query := HealthQuery{
		Gateway:  gateway,
		Response: make(chan *domain.GatewayHealth, 1),
	}

	ht.healthQuery <- query
	return <-query.Response
}

// GetAllHealth returns the health status of all gateways.
func (ht *HealthTracker) GetAllHealth() map[domain.GatewayName]*domain.GatewayHealth {
	query := AllHealthQuery{
		Response: make(chan map[domain.GatewayName]*domain.GatewayHealth, 1),
	}

	ht.allHealthQuery <- query
	return <-query.Response
}

// Shutdown gracefully shuts down the health tracker.
func (ht *HealthTracker) Shutdown(ctx context.Context) error {
	ht.log.Info(ctx, "shutting down health tracker")
	close(ht.shutdownCh)

	// Wait for the actor to finish or context to be done
	select {
	case <-ht.doneCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
