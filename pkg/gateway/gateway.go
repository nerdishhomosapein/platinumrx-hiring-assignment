package gateway

import (
	"context"
	"errors"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
)

// ErrInvalidSignature is returned when callback signature verification fails.
var ErrInvalidSignature = errors.New("invalid callback signature")

// Gateway defines the interface for payment gateway operations.
type Gateway interface {
	// Name returns the gateway name.
	Name() domain.GatewayName

	// CreateOrder creates a new order/transaction on the payment gateway.
	// Returns the gateway transaction ID and any error.
	CreateOrder(ctx context.Context, transaction *domain.Transaction) (string, error)

	// VerifySignature verifies the callback signature/authenticity.
	// signature: the signature string from request headers (e.g., X-Razorpay-Signature)
	// payload: raw request body bytes for signature verification
	// Returns whether the signature is valid and any error.
	VerifySignature(ctx context.Context, signature string, payload []byte) (bool, error)
}

// CreateOrderRequest represents the request to create an order on a gateway.
type CreateOrderRequest struct {
	OrderID           string
	Amount            float64
	PaymentInstrument domain.PaymentInstrument
}

// CreateOrderResponse represents the response from creating an order.
type CreateOrderResponse struct {
	GatewayOrderID     string
	GatewayTransactionID string
	Status             string
}
