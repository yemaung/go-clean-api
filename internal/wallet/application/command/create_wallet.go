package command

import (
	"context"

	"github.com/yemaungmaung/go-clean-api/internal/wallet/application"
	"github.com/yemaungmaung/go-clean-api/internal/wallet/domain"
)

// CreateWalletCommand carries input for opening a new wallet.
type CreateWalletCommand struct {
	UserID   string
	Currency string
}

// CreateWalletHandler executes the create-wallet use case.
type CreateWalletHandler struct {
	wallets domain.WalletRepository
	ids     application.IDGenerator
	clock   application.Clock
	cache   application.WalletCache
}

// NewCreateWalletHandler constructs a CreateWalletHandler.
func NewCreateWalletHandler(
	wallets domain.WalletRepository,
	ids application.IDGenerator,
	clock application.Clock,
	cache application.WalletCache,
) *CreateWalletHandler {
	return &CreateWalletHandler{
		wallets: wallets,
		ids:     ids,
		clock:   clock,
		cache:   cache,
	}
}

// Handle creates a wallet aggregate and persists it. Domain validation errors
// (empty user, invalid currency, etc.) are returned as-is.
func (h *CreateWalletHandler) Handle(ctx context.Context, cmd CreateWalletCommand) (*domain.Wallet, error) {
	w, err := domain.NewWallet(h.ids.NewID(), cmd.UserID, cmd.Currency, h.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := h.wallets.Save(ctx, w); err != nil {
		return nil, err
	}
	_ = h.cache.Delete(ctx, w.ID)
	return w, nil
}
