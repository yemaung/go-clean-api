package domain

import (
	"context"
	"time"

	"github.com/yemaungmaung/go-clean-api/pkg/ddd"
)

// Wallet is the aggregate root of the wallet bounded context.
// It embeds ddd.AggregateRoot to inherit domain event collection; no other
// package outside the domain layer is aware of this embedding.
type Wallet struct {
	ddd.AggregateRoot

	ID        string
	UserID    string
	Balance   Money
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewWallet constructs a Wallet with zero balance and raises WalletCreated.
func NewWallet(id, userID, currency string, now time.Time) (*Wallet, error) {
	if id == "" {
		return nil, ErrEmptyWalletID
	}
	if userID == "" {
		return nil, ErrEmptyUserID
	}
	zero, err := NewMoney(0, currency)
	if err != nil {
		return nil, err
	}
	w := &Wallet{
		ID:        id,
		UserID:    userID,
		Balance:   zero,
		CreatedAt: now,
		UpdatedAt: now,
	}
	w.AddEvent(WalletCreated{WalletID: id, UserID: userID, Currency: currency})
	return w, nil
}

// Deposit adds amount to the wallet balance and raises MoneyDeposited.
func (w *Wallet) Deposit(amount Money, now time.Time) error {
	if amount.IsZero() {
		return ErrZeroDeposit
	}
	newBalance, err := w.Balance.Add(amount)
	if err != nil {
		return err
	}
	w.Balance = newBalance
	w.UpdatedAt = now
	w.AddEvent(MoneyDeposited{WalletID: w.ID, Amount: amount})
	return nil
}

// Withdraw removes amount from the wallet balance and raises MoneyWithdrawn.
func (w *Wallet) Withdraw(amount Money, now time.Time) error {
	if amount.IsZero() {
		return ErrZeroWithdrawal
	}
	newBalance, err := w.Balance.Sub(amount)
	if err != nil {
		return err
	}
	w.Balance = newBalance
	w.UpdatedAt = now
	w.AddEvent(MoneyWithdrawn{WalletID: w.ID, Amount: amount})
	return nil
}

// WalletRepository is the persistence port for Wallet aggregates.
// The infrastructure layer provides the concrete implementation.
type WalletRepository interface {
	// Save persists the wallet state and its pending domain events atomically.
	// The transaction must be injected via ctx (see pkg/infrastructure/mysql.WithTx).
	Save(ctx context.Context, w *Wallet) error

	// GetByID retrieves a Wallet by its ID. Returns an error if not found.
	GetByID(ctx context.Context, id string) (*Wallet, error)
}
