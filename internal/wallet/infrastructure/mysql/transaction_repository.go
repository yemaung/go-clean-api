package mysql

import (
	"context"

	"github.com/shopspring/decimal"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
	"github.com/yemaung/go-clean-api/internal/wallet/infrastructure/mysql/models"
	pkgmysql "github.com/yemaung/go-clean-api/pkg/infrastructure/mysql"
	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository constructs a TransactionRepository backed by MySQL.
func NewTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Save(ctx context.Context, t *domain.Transaction) error {
	m := transactionToModel(t)
	return pkgmysql.DB(ctx, r.db).Create(&m).Error
}

func (r *transactionRepository) ListByWalletID(ctx context.Context, walletID string) ([]*domain.Transaction, error) {
	var rows []models.Transaction
	err := r.db.WithContext(ctx).
		Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]*domain.Transaction, 0, len(rows))
	for i := range rows {
		out = append(out, modelToTransaction(&rows[i]))
	}
	return out, nil
}

func transactionToModel(t *domain.Transaction) models.Transaction {
	return models.Transaction{
		ID:        t.ID,
		WalletID:  t.WalletID,
		Type:      string(t.Type),
		Amount:    decimal.NewFromInt(t.Amount.Amount),
		Currency:  t.Amount.Currency,
		Status:    string(t.Status),
		CreatedAt: t.CreatedAt,
	}
}

func modelToTransaction(m *models.Transaction) *domain.Transaction {
	money, err := domain.NewMoney(m.Amount.IntPart(), m.Currency)
	if err != nil {
		money, _ = domain.NewMoney(0, m.Currency)
	}
	return &domain.Transaction{
		ID:        m.ID,
		WalletID:  m.WalletID,
		Type:      domain.TransactionType(m.Type),
		Amount:    money,
		Status:    domain.TransactionStatus(m.Status),
		CreatedAt: m.CreatedAt,
	}
}
