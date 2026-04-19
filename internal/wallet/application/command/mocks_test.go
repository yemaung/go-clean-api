package command_test

import (
	"context"
	"fmt"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

type stubClock struct{ t time.Time }

func (c stubClock) Now() time.Time { return c.t }

type seqIDs struct {
	n      int
	prefix string
}

func (s *seqIDs) NewID() string {
	s.n++
	return fmt.Sprintf("%s-%d", s.prefix, s.n)
}

type mockWalletRepo struct {
	getByID func(ctx context.Context, id string) (*domain.Wallet, error)
	save    func(ctx context.Context, w *domain.Wallet) error

	saved []*domain.Wallet
}

func (m *mockWalletRepo) GetByID(ctx context.Context, id string) (*domain.Wallet, error) {
	if m.getByID != nil {
		return m.getByID(ctx, id)
	}
	return nil, domain.ErrWalletNotFound
}

func (m *mockWalletRepo) Save(ctx context.Context, w *domain.Wallet) error {
	m.saved = append(m.saved, w)
	if m.save != nil {
		return m.save(ctx, w)
	}
	return nil
}

type mockTxRepo struct {
	save func(ctx context.Context, t *domain.Transaction) error

	saved []*domain.Transaction
}

func (m *mockTxRepo) Save(ctx context.Context, t *domain.Transaction) error {
	m.saved = append(m.saved, t)
	if m.save != nil {
		return m.save(ctx, t)
	}
	return nil
}

func (m *mockTxRepo) ListByWalletID(context.Context, string) ([]*domain.Transaction, error) {
	panic("not implemented")
}

// passthroughUoW runs fn with the same ctx (no DB tx). Use in handler unit tests.
type passthroughUoW struct{}

func (passthroughUoW) InTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type mockCache struct {
	deleted []string
	err     error
}

func (m *mockCache) Get(context.Context, string) (*domain.Wallet, error) {
	return nil, application.ErrCacheMiss
}

func (m *mockCache) Set(context.Context, *domain.Wallet) error {
	return nil
}

func (m *mockCache) Delete(_ context.Context, walletID string) error {
	m.deleted = append(m.deleted, walletID)
	return m.err
}

var (
	_ application.Clock            = stubClock{}
	_ application.IDGenerator      = (*seqIDs)(nil)
	_ application.WalletCache      = (*mockCache)(nil)
	_ application.UnitOfWork      = passthroughUoW{}
	_ domain.WalletRepository      = (*mockWalletRepo)(nil)
	_ domain.TransactionRepository = (*mockTxRepo)(nil)
)
