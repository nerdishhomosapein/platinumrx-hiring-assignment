package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/storage"
)

// TransactionService handles transaction business logic.
type TransactionService struct {
	store          storage.TransactionStore
	gatewayRouter  *GatewayRouter
	healthTracker  *HealthTracker
	log            *logger.Logger
}

// NewTransactionService creates a new transaction service.
func NewTransactionService(
	store storage.TransactionStore,
	gatewayRouter *GatewayRouter,
	healthTracker *HealthTracker,
	log *logger.Logger,
) *TransactionService {
	return &TransactionService{
		store:         store,
		gatewayRouter: gatewayRouter,
		healthTracker: healthTracker,
		log:           log,
	}
}

// InitiateTransaction initiates a new transaction.
func (ts *TransactionService) InitiateTransaction(ctx context.Context, orderID string, amount float64, instrument domain.PaymentInstrument) (*domain.Transaction, error) {
	// Validate input
	if orderID == "" {
		return nil, domain.ErrInvalidOrderID
	}
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	ts.log.Info(ctx, "initiating transaction",
		"order_id", orderID,
		"amount", amount,
		"payment_type", instrument.Type,
	)

	// Get existing transactions for this order to determine attempt number
	attemptNumber := 1
	existingTxns, err := ts.store.GetByOrderID(ctx, orderID)
	if err == nil && len(existingTxns) > 0 {
		attemptNumber = len(existingTxns) + 1
		ts.log.Info(ctx, "retry attempt for order",
			"order_id", orderID,
			"attempt_number", attemptNumber,
		)
	}

	// Select a gateway based on load and health
	gatewayName, err := ts.gatewayRouter.SelectGateway(ctx)
	if err != nil {
		ts.log.Error(ctx, "failed to select gateway",
			"error", err,
			"order_id", orderID,
		)
		return nil, err
	}

	// Create transaction entity
	transaction := &domain.Transaction{
		ID:                uuid.New().String(),
		OrderID:           orderID,
		Amount:            amount,
		Status:            domain.TransactionStatusPending,
		Gateway:           string(gatewayName),
		PaymentInstrument: instrument,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
		AttemptNumber:     attemptNumber,
	}

	// Get gateway implementation
	gw, err := ts.gatewayRouter.GetGateway(gatewayName)
	if err != nil {
		ts.log.Error(ctx, "failed to get gateway implementation",
			"error", err,
			"gateway", gatewayName,
		)
		return nil, err
	}

	// Call gateway to create order
	gatewayOrderID, err := gw.CreateOrder(ctx, transaction)
	if err != nil {
		ts.log.Error(ctx, "failed to create order on gateway",
			"error", err,
			"gateway", gatewayName,
			"order_id", orderID,
		)
		// Note: We don't record health stats here - health is tracked based on
		// final payment outcome from callbacks, not API call success
		return nil, fmt.Errorf("gateway error: %w", err)
	}

	// Store gateway order ID for callback mapping
	transaction.GatewayOrderID = gatewayOrderID

	ts.log.Info(ctx, "order created on gateway",
		"gateway", gatewayName,
		"gateway_order_id", gatewayOrderID,
		"transaction_id", transaction.ID,
	)

	// Store transaction
	if err := ts.store.Create(ctx, transaction); err != nil {
		ts.log.Error(ctx, "failed to store transaction",
			"error", err,
			"transaction_id", transaction.ID,
		)
		return nil, fmt.Errorf("storage error: %w", err)
	}

	return transaction, nil
}

// ProcessCallback processes a callback from a payment gateway.
func (ts *TransactionService) ProcessCallback(ctx context.Context, orderID string, status string, gatewayName domain.GatewayName, reason string) error {
	ts.log.Info(ctx, "processing callback",
		"order_id", orderID,
		"status", status,
		"gateway", gatewayName,
		"reason", reason,
	)

	// Get transactions for this order
	transactions, err := ts.store.GetByOrderID(ctx, orderID)
	if err != nil {
		ts.log.Error(ctx, "transaction not found for callback",
			"error", err,
			"order_id", orderID,
		)
		return domain.ErrTransactionNotFound
	}

	// Find the most recent transaction for this gateway
	var transaction *domain.Transaction
	for i := len(transactions) - 1; i >= 0; i-- {
		if transactions[i].Gateway == string(gatewayName) {
			transaction = transactions[i]
			break
		}
	}

	if transaction == nil {
		ts.log.Error(ctx, "no matching transaction found for gateway",
			"order_id", orderID,
			"gateway", gatewayName,
		)
		return domain.ErrTransactionNotFound
	}

	// Update transaction status
	oldStatus := transaction.Status
	if status == "success" {
		transaction.Status = domain.TransactionStatusSuccess
		ts.healthTracker.RecordTransaction(gatewayName, true)
	} else {
		transaction.Status = domain.TransactionStatusFailure
		transaction.FailureReason = reason
		ts.healthTracker.RecordTransaction(gatewayName, false)
	}
	transaction.UpdatedAt = time.Now()

	// Update in store
	if err := ts.store.Update(ctx, transaction); err != nil {
		ts.log.Error(ctx, "failed to update transaction",
			"error", err,
			"transaction_id", transaction.ID,
		)
		return err
	}

	ts.log.Info(ctx, "transaction updated from callback",
		"transaction_id", transaction.ID,
		"order_id", orderID,
		"old_status", oldStatus,
		"new_status", transaction.Status,
		"gateway", gatewayName,
	)

	return nil
}

// GetTransaction retrieves a transaction by ID.
func (ts *TransactionService) GetTransaction(ctx context.Context, id string) (*domain.Transaction, error) {
	return ts.store.GetByID(ctx, id)
}

// GetTransactionsByOrderID retrieves all transactions for an order.
func (ts *TransactionService) GetTransactionsByOrderID(ctx context.Context, orderID string) ([]*domain.Transaction, error) {
	return ts.store.GetByOrderID(ctx, orderID)
}

// GetAllTransactions retrieves all transactions.
func (ts *TransactionService) GetAllTransactions(ctx context.Context) ([]*domain.Transaction, error) {
	return ts.store.GetAll(ctx)
}

// GetGatewayHealth returns health status of all gateways.
func (ts *TransactionService) GetGatewayHealth(ctx context.Context) map[domain.GatewayName]*domain.GatewayHealth {
	return ts.healthTracker.GetAllHealth()
}
