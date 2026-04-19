package mysql

import (
	"context"

	"gorm.io/gorm"
)

// UnitOfWork runs application callbacks inside a single database transaction.
type UnitOfWork struct {
	db *gorm.DB
}

// NewUnitOfWork constructs a UnitOfWork bound to the shared GORM pool.
func NewUnitOfWork(db *gorm.DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

// InTx executes fn with ctx extended via WithTx so all DB(ctx, ...) calls share one tx.
func (u *UnitOfWork) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(WithTx(ctx, tx))
	})
}
