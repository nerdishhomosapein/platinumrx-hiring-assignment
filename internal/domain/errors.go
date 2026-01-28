package domain

import "errors"

var (
	// ErrNoHealthyGateway is returned when no healthy gateway is available.
	ErrNoHealthyGateway = errors.New("no healthy gateway available")

	// ErrTransactionNotFound is returned when a transaction is not found.
	ErrTransactionNotFound = errors.New("transaction not found")

	// ErrInvalidAmount is returned when the transaction amount is invalid.
	ErrInvalidAmount = errors.New("invalid transaction amount")

	// ErrInvalidOrderID is returned when the order ID is invalid.
	ErrInvalidOrderID = errors.New("invalid order ID")

	// ErrGatewayNotFound is returned when a gateway is not found.
	ErrGatewayNotFound = errors.New("gateway not found")

	// ErrGatewayUnavailable is returned when a gateway is temporarily unavailable.
	ErrGatewayUnavailable = errors.New("gateway temporarily unavailable")

	// ErrInvalidPaymentInstrument is returned when payment instrument is invalid.
	ErrInvalidPaymentInstrument = errors.New("invalid payment instrument")

	// ErrGatewayTimeout is returned when gateway request times out.
	ErrGatewayTimeout = errors.New("gateway request timeout")

	// ErrInvalidCallback is returned when callback payload is invalid.
	ErrInvalidCallback = errors.New("invalid callback payload")
)
