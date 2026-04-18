package command_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yemaungmaung/go-clean-api/internal/wallet/application/command"
	"github.com/yemaungmaung/go-clean-api/internal/wallet/domain"
)

func TestCreateWalletHandler_Handle_success(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	ids := &seqIDs{prefix: "wal"}
	repo := &mockWalletRepo{}
	cache := &mockCache{}

	h := command.NewCreateWalletHandler(repo, ids, stubClock{t: now}, cache)

	w, err := h.Handle(ctx, command.CreateWalletCommand{UserID: "user-1", Currency: "USD"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if w.UserID != "user-1" || w.Balance.Currency != "USD" {
		t.Fatalf("unexpected wallet: %+v", w)
	}
	if len(w.Events()) != 1 {
		t.Fatalf("expected WalletCreated pending before infra clears events, got %d events", len(w.Events()))
	}
	if _, ok := w.Events()[0].(domain.WalletCreated); !ok {
		t.Fatalf("expected WalletCreated, got %T", w.Events()[0])
	}

	if len(repo.saved) != 1 {
		t.Fatalf("expected 1 Save, got %d", len(repo.saved))
	}
	if repo.saved[0].ID != w.ID {
		t.Errorf("saved id %q, want %q", repo.saved[0].ID, w.ID)
	}
	if len(cache.deleted) != 1 || cache.deleted[0] != w.ID {
		t.Errorf("cache deleted %v, want wallet id %q", cache.deleted, w.ID)
	}
}

func TestCreateWalletHandler_Handle_validation(t *testing.T) {
	ctx := context.Background()
	h := command.NewCreateWalletHandler(
		&mockWalletRepo{},
		&seqIDs{prefix: "x"},
		stubClock{t: time.Now()},
		&mockCache{},
	)

	_, err := h.Handle(ctx, command.CreateWalletCommand{UserID: "", Currency: "USD"})
	if !errors.Is(err, domain.ErrEmptyUserID) {
		t.Fatalf("expected ErrEmptyUserID, got %v", err)
	}
}

func TestCreateWalletHandler_Handle_saveError(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("db error")
	repo := &mockWalletRepo{
		save: func(context.Context, *domain.Wallet) error { return boom },
	}
	h := command.NewCreateWalletHandler(
		repo,
		&seqIDs{prefix: "wal"},
		stubClock{t: time.Now()},
		&mockCache{},
	)

	_, err := h.Handle(ctx, command.CreateWalletCommand{UserID: "u1", Currency: "USD"})
	if !errors.Is(err, boom) {
		t.Fatalf("expected db error, got %v", err)
	}
}
