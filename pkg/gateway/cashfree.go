package gateway

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// CashfreeGateway is a mock implementation of Cashfree payment gateway.
type CashfreeGateway struct {
	config *domain.Gateway
	log    *logger.Logger
}

// NewCashfreeGateway creates a new Cashfree gateway instance.
func NewCashfreeGateway(config *domain.Gateway, log *logger.Logger) Gateway {
	return &CashfreeGateway{
		config: config,
		log:    log,
	}
}

// Name returns the gateway name.
func (c *CashfreeGateway) Name() domain.GatewayName {
	return domain.GatewayCashfree
}

// CreateOrder creates a new order on Cashfree.
// This is a mock implementation that simulates API call.
func (c *CashfreeGateway) CreateOrder(ctx context.Context, transaction *domain.Transaction) (string, error) {
	c.log.Info(ctx, "creating order on cashfree",
		"order_id", transaction.OrderID,
		"amount", transaction.Amount,
	)

	// Simulate API latency
	time.Sleep(time.Millisecond * time.Duration(40+rand.Intn(90)))

	// Mock: Generate a fake Cashfree order ID
	gatewayOrderID := fmt.Sprintf("cf_order_%d", time.Now().Unix())

	// Simulate occasional failures (6% chance)
	if rand.Float64() < 0.06 {
		return "", fmt.Errorf("cashfree API error: request failed")
	}

	c.log.Info(ctx, "order created successfully on cashfree",
		"order_id", transaction.OrderID,
		"gateway_order_id", gatewayOrderID,
	)

	return gatewayOrderID, nil
}

// VerifySignature verifies the Cashfree callback signature.
// In production: Verify X-Webhook-Signature header using HMAC-SHA256
func (c *CashfreeGateway) VerifySignature(ctx context.Context, signature string, payload []byte) (bool, error) {
	c.log.Info(ctx, "verifying cashfree signature",
		"signature_present", signature != "",
		"payload_size", len(payload),
	)

	// TODO: Implement actual signature verification
	// Real implementation would:
	// 1. Get timestamp from X-Webhook-Timestamp header
	// 2. Compute: expectedSig = Base64(HMAC-SHA256(timestamp + payload, webhookSecret))
	// 3. Compare with provided signature using constant-time comparison

	// Mock: Accept all signatures for now
	if signature == "" {
		c.log.Warn(ctx, "cashfree callback missing signature header")
		// In production, return false here
	}

	return true, nil
}
