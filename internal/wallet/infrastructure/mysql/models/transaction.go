package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Transaction maps the `transactions` table (db/migrations/002_create_transactions.sql).
type Transaction struct {
	ID        string          `gorm:"column:id;primaryKey;type:varchar(36)"`
	WalletID  string          `gorm:"column:wallet_id;not null;index:idx_transactions_wallet_id"`
	Type      string          `gorm:"column:type;type:varchar(10);not null"`
	Amount    decimal.Decimal `gorm:"column:amount;type:decimal(18,8);not null"`
	Currency  string          `gorm:"column:currency;type:char(3);not null"`
	Status    string          `gorm:"column:status;type:varchar(10);not null"`
	CreatedAt time.Time       `gorm:"column:created_at;not null"`
}

// TableName keeps the singular table name.
func (Transaction) TableName() string {
	return "transactions"
}
