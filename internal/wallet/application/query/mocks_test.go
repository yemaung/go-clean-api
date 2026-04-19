package query_test

import (
	"context"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

type mockWalletRepo struct {
	getByID func(ctx context.Context, id string) (*domain.Wallet, error)
}

func (m *mockWalletRepo) GetByID(ctx context.Context, id string) (*domain.Wallet, error) {
	if m.getByID != nil {
		return m.getByID(ctx, id)
	}
	return nil, domain.ErrWalletNotFound
}

func (*mockWalletRepo) Save(context.Context, *domain.Wallet) error {
	panic("not used in query tests")
}

type mockTxRepo struct {
	list func(ctx context.Context, walletID string) ([]*domain.Transaction, error)
}

func (m *mockTxRepo) ListByWalletID(ctx context.Context, walletID string) ([]*domain.Transaction, error) {
	if m.list != nil {
		return m.list(ctx, walletID)
	}
	return nil, nil
}

func (*mockTxRepo) Save(context.Context, *domain.Transaction) error {
	panic("not used in query tests")
}

type mockCache struct {
	getFn   func(ctx context.Context, id string) (*domain.Wallet, error)
	setFn   func(ctx context.Context, w *domain.Wallet) error
	stored  map[string]*domain.Wallet
	gets    []string
	sets    []*domain.Wallet
	deleted []string
}

func newMockCache() *mockCache {
	return &mockCache{stored: make(map[string]*domain.Wallet)}
}

func (m *mockCache) Get(ctx context.Context, walletID string) (*domain.Wallet, error) {
	m.gets = append(m.gets, walletID)
	if m.getFn != nil {
		return m.getFn(ctx, walletID)
	}
	if w, ok := m.stored[walletID]; ok {
		return w, nil
	}
	return nil, application.ErrCacheMiss
}

func (m *mockCache) Set(ctx context.Context, w *domain.Wallet) error {
	m.sets = append(m.sets, w)
	if m.setFn != nil {
		return m.setFn(ctx, w)
	}
	if w != nil {
		m.stored[w.ID] = w
	}
	return nil
}

func (m *mockCache) Delete(_ context.Context, walletID string) error {
	m.deleted = append(m.deleted, walletID)
	delete(m.stored, walletID)
	return nil
}

var (
	_ application.WalletCache        = (*mockCache)(nil)
	_ domain.WalletRepository        = (*mockWalletRepo)(nil)
	_ domain.TransactionRepository   = (*mockTxRepo)(nil)
)
