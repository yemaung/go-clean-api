package command_test

import (
	"context"
	"fmt"
	"time"

	"github.com/yemaungmaung/go-clean-api/internal/wallet/application"
	"github.com/yemaungmaung/go-clean-api/internal/wallet/domain"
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

type mockCache struct {
	deleted []string
	err     error
}

func (m *mockCache) Delete(_ context.Context, walletID string) error {
	m.deleted = append(m.deleted, walletID)
	return m.err
}

var (
	_ application.Clock        = stubClock{}
	_ application.IDGenerator  = (*seqIDs)(nil)
	_ application.WalletCache  = (*mockCache)(nil)
	_ domain.WalletRepository  = (*mockWalletRepo)(nil)
	_ domain.TransactionRepository = (*mockTxRepo)(nil)
)
