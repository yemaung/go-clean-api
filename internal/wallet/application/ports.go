package application

import (
	"context"
	"errors"
	"time"

	"github.com/yemaung/go-clean-api/internal/wallet/domain"
)

// ErrCacheMiss is returned by WalletCache.Get when the wallet is not cached.
// Query handlers fall back to the database on cache miss.
var ErrCacheMiss = errors.New("cache miss")

// Clock supplies the current time. Inject a fixed implementation in tests.
type Clock interface {
	Now() time.Time
}

// IDGenerator creates unique identifiers (e.g. UUID v4).
type IDGenerator interface {
	NewID() string
}

// WalletCache is a read-through cache for wallet reads; command handlers
// invalidate after successful writes.
type WalletCache interface {
	Get(ctx context.Context, walletID string) (*domain.Wallet, error)
	Set(ctx context.Context, w *domain.Wallet) error
	Delete(ctx context.Context, walletID string) error
}

// UnitOfWork runs multiple repository operations in one database transaction.
type UnitOfWork interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}
