package mysql

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"github.com/yemaung/go-clean-api/internal/wallet/application"
	pkgmysql "github.com/yemaung/go-clean-api/pkg/infrastructure/mysql"
)

// Set binds wallet bounded-context MySQL adapters for google/wire (cmd/api).
var Set = wire.NewSet(
	NewWalletOutbox,
	NewWalletRepository,
	NewTransactionRepository,
	pkgmysql.NewUnitOfWork,
	wire.Bind(new(application.UnitOfWork), new(*pkgmysql.UnitOfWork)),
)

// NewWalletOutbox constructs the shared outbox repository with wallet event encoding.
func NewWalletOutbox(db *gorm.DB) *pkgmysql.OutboxRepository {
	return pkgmysql.NewOutboxRepository(db, MarshalDomainEvent)
}
