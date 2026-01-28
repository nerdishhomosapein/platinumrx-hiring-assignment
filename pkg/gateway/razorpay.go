package gateway

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// RazorpayGateway is a mock implementation of Razorpay payment gateway.
type RazorpayGateway struct {
	config *domain.Gateway
	log    *logger.Logger
}

// NewRazorpayGateway creates a new Razorpay gateway instance.
func NewRazorpayGateway(config *domain.Gateway, log *logger.Logger) Gateway {
	return &RazorpayGateway{
		config: config,
		log:    log,
	}
}

// Name returns the gateway name.
func (r *RazorpayGateway) Name() domain.GatewayName {
	return domain.GatewayRazorpay
}

// CreateOrder creates a new order on Razorpay.
// This is a mock implementation that simulates API call.
func (r *RazorpayGateway) CreateOrder(ctx context.Context, transaction *domain.Transaction) (string, error) {
	r.log.Info(ctx, "creating order on razorpay",
		"order_id", transaction.OrderID,
		"amount", transaction.Amount,
	)

	// Simulate API latency
	time.Sleep(time.Millisecond * time.Duration(50+rand.Intn(100)))

	// Mock: Generate a fake Razorpay order ID
	gatewayOrderID := fmt.Sprintf("rzp_order_%d", time.Now().Unix())

	// Simulate occasional failures (5% chance)
	if rand.Float64() < 0.05 {
		return "", fmt.Errorf("razorpay API error: gateway timeout")
	}

	r.log.Info(ctx, "order created successfully on razorpay",
		"order_id", transaction.OrderID,
		"gateway_order_id", gatewayOrderID,
	)

	return gatewayOrderID, nil
}

// VerifySignature verifies the Razorpay callback signature.
// In production: HMAC-SHA256(razorpay_order_id + "|" + razorpay_payment_id, webhook_secret)
func (r *RazorpayGateway) VerifySignature(ctx context.Context, signature string, payload []byte) (bool, error) {
	r.log.Info(ctx, "verifying razorpay signature",
		"signature_present", signature != "",
		"payload_size", len(payload),
	)

	// TODO: Implement actual signature verification
	// Real implementation would:
	// 1. Parse payload to extract razorpay_order_id and razorpay_payment_id
	// 2. Compute: expectedSig = HMAC-SHA256(order_id + "|" + payment_id, webhookSecret)
	// 3. Compare with provided signature using constant-time comparison

	// Mock: Accept all signatures for now
	if signature == "" {
		r.log.Warn(ctx, "razorpay callback missing signature header")
		// In production, return false here
	}

	return true, nil
}
