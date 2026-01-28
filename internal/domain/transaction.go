package domain

import "time"

// TransactionStatus represents the status of a transaction.
type TransactionStatus string

const (
	TransactionStatusPending TransactionStatus = "pending"
	TransactionStatusSuccess TransactionStatus = "success"
	TransactionStatusFailure TransactionStatus = "failure"
)

// Transaction represents a payment transaction.
type Transaction struct {
	ID                string            `json:"id"`
	OrderID           string            `json:"order_id"`
	Amount            float64           `json:"amount"`
	Status            TransactionStatus `json:"status"`
	Gateway           string            `json:"gateway"`
	GatewayOrderID    string            `json:"gateway_order_id,omitempty"` // External reference from gateway
	PaymentInstrument PaymentInstrument `json:"payment_instrument"`
	FailureReason     string            `json:"failure_reason,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	AttemptNumber     int               `json:"attempt_number"` // Track retry attempts for same order
}

// PaymentInstrument represents the payment method used.
type PaymentInstrument struct {
	Type       string `json:"type"`        // card, upi, netbanking, wallet
	CardNumber string `json:"card_number"` // masked card number
	Expiry     string `json:"expiry"`      // MM/YY
	// Add more fields as needed for different payment types
}
