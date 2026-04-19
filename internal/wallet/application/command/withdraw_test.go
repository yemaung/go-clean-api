package command_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/application/command"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

func TestWithdrawHandler_Handle_success(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	wal, err := domain.NewWallet("w-1", "u1", "USD", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = wal.Deposit(mustMoney(t, 1000, "USD"), now)
	wal.ClearEvents()

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			return wal, nil
		},
	}
	txRepo := &mockTxRepo{}
	cache := &mockCache{}
	ids := &seqIDs{prefix: "tx"}

	h := command.NewWithdrawHandler(repo, txRepo, ids, stubClock{t: now}, cache, passthroughUoW{})

	out, err := h.Handle(ctx, command.WithdrawCommand{WalletID: "w-1", Amount: 300, Currency: "USD"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.Balance.Amount != 700 {
		t.Fatalf("balance = %d, want 700", out.Balance.Amount)
	}

	if len(txRepo.saved) != 1 {
		t.Fatalf("expected transaction Save, got %d", len(txRepo.saved))
	}
	if txRepo.saved[0].Type != domain.TransactionTypeWithdrawal {
		t.Errorf("tx type = %s", txRepo.saved[0].Type)
	}
	if len(cache.deleted) != 1 || cache.deleted[0] != "w-1" {
		t.Errorf("cache invalidation = %v", cache.deleted)
	}
}

func TestWithdrawHandler_Handle_insufficientFunds(t *testing.T) {
	now := time.Now()
	wal, _ := domain.NewWallet("w-1", "u1", "USD", now)
	_ = wal.Deposit(mustMoney(t, 100, "USD"), now)
	wal.ClearEvents()

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) { return wal, nil },
	}
	h := command.NewWithdrawHandler(
		repo,
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: now},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.WithdrawCommand{WalletID: "w-1", Amount: 500, Currency: "USD"})
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	if len(repo.saved) != 0 {
		t.Error("expected no wallet save on failed withdraw")
	}
}

func TestWithdrawHandler_Handle_emptyWalletID(t *testing.T) {
	h := command.NewWithdrawHandler(
		&mockWalletRepo{},
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: time.Now()},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.WithdrawCommand{WalletID: "", Amount: 1, Currency: "USD"})
	if !errors.Is(err, domain.ErrEmptyWalletID) {
		t.Fatalf("expected ErrEmptyWalletID, got %v", err)
	}
}

func mustMoney(t *testing.T, amount int64, currency string) domain.Money {
	t.Helper()
	m, err := domain.NewMoney(amount, currency)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
