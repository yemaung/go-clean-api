package command

import (
	"context"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

// DepositCommand carries input for crediting a wallet.
type DepositCommand struct {
	WalletID string
	// Amount is in the smallest currency unit (e.g. cents), same as domain.Money.
	Amount   int64
	Currency string
}

// DepositHandler executes the deposit use case.
type DepositHandler struct {
	wallets      domain.WalletRepository
	transactions domain.TransactionRepository
	ids          application.IDGenerator
	clock        application.Clock
	cache        application.WalletCache
	uow          application.UnitOfWork
}

// NewDepositHandler constructs a DepositHandler.
func NewDepositHandler(
	wallets domain.WalletRepository,
	transactions domain.TransactionRepository,
	ids application.IDGenerator,
	clock application.Clock,
	cache application.WalletCache,
	uow application.UnitOfWork,
) *DepositHandler {
	return &DepositHandler{
		wallets:      wallets,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
		cache:        cache,
		uow:          uow,
	}
}

// Handle loads the wallet, applies a deposit, persists the aggregate and an
// audit Transaction row in one database transaction.
func (h *DepositHandler) Handle(ctx context.Context, cmd DepositCommand) (*domain.Wallet, error) {
	if cmd.WalletID == "" {
		return nil, domain.ErrEmptyWalletID
	}
	w, err := h.wallets.GetByID(ctx, cmd.WalletID)
	if err != nil {
		return nil, err
	}
	money, err := domain.NewMoney(cmd.Amount, cmd.Currency)
	if err != nil {
		return nil, err
	}
	now := h.clock.Now()
	if err := w.Deposit(money, now); err != nil {
		return nil, err
	}
	var out *domain.Wallet
	err = h.uow.InTx(ctx, func(txCtx context.Context) error {
		if err := h.wallets.Save(txCtx, w); err != nil {
			return err
		}
		tx := &domain.Transaction{
			ID:        h.ids.NewID(),
			WalletID:  w.ID,
			Type:      domain.TransactionTypeDeposit,
			Amount:    money,
			Status:    domain.TransactionStatusCompleted,
			CreatedAt: now,
		}
		if err := h.transactions.Save(txCtx, tx); err != nil {
			return err
		}
		out = w
		return nil
	})
	if err != nil {
		return nil, err
	}
	_ = h.cache.Delete(ctx, w.ID)
	return out, nil
}
