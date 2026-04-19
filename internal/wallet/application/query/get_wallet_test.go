package query_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/application/query"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

func TestGetWalletHandler_Handle_cacheHit(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	cached, _ := domain.NewWallet("w-1", "u1", "USD", now)

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			t.Fatal("repository should not be called on cache hit")
			return nil, nil
		},
	}
	cache := newMockCache()
	_ = cache.Set(ctx, cached)

	h := query.NewGetWalletHandler(repo, cache)
	out, err := h.Handle(ctx, query.GetWalletQuery{WalletID: "w-1"})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "w-1" {
		t.Fatalf("got %q", out.ID)
	}
}

func TestGetWalletHandler_Handle_cacheMiss_loadsRepoAndSetsCache(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewWallet("w-1", "u1", "USD", now)

	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			return stored, nil
		},
	}
	cache := newMockCache()

	h := query.NewGetWalletHandler(repo, cache)
	out, err := h.Handle(ctx, query.GetWalletQuery{WalletID: "w-1"})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != stored.ID {
		t.Fatalf("wallet id mismatch")
	}
	if len(cache.sets) != 1 || cache.sets[0].ID != "w-1" {
		t.Fatalf("expected one cache Set for w-1, got %d sets", len(cache.sets))
	}
}

func TestGetWalletHandler_Handle_emptyWalletID(t *testing.T) {
	h := query.NewGetWalletHandler(&mockWalletRepo{}, newMockCache())
	_, err := h.Handle(context.Background(), query.GetWalletQuery{})
	if !errors.Is(err, domain.ErrEmptyWalletID) {
		t.Fatalf("expected ErrEmptyWalletID, got %v", err)
	}
}

func TestGetWalletHandler_Handle_notFound(t *testing.T) {
	repo := &mockWalletRepo{
		getByID: func(context.Context, string) (*domain.Wallet, error) {
			return nil, domain.ErrWalletNotFound
		},
	}
	cache := newMockCache()
	h := query.NewGetWalletHandler(repo, cache)
	_, err := h.Handle(context.Background(), query.GetWalletQuery{WalletID: "missing"})
	if !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("expected ErrWalletNotFound, got %v", err)
	}
}

func TestGetWalletHandler_Handle_cacheGetError(t *testing.T) {
	boom := errors.New("redis down")
	cache := &mockCache{
		getFn: func(context.Context, string) (*domain.Wallet, error) {
			return nil, boom
		},
	}
	h := query.NewGetWalletHandler(&mockWalletRepo{}, cache)
	_, err := h.Handle(context.Background(), query.GetWalletQuery{WalletID: "w-1"})
	if !errors.Is(err, boom) {
		t.Fatalf("expected cache error, got %v", err)
	}
}
