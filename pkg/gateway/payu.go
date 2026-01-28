package gateway

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// PayUGateway is a mock implementation of PayU payment gateway.
type PayUGateway struct {
	config *domain.Gateway
	log    *logger.Logger
}

// NewPayUGateway creates a new PayU gateway instance.
func NewPayUGateway(config *domain.Gateway, log *logger.Logger) Gateway {
	return &PayUGateway{
		config: config,
		log:    log,
	}
}

// Name returns the gateway name.
func (p *PayUGateway) Name() domain.GatewayName {
	return domain.GatewayPayU
}

// CreateOrder creates a new order on PayU.
// This is a mock implementation that simulates API call.
func (p *PayUGateway) CreateOrder(ctx context.Context, transaction *domain.Transaction) (string, error) {
	p.log.Info(ctx, "creating order on payu",
		"order_id", transaction.OrderID,
		"amount", transaction.Amount,
	)

	// Simulate API latency
	time.Sleep(time.Millisecond * time.Duration(60+rand.Intn(120)))

	// Mock: Generate a fake PayU transaction ID
	gatewayTxnID := fmt.Sprintf("payu_txn_%d", time.Now().Unix())

	// Simulate occasional failures (7% chance - slightly higher than Razorpay)
	if rand.Float64() < 0.07 {
		return "", fmt.Errorf("payu API error: service unavailable")
	}

	p.log.Info(ctx, "order created successfully on payu",
		"order_id", transaction.OrderID,
		"gateway_txn_id", gatewayTxnID,
	)

	return gatewayTxnID, nil
}

// VerifySignature verifies the PayU callback hash.
// In production: SHA512(salt|status||||||udf5|udf4|udf3|udf2|udf1|email|firstname|productinfo|amount|txnid|key)
func (p *PayUGateway) VerifySignature(ctx context.Context, signature string, payload []byte) (bool, error) {
	p.log.Info(ctx, "verifying payu signature",
		"signature_present", signature != "",
		"payload_size", len(payload),
	)

	// TODO: Implement actual hash verification
	// Real implementation would:
	// 1. Parse payload to extract all required fields
	// 2. Compute reverse hash: SHA512(salt|status|...|key)
	// 3. Compare with provided hash using constant-time comparison

	// Mock: Accept all signatures for now
	if signature == "" {
		p.log.Warn(ctx, "payu callback missing hash")
		// In production, return false here
	}

	return true, nil
}
