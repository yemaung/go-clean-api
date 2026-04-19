package command_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/application/command"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

func TestDepositHandler_Handle_success(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	wal, err := domain.NewWallet("w-1", "u1", "USD", now)
	if err != nil {
		t.Fatal(err)
	}
	wal.ClearEvents()

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			return wal, nil
		},
	}
	txRepo := &mockTxRepo{}
	cache := &mockCache{}
	ids := &seqIDs{prefix: "tx"}

	h := command.NewDepositHandler(repo, txRepo, ids, stubClock{t: now}, cache, passthroughUoW{})

	out, err := h.Handle(ctx, command.DepositCommand{WalletID: "w-1", Amount: 500, Currency: "USD"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.Balance.Amount != 500 {
		t.Fatalf("balance = %d, want 500", out.Balance.Amount)
	}

	if len(repo.saved) != 1 {
		t.Fatalf("expected wallet Save, got %d", len(repo.saved))
	}
	if len(txRepo.saved) != 1 {
		t.Fatalf("expected transaction Save, got %d", len(txRepo.saved))
	}
	if txRepo.saved[0].Type != domain.TransactionTypeDeposit {
		t.Errorf("tx type = %s", txRepo.saved[0].Type)
	}
	if txRepo.saved[0].Amount.Amount != 500 {
		t.Errorf("tx amount = %d", txRepo.saved[0].Amount.Amount)
	}
	if len(cache.deleted) != 1 || cache.deleted[0] != "w-1" {
		t.Errorf("cache invalidation = %v", cache.deleted)
	}
}

func TestDepositHandler_Handle_emptyWalletID(t *testing.T) {
	h := command.NewDepositHandler(
		&mockWalletRepo{},
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: time.Now()},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.DepositCommand{WalletID: "", Amount: 1, Currency: "USD"})
	if !errors.Is(err, domain.ErrEmptyWalletID) {
		t.Fatalf("expected ErrEmptyWalletID, got %v", err)
	}
}

func TestDepositHandler_Handle_walletNotFound(t *testing.T) {
	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			return nil, domain.ErrWalletNotFound
		},
	}
	h := command.NewDepositHandler(
		repo,
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: time.Now()},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.DepositCommand{WalletID: "missing", Amount: 1, Currency: "USD"})
	if !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("expected ErrWalletNotFound, got %v", err)
	}
}

func TestDepositHandler_Handle_domainValidation(t *testing.T) {
	now := time.Now()
	wal, _ := domain.NewWallet("w-1", "u1", "USD", now)
	wal.ClearEvents()

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) { return wal, nil },
	}
	h := command.NewDepositHandler(
		repo,
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: now},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.DepositCommand{WalletID: "w-1", Amount: 0, Currency: "USD"})
	if !errors.Is(err, domain.ErrZeroDeposit) {
		t.Fatalf("expected ErrZeroDeposit, got %v", err)
	}
}

func TestDepositHandler_Handle_currencyMismatch(t *testing.T) {
	now := time.Now()
	wal, _ := domain.NewWallet("w-1", "u1", "USD", now)
	wal.ClearEvents()

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) { return wal, nil },
	}
	h := command.NewDepositHandler(
		repo,
		&mockTxRepo{},
		&seqIDs{prefix: "tx"},
		stubClock{t: now},
		&mockCache{},
		passthroughUoW{},
	)
	_, err := h.Handle(context.Background(), command.DepositCommand{WalletID: "w-1", Amount: 100, Currency: "EUR"})
	if !errors.Is(err, domain.ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
	}
}
