package mysql

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
	"github.com/yemaung/go-clean-api/internal/wallet/infrastructure/mysql/models"
	"github.com/yemaung/go-clean-api/pkg/ddd"
	pkgmysql "github.com/yemaung/go-clean-api/pkg/infrastructure/mysql"
	"gorm.io/gorm"
)

type walletRepository struct {
	base *ddd.Repository[*domain.Wallet]
	db   *gorm.DB
}

// NewWalletRepository wires ddd.Repository with MySQL persistence and the shared outbox.
func NewWalletRepository(db *gorm.DB, out *pkgmysql.OutboxRepository) domain.WalletRepository {
	r := &walletRepository{db: db}
	r.base = ddd.NewRepository[*domain.Wallet](out, r)
	return r
}

// SaveState implements ddd.StateSaver — wallet row only; outbox handled by base.Save.
func (r *walletRepository) SaveState(ctx context.Context, w *domain.Wallet) error {
	m := walletToModel(w)
	db := pkgmysql.DB(ctx, r.db)
	return db.Save(&m).Error
}

// Save persists aggregate state and domain events in one DB transaction.
// When ctx already carries a tx (UnitOfWork / nested call), it reuses it.
func (r *walletRepository) Save(ctx context.Context, w *domain.Wallet) error {
	if pkgmysql.HasTx(ctx) {
		return r.base.Save(ctx, w)
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := pkgmysql.WithTx(ctx, tx)
		return r.base.Save(txCtx, w)
	})
}

// GetByID loads a wallet from MySQL. Rehydrated aggregates have no pending events.
func (r *walletRepository) GetByID(ctx context.Context, id string) (*domain.Wallet, error) {
	var m models.Wallet
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return modelToWallet(m), nil
}

func walletToModel(w *domain.Wallet) models.Wallet {
	return models.Wallet{
		ID:        w.ID,
		UserID:    w.UserID,
		Balance:   decimal.NewFromInt(w.Balance.Amount),
		Currency:  w.Balance.Currency,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func modelToWallet(m models.Wallet) *domain.Wallet {
	money, err := domain.NewMoney(m.Balance.IntPart(), m.Currency)
	if err != nil {
		// Schema + domain invariants should prevent this; fail safe with zero.
		money, _ = domain.NewMoney(0, m.Currency)
	}
	return &domain.Wallet{
		ID:        m.ID,
		UserID:    m.UserID,
		Balance:   money,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
