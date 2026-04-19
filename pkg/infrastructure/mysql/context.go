package mysql

import (
	"context"

	"gorm.io/gorm"
)

type txCtxKey struct{}

// HasTx reports whether ctx carries an active GORM transaction from WithTx.
func HasTx(ctx context.Context) bool {
	v := ctx.Value(txCtxKey{})
	tx, ok := v.(*gorm.DB)
	return ok && tx != nil
}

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
