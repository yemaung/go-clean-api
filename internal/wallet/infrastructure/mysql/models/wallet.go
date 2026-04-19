package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Wallet maps the `wallets` table (db/migrations/001_create_wallets.sql).
type Wallet struct {
	ID        string          `gorm:"column:id;primaryKey;type:varchar(36)"`
	UserID    string          `gorm:"column:user_id;not null;index:idx_wallets_user_id"`
	Balance   decimal.Decimal `gorm:"column:balance;type:decimal(18,8);not null"`
	Currency  string          `gorm:"column:currency;type:char(3);not null"`
	CreatedAt time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt time.Time       `gorm:"column:updated_at;not null"`
}

// TableName keeps the singular table name.
func (Wallet) TableName() string {
	return "wallets"
}
