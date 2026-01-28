package services

import (
	"context"
	"testing"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
	"github.com/nerdishhomosapein/payment-gateway-router/pkg/gateway"
)

func TestWeightedRandomSelection(t *testing.T) {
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
		{
			Name:             domain.GatewayCashfree,
			Weight:           10,
			Enabled:          true,
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	// Create mock gateways
	gateways := make(map[domain.GatewayName]gateway.Gateway)
	for _, cfg := range configs {
		switch cfg.Name {
		case domain.GatewayRazorpay:
			gateways[cfg.Name] = gateway.NewRazorpayGateway(cfg, log)
		case domain.GatewayPayU:
			gateways[cfg.Name] = gateway.NewPayUGateway(cfg, log)
		case domain.GatewayCashfree:
			gateways[cfg.Name] = gateway.NewCashfreeGateway(cfg, log)
		}
	}

	// Create health tracker
	healthTracker := NewHealthTracker(configs, log)
	healthTracker.Start(context.Background())
	defer healthTracker.Shutdown(context.Background())

	// Create gateway router
	router := NewGatewayRouter(gateways, configs, healthTracker, log)

	// Test gateway selection distribution
	selections := make(map[domain.GatewayName]int)
	iterations := 1000

	for i := 0; i < iterations; i++ {
		selected, err := router.SelectGateway(context.Background())
		if err != nil {
			t.Fatalf("SelectGateway failed: %v", err)
		}
		selections[selected]++
	}

	// Verify distribution is roughly according to weights
	// Razorpay should be ~60%, PayU ~30%, Cashfree ~10%
	razorpayPct := float64(selections[domain.GatewayRazorpay]) / float64(iterations) * 100
	payuPct := float64(selections[domain.GatewayPayU]) / float64(iterations) * 100
	cashfreePct := float64(selections[domain.GatewayCashfree]) / float64(iterations) * 100

	t.Logf("Distribution: Razorpay=%.1f%%, PayU=%.1f%%, Cashfree=%.1f%%",
		razorpayPct, payuPct, cashfreePct)

	// Allow 10% margin of error
	if razorpayPct < 50 || razorpayPct > 70 {
		t.Errorf("Razorpay selection out of expected range: %.1f%% (expected ~60%%)", razorpayPct)
	}
	if payuPct < 20 || payuPct > 40 {
		t.Errorf("PayU selection out of expected range: %.1f%% (expected ~30%%)", payuPct)
	}
	if cashfreePct < 5 || cashfreePct > 15 {
		t.Errorf("Cashfree selection out of expected range: %.1f%% (expected ~10%%)", cashfreePct)
	}
}

func TestSelectGateway_NoHealthyGateways(t *testing.T) {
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
			Enabled:          false, // Disabled
			SuccessThreshold: 0.90,
			WindowDuration:   15 * time.Minute,
			CooldownDuration: 30 * time.Minute,
		},
	}

	gateways := make(map[domain.GatewayName]gateway.Gateway)
	gateways[domain.GatewayRazorpay] = gateway.NewRazorpayGateway(configs[0], log)

	healthTracker := NewHealthTracker(configs, log)
	healthTracker.Start(context.Background())
	defer healthTracker.Shutdown(context.Background())

	router := NewGatewayRouter(gateways, configs, healthTracker, log)

	_, err := router.SelectGateway(context.Background())
	if err != domain.ErrNoHealthyGateway {
		t.Errorf("Expected ErrNoHealthyGateway, got %v", err)
	}
}

// testWriter implements io.Writer for testing
type testWriter struct {
	t *testing.T
}

func (tw testWriter) Write(p []byte) (n int, err error) {
	tw.t.Log(string(p))
	return len(p), nil
}
