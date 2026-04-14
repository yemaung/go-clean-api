# go-clean-api

A production-grade Go API boilerplate built with:

- **Clean Architecture** — dependency rule enforced across all layers
- **DDD** — `Money` value object, `Wallet` aggregate root, domain events
- **CQRS** — separate `command/` and `query/` handlers in the application layer
- **Bounded contexts** — each module is fully self-contained under `internal/<module>/`
- **Transactional Outbox** — domain events saved atomically with state changes via generic `Repository[T]`
- **Multi-protocol delivery** — HTTP (chi), gRPC (buf), AMQP (RabbitMQ) all call the same command/query handlers
- **GORM** — ORM with separate DB model structs; domain types stay tag-free
- **goose** — SQL migrations in `db/migrations/` with Up/Down directives; runner embedded in app startup
- **google/wire** — compile-time dependency injection with per-package provider sets

## Architecture overview

```
HTTP Request  →  delivery/http/handler.go   ─┐
gRPC Request  →  delivery/grpc/handler.go   ─┼─→  command/ or query/  →  domain  →  infra
AMQP Message  →  delivery/amqp/consumer.go  ─┘

[pkg/infrastructure/amqp.Relay]
  polls outbox table  →  publishes events to RabbitMQ exchange
```

## Domain event flow (Transactional Outbox — automatic)

```
DepositCommand
  → wallet.Deposit(money)                ← aggregate raises MoneyDeposited

  → walletRepo.Save(wallet, tx)          ← single call from command handler
      ├── SaveState(wallet, tx)          ← wallet SQL via GORM (same tx)
      └── outbox.SaveEvents(events, tx)  ← auto via pkg/ddd.Repository[T], same tx
          wallet.ClearEvents()           ← auto

[pkg/infrastructure/amqp.Relay goroutine]
  → polls outbox WHERE status = 'pending'
  → publish to RabbitMQ exchange (routed by event_name)
  → outboxRepo.MarkPublished(id)
```

No command handler ever calls `SaveEvents` or `ClearEvents` directly.

## Folder structure

```
go-clean-api/
├── proto/                           ← source .proto files (versioned, committed)
│   └── wallet/
│       └── v1/
│           └── wallet.proto
├── gen/                             ← generated Go code (committed — no toolchain needed to build)
│   └── wallet/
│       └── v1/
│           ├── wallet.pb.go
│           └── wallet_grpc.pb.go
├── buf.yaml                         ← buf module config
├── buf.gen.yaml                     ← generation config: proto/ → gen/
│
├── cmd/
│   ├── api/
│   │   ├── main.go              ← entry point: config → InitApp → Run
│   │   ├── app.go               ← App struct; starts HTTP + gRPC servers + relay + consumer
│   │   ├── wire.go              ← lightweight Wire composer (wireinject build tag)
│   │   └── wire_gen.go          ← Wire-generated composition root
│   └── seeder/
│       └── main.go              ← standalone DB seeder (never runs in prod automatically)
│
├── db/
│   ├── migrations/              ← goose SQL files (Up + Down)
│   │   ├── 001_create_wallets.sql
│   │   ├── 002_create_transactions.sql
│   │   └── 003_create_outbox.sql
│   └── seeds/                   ← Go seed files per environment
│       └── dev_wallets.go       ← idempotent dev seed (FirstOrCreate)
│
├── internal/
│   └── wallet/                  ← bounded context (self-contained module)
│       ├── domain/              ← innermost ring — zero external dependencies
│       │   ├── money.go         ← Money value object
│       │   ├── events.go        ← WalletCreated, MoneyDeposited, MoneyWithdrawn
│       │   ├── wallet.go        ← Wallet (embeds pkg/ddd.AggregateRoot) + WalletRepository interface
│       │   └── transaction.go   ← Transaction entity + TransactionRepository interface
│       ├── application/
│       │   ├── ports.go         ← WalletCache interface
│       │   ├── command/         ← write side
│       │   │   ├── create_wallet.go
│       │   │   ├── create_wallet_test.go
│       │   │   ├── deposit.go
│       │   │   ├── deposit_test.go
│       │   │   ├── withdraw.go
│       │   │   ├── withdraw_test.go
│       │   │   └── wire_set.go  ← CommandSet
│       │   └── query/           ← read side
│       │       ├── get_wallet.go
│       │       ├── get_wallet_test.go
│       │       ├── get_transactions.go
│       │       ├── get_transactions_test.go
│       │       └── wire_set.go  ← QuerySet
│       ├── infrastructure/
│       │   ├── mysql/
│       │   │   ├── models/
│       │   │   │   ├── wallet_model.go      ← GORM model (tags live here only)
│       │   │   │   └── transaction_model.go
│       │   │   ├── wallet_repository.go     ← embeds ddd.Repository[*Wallet]; maps model ↔ domain
│       │   │   ├── transaction_repository.go
│       │   │   └── wire_set.go              ← WalletMySQLSet
│       │   └── redis/
│       │       ├── wallet_cache.go
│       │       └── wire_set.go              ← WalletRedisSet
│       └── delivery/
│           ├── http/                        ← REST (chi)
│           │   ├── handler.go
│           │   ├── router.go
│           │   └── dto.go
│           ├── grpc/                        ← gRPC
│           │   ├── handler.go               ← implements walletpb.WalletServiceServer
│           │   ├── dto.go                   ← maps proto types ↔ domain types
│           │   └── wire_set.go              ← GRPCSet
│           └── amqp/                        ← RabbitMQ inbound consumer
│               ├── consumer.go
│               ├── dto.go
│               └── wire_set.go              ← WalletAMQPSet
│
└── pkg/
    ├── ddd/
    │   ├── aggregate.go     ← AggregateRoot struct (Events, AddEvent, ClearEvents)
    │   └── repository.go    ← Repository[T Aggregate] + StateSaver[T] interface
    ├── outbox/
    │   └── outbox.go        ← OutboxRecord struct + OutboxRepository interface
    ├── config/
    │   └── config.go
    └── infrastructure/
        ├── mysql/
        │   ├── db.go                 ← NewDB — opens *gorm.DB
        │   ├── migrate.go            ← RunMigrations — goose up on startup
        │   ├── outbox_repository.go  ← implements outbox.OutboxRepository (shared by all modules)
        │   └── wire_set.go           ← MySQLConnSet + OutboxSet
        ├── redis/
        │   ├── client.go
        │   └── wire_set.go           ← RedisConnSet
        └── amqp/
            ├── connection.go         ← NewConnection
            ├── relay.go              ← Relay: polls outbox → publishes to RabbitMQ
            └── wire_set.go           ← AMQPConnSet + RelaySet
```

