package domain

import (
	"context"
	"time"
)

// TransactionType classifies the direction of a balance change.
type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

// TransactionStatus represents the outcome of a transaction attempt.
type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

// Transaction is an immutable record of a single balance-changing event on a Wallet.
// It is an entity (has its own ID) but is NOT an aggregate root — it does not raise
// domain events and is always accessed through its parent Wallet.
type Transaction struct {
	ID        string
	WalletID  string
	Type      TransactionType
	Amount    Money
	Status    TransactionStatus
	CreatedAt time.Time
}

// TransactionRepository is the persistence port for Transaction records.
// The infrastructure layer provides the concrete implementation.
type TransactionRepository interface {
	// Save persists a new transaction record within the transaction carried by ctx.
	Save(ctx context.Context, t *Transaction) error

	// ListByWalletID returns all transactions for the given wallet, newest-first.
	ListByWalletID(ctx context.Context, walletID string) ([]*Transaction, error)
}
