package query

import (
	"context"

	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

// GetTransactionsQuery lists ledger rows for a wallet (read side).
type GetTransactionsQuery struct {
	WalletID string
}

// GetTransactionsHandler executes the list-transactions read use case.
type GetTransactionsHandler struct {
	transactions domain.TransactionRepository
}

// NewGetTransactionsHandler constructs a GetTransactionsHandler.
func NewGetTransactionsHandler(transactions domain.TransactionRepository) *GetTransactionsHandler {
	return &GetTransactionsHandler{transactions: transactions}
}

// Handle returns transactions for the wallet, newest-first per repository contract.
func (h *GetTransactionsHandler) Handle(ctx context.Context, q GetTransactionsQuery) ([]*domain.Transaction, error) {
	if q.WalletID == "" {
		return nil, domain.ErrEmptyWalletID
	}
	return h.transactions.ListByWalletID(ctx, q.WalletID)
}
