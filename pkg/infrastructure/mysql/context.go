package mysql

import (
	"context"

	"gorm.io/gorm"
)

type txCtxKey struct{}

// WithTx attaches a GORM transaction handle to ctx. SaveState / SaveEvents
// implementations use DB(ctx, db) to run on that transaction when present.
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txCtxKey{}, tx)
}

// DB returns the transaction from ctx when WithTx was used; otherwise the
// pooled *gorm.DB with context applied.
func DB(ctx context.Context, db *gorm.DB) *gorm.DB {
	if v := ctx.Value(txCtxKey{}); v != nil {
		if tx, ok := v.(*gorm.DB); ok && tx != nil {
			return tx.WithContext(ctx)
		}
	}
	return db.WithContext(ctx)
}
