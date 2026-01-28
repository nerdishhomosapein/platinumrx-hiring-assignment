package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// TransactionStore provides storage for transactions.
type TransactionStore interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id string) (*domain.Transaction, error)
	GetByOrderID(ctx context.Context, orderID string) ([]*domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	GetAll(ctx context.Context) ([]*domain.Transaction, error)
}

// InMemoryTransactionStore is an in-memory implementation of TransactionStore.
type InMemoryTransactionStore struct {
	mu                  sync.RWMutex
	transactions        map[string]*domain.Transaction // key: transaction ID
	transactionsByOrder map[string][]*domain.Transaction // key: order ID
	log                 *logger.Logger
}

// NewInMemoryTransactionStore creates a new in-memory transaction store.
func NewInMemoryTransactionStore(log *logger.Logger) TransactionStore {
	return &InMemoryTransactionStore{
		transactions:        make(map[string]*domain.Transaction),
		transactionsByOrder: make(map[string][]*domain.Transaction),
		log:                 log,
	}
}

// Create stores a new transaction.
func (s *InMemoryTransactionStore) Create(ctx context.Context, transaction *domain.Transaction) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if transaction ID already exists
	if _, exists := s.transactions[transaction.ID]; exists {
		return fmt.Errorf("transaction with ID %s already exists", transaction.ID)
	}

	// Store by transaction ID
	s.transactions[transaction.ID] = transaction

	// Store by order ID for lookup
	s.transactionsByOrder[transaction.OrderID] = append(
		s.transactionsByOrder[transaction.OrderID],
		transaction,
	)

	s.log.Debug(ctx, "transaction created",
		"transaction_id", transaction.ID,
		"order_id", transaction.OrderID,
		"gateway", transaction.Gateway,
	)

	return nil
}

// copyTransaction creates a deep copy of a transaction to prevent data races.
func copyTransaction(t *domain.Transaction) *domain.Transaction {
	if t == nil {
		return nil
	}
	cp := *t
	return &cp
}

// GetByID retrieves a transaction by its ID.
func (s *InMemoryTransactionStore) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transaction, exists := s.transactions[id]
	if !exists {
		return nil, domain.ErrTransactionNotFound
	}

	return copyTransaction(transaction), nil
}

// GetByOrderID retrieves all transactions for a given order ID.
// This supports multiple attempts for the same order.
func (s *InMemoryTransactionStore) GetByOrderID(ctx context.Context, orderID string) ([]*domain.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transactions, exists := s.transactionsByOrder[orderID]
	if !exists || len(transactions) == 0 {
		return nil, domain.ErrTransactionNotFound
	}

	// Return deep copies to prevent data races
	result := make([]*domain.Transaction, len(transactions))
	for i, t := range transactions {
		result[i] = copyTransaction(t)
	}
	return result, nil
}

// Update updates an existing transaction.
func (s *InMemoryTransactionStore) Update(ctx context.Context, transaction *domain.Transaction) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if transaction exists
	existing, exists := s.transactions[transaction.ID]
	if !exists {
		return domain.ErrTransactionNotFound
	}

	// Update the transaction
	s.transactions[transaction.ID] = transaction

	// Update in the order lookup map
	orderTransactions := s.transactionsByOrder[transaction.OrderID]
	for i, t := range orderTransactions {
		if t.ID == transaction.ID {
			orderTransactions[i] = transaction
			break
		}
	}

	s.log.Debug(ctx, "transaction updated",
		"transaction_id", transaction.ID,
		"order_id", transaction.OrderID,
		"old_status", existing.Status,
		"new_status", transaction.Status,
	)

	return nil
}

// GetAll retrieves all transactions.
func (s *InMemoryTransactionStore) GetAll(ctx context.Context) ([]*domain.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transactions := make([]*domain.Transaction, 0, len(s.transactions))
	for _, t := range s.transactions {
		transactions = append(transactions, copyTransaction(t))
	}

	return transactions, nil
}
