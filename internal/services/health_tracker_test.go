package services

import (
	"context"
	"testing"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

func TestHealthTracker_RecordTransaction(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())
	defer tracker.Shutdown(context.Background())

	// Record some successful transactions
	for i := 0; i < 10; i++ {
		tracker.RecordTransaction(domain.GatewayRazorpay, true)
	}

	// Allow time for processing
	time.Sleep(50 * time.Millisecond)

	health := tracker.GetHealth(domain.GatewayRazorpay)
	if health == nil {
		t.Fatal("expected health status, got nil")
	}

	if !health.IsHealthy {
		t.Errorf("expected gateway to be healthy, got unhealthy")
	}

	if health.SuccessRate != 1.0 {
		t.Errorf("expected 100%% success rate, got %.2f%%", health.SuccessRate*100)
	}

	if health.TotalRequests != 10 {
		t.Errorf("expected 10 total requests, got %d", health.TotalRequests)
	}
}

func TestHealthTracker_MarkUnhealthy(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90, // 90% threshold
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())
	defer tracker.Shutdown(context.Background())

	// Record 8 successes and 2 failures = 80% success rate (below 90%)
	for i := 0; i < 8; i++ {
		tracker.RecordTransaction(domain.GatewayRazorpay, true)
	}
	for i := 0; i < 2; i++ {
		tracker.RecordTransaction(domain.GatewayRazorpay, false)
	}

	// Allow time for processing
	time.Sleep(50 * time.Millisecond)

	health := tracker.GetHealth(domain.GatewayRazorpay)
	if health == nil {
		t.Fatal("expected health status, got nil")
	}

	if health.IsHealthy {
		t.Errorf("expected gateway to be unhealthy (80%% < 90%%), got healthy")
	}

	if health.SuccessRate != 0.8 {
		t.Errorf("expected 80%% success rate, got %.2f%%", health.SuccessRate*100)
	}

	if health.CooldownUntil.IsZero() {
		t.Errorf("expected cooldown to be set")
	}
}

func TestHealthTracker_MinSamplesRequired(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())
	defer tracker.Shutdown(context.Background())

	// Record only 5 transactions with 60% success (below threshold but < 10 samples)
	for i := 0; i < 3; i++ {
		tracker.RecordTransaction(domain.GatewayRazorpay, true)
	}
	for i := 0; i < 2; i++ {
		tracker.RecordTransaction(domain.GatewayRazorpay, false)
	}

	// Allow time for processing
	time.Sleep(50 * time.Millisecond)

	health := tracker.GetHealth(domain.GatewayRazorpay)
	if health == nil {
		t.Fatal("expected health status, got nil")
	}

	// Should still be healthy because we have < 10 samples
	// (buildHealthStatus requires total >= 10 OR failure == 0)
	if !health.IsHealthy {
		t.Errorf("expected gateway to be healthy with < 10 samples, got unhealthy")
	}
}

func TestHealthTracker_GetAllHealth(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
		{
			Name:             domain.GatewayPayU,
			Weight:           30,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())
	defer tracker.Shutdown(context.Background())

	// Record transactions for both gateways
	tracker.RecordTransaction(domain.GatewayRazorpay, true)
	tracker.RecordTransaction(domain.GatewayPayU, true)

	time.Sleep(50 * time.Millisecond)

	allHealth := tracker.GetAllHealth()

	if len(allHealth) != 2 {
		t.Errorf("expected 2 gateways, got %d", len(allHealth))
	}

	if _, exists := allHealth[domain.GatewayRazorpay]; !exists {
		t.Error("expected Razorpay health status")
	}

	if _, exists := allHealth[domain.GatewayPayU]; !exists {
		t.Error("expected PayU health status")
	}
}

func TestHealthTracker_InitialHealthy(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())
	defer tracker.Shutdown(context.Background())

	// Without any transactions, gateway should be healthy (no data = assume healthy)
	health := tracker.GetHealth(domain.GatewayRazorpay)
	if health == nil {
		t.Fatal("expected health status, got nil")
	}

	if !health.IsHealthy {
		t.Error("expected new gateway to be healthy by default")
	}

	if health.SuccessRate != 1.0 {
		t.Errorf("expected 100%% success rate for new gateway, got %.2f%%", health.SuccessRate*100)
	}
}

func TestHealthTracker_Shutdown(t *testing.T) {
	log := logger.New(
		testWriter{t},
		logger.LevelDebug,
		"test",
		logger.GetTraceID,
	)

	configs := []*domain.Gateway{
		{
			Name:             domain.GatewayRazorpay,
			Weight:           60,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	tracker := NewHealthTracker(configs, log)
	tracker.Start(context.Background())

	// Shutdown should complete without error
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := tracker.Shutdown(ctx)
	if err != nil {
		t.Errorf("expected clean shutdown, got error: %v", err)
	}
}
