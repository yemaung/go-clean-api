package command

import (
	"context"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

// WithdrawCommand carries input for debiting a wallet.
type WithdrawCommand struct {
	WalletID string
	Amount   int64
	Currency string
}

// WithdrawHandler executes the withdraw use case.
type WithdrawHandler struct {
	wallets      domain.WalletRepository
	transactions domain.TransactionRepository
	ids          application.IDGenerator
	clock        application.Clock
	cache        application.WalletCache
	uow          application.UnitOfWork
}

// NewWithdrawHandler constructs a WithdrawHandler.
func NewWithdrawHandler(
	wallets domain.WalletRepository,
	transactions domain.TransactionRepository,
	ids application.IDGenerator,
	clock application.Clock,
	cache application.WalletCache,
	uow application.UnitOfWork,
) *WithdrawHandler {
	return &WithdrawHandler{
		wallets:      wallets,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
		cache:        cache,
		uow:          uow,
	}
}

// Handle loads the wallet, applies a withdrawal, persists the aggregate and an
// audit Transaction row in one database transaction.
func (h *WithdrawHandler) Handle(ctx context.Context, cmd WithdrawCommand) (*domain.Wallet, error) {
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
	if err := w.Withdraw(money, now); err != nil {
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
			Type:      domain.TransactionTypeWithdrawal,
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