## Key design: `pkg/ddd.Repository[T]`

```go
// pkg/ddd/repository.go
type Aggregate interface {
    Events() []DomainEvent
    ClearEvents()
}

type StateSaver[T Aggregate] interface {
    SaveState(agg T, tx *gorm.DB) error
}

type Repository[T Aggregate] struct {
    outbox outbox.OutboxRepository
    saver  StateSaver[T]
}

// Save = SaveState (GORM) + SaveEvents (outbox) in one tx — automatic
func (r *Repository[T]) Save(agg T, tx *gorm.DB) error
```

Concrete repos only implement `SaveState` — event saving is inherited:

```go
// internal/wallet/infrastructure/mysql/wallet_repository.go
type walletRepository struct {
    base *ddd.Repository[*domain.Wallet]
    db   *gorm.DB
}

// Maps domain.Wallet → GORM model; GORM tags never touch domain types
func (r *walletRepository) SaveState(w *domain.Wallet, tx *gorm.DB) error {
    model := toModel(w)
    return tx.Save(&model).Error
}

func (r *walletRepository) Save(w *domain.Wallet, tx *gorm.DB) error { return r.base.Save(w, tx) }
func (r *walletRepository) GetByID(id string) (*domain.Wallet, error) { ... }
```

## GORM model isolation

GORM struct tags are confined to `infrastructure/mysql/models/`:

```go
// internal/wallet/infrastructure/mysql/models/wallet_model.go
type WalletModel struct {
    ID        string          `gorm:"primaryKey;type:varchar(36)"`
    UserID    string          `gorm:"not null;index;type:varchar(36)"`
    Balance   decimal.Decimal `gorm:"type:decimal(18,8);not null"`
    Currency  string          `gorm:"type:char(3);not null"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

func (WalletModel) TableName() string { return "wallets" }
```

`domain.Wallet` has no GORM tags — it is pure Go.

## Migrations (goose)

```bash
# Apply all pending migrations
goose -dir db/migrations mysql "$DSN" up

# Roll back the latest migration
goose -dir db/migrations mysql "$DSN" down
```

`RunMigrations` in `pkg/infrastructure/mysql/migrate.go` runs `goose up` automatically on app startup so the schema is always current.

## Data seeding

```bash
# Run the seeder (applies migrations first, then seeds dev data)
go run ./cmd/seeder
```

Seed functions are idempotent — safe to run multiple times.

## gRPC handler (same command/query handlers as HTTP)

```go
// internal/wallet/delivery/grpc/handler.go
type Handler struct {
    walletpb.UnimplementedWalletServiceServer
    deposit   *command.DepositHandler
    getWallet *query.GetWalletHandler
}

func (h *Handler) Deposit(ctx context.Context, req *walletpb.DepositRequest) (*walletpb.DepositResponse, error) {
    tx, err := h.deposit.Handle(ctx, command.DepositCommand{
        WalletID: req.WalletId,
        Amount:   req.Amount,
    })
    return toDepositResponse(tx), err
}
```

## Adding a new module (e.g. `user`)

1. Create `internal/user/` mirroring the `wallet/` structure
2. Add `proto/user/v1/user.proto` + run `buf generate`
3. Add `db/migrations/00N_create_users.sql` with goose Up/Down
4. Embed `ddd.Repository[*domain.User]` in `userRepository` — outbox autosave inherited
5. Add the new provider sets to `wire.Build(...)` in `cmd/api/wire.go`

## Getting started

```bash
cp .env.example .env
docker compose up -d
go run ./cmd/api
```

## Running database migrations manually

```bash
export $(cat .env | xargs)
goose -dir db/migrations mysql "$GOOSE_DBSTRING" up
```

## Seeding development data

```bash
go run ./cmd/seeder
```

## Regenerating gRPC code

```bash
buf generate
```

## Running tests

```bash
go test ./...
```
