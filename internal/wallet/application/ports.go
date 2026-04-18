package application

import (
	"context"
	"time"
)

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
	Delete(ctx context.Context, walletID string) error
}
