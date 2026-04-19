package query

import (
	"context"
	"errors"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

// GetWalletQuery loads a single wallet by ID (read model / aggregate rehydration).
type GetWalletQuery struct {
	WalletID string
}

// GetWalletHandler executes the get-wallet read use case with cache-aside loading.
type GetWalletHandler struct {
	wallets domain.WalletRepository
	cache   application.WalletCache
}

// NewGetWalletHandler constructs a GetWalletHandler.
func NewGetWalletHandler(wallets domain.WalletRepository, cache application.WalletCache) *GetWalletHandler {
	return &GetWalletHandler{wallets: wallets, cache: cache}
}

// Handle returns the wallet from cache when present; otherwise loads from the
// repository and repopulates the cache. Real cache failures on Get are surfaced;
// Set failures are ignored (best-effort).
func (h *GetWalletHandler) Handle(ctx context.Context, q GetWalletQuery) (*domain.Wallet, error) {
	if q.WalletID == "" {
		return nil, domain.ErrEmptyWalletID
	}
	w, err := h.cache.Get(ctx, q.WalletID)
	if err != nil && !errors.Is(err, application.ErrCacheMiss) {
		return nil, err
	}
	if w != nil {
		return w, nil
	}
	w, err = h.wallets.GetByID(ctx, q.WalletID)
	if err != nil {
		return nil, err
	}
	_ = h.cache.Set(ctx, w)
	return w, nil
}
