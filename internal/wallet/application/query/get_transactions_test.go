package query_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/application/query"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

func TestGetTransactionsHandler_Handle_success(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	m1, _ := domain.NewMoney(100, "USD")
	txs := []*domain.Transaction{
		{ID: "t1", WalletID: "w-1", Type: domain.TransactionTypeDeposit, Amount: m1, Status: domain.TransactionStatusCompleted, CreatedAt: now},
	}

	repo := &mockTxRepo{
		list: func(context.Context, string) ([]*domain.Transaction, error) {
			return txs, nil
		},
	}
	h := query.NewGetTransactionsHandler(repo)
	out, err := h.Handle(ctx, query.GetTransactionsQuery{WalletID: "w-1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].ID != "t1" {
		t.Fatalf("unexpected result: %+v", out)
	}
}

func TestGetTransactionsHandler_Handle_emptyWalletID(t *testing.T) {
	h := query.NewGetTransactionsHandler(&mockTxRepo{})
	_, err := h.Handle(context.Background(), query.GetTransactionsQuery{})
	if !errors.Is(err, domain.ErrEmptyWalletID) {
		t.Fatalf("expected ErrEmptyWalletID, got %v", err)
	}
}

func TestGetTransactionsHandler_Handle_repoError(t *testing.T) {
	boom := errors.New("db error")
	repo := &mockTxRepo{
		list: func(context.Context, string) ([]*domain.Transaction, error) {
			return nil, boom
		},
	}
	h := query.NewGetTransactionsHandler(repo)
	_, err := h.Handle(context.Background(), query.GetTransactionsQuery{WalletID: "w-1"})
	if !errors.Is(err, boom) {
		t.Fatalf("expected db error, got %v", err)
	}
}
