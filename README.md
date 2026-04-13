# go-clean-api

A production-grade Go REST API and boilerplate built with:

- **Clean Architecture** — dependency rule enforced across all layers
- **DDD** — `Money` value object, `Wallet` aggregate root, domain events
- **CQRS** — separate `command/` and `query/` handlers in the application layer
- **Bounded contexts** — each module is fully self-contained under `internal/<module>/`
- **google/wire** — compile-time dependency injection with per-package provider sets

## Folder structure

```
go-clean-api/
├── cmd/
│   └── api/
│       ├── main.go              ← entry point: config → InitApp → Run
│       ├── app.go               ← App struct + graceful shutdown
│       ├── wire.go              ← lightweight Wire composer (wireinject build tag)
│       └── wire_gen.go          ← Wire-generated composition root
├── internal/
│   └── wallet/                  ← bounded context (self-contained module)
│       ├── domain/              ← innermost ring — zero infra dependencies
│       │   ├── money.go         ← Money value object
│       │   ├── events.go        ← AggregateRoot base + domain events
│       │   ├── wallet.go        ← Wallet aggregate root + WalletRepository interface
│       │   └── transaction.go   ← Transaction entity + TransactionRepository interface
│       ├── application/         ← use case layer
│       │   ├── ports.go         ← WalletCache interface (shared port)
│       │   ├── command/         ← write side
│       │   │   ├── create_wallet.go
│       │   │   ├── deposit.go
│       │   │   ├── withdraw.go
│       │   │   └── wire_set.go  ← CommandSet provider set
│       │   └── query/           ← read side
│       │       ├── get_wallet.go
│       │       ├── get_transactions.go
│       │       └── wire_set.go  ← QuerySet provider set
│       ├── infrastructure/      ← concrete adapters
│       │   ├── mysql/
│       │   │   ├── wallet_repository.go
│       │   │   ├── transaction_repository.go
│       │   │   └── wire_set.go  ← MySQLSet provider set
│       │   └── redis/
│       │       ├── wallet_cache.go
│       │       └── wire_set.go  ← RedisSet provider set
│       └── delivery/
│           └── http/            ← chi handlers, router, request/response DTOs
├── pkg/
│   ├── config/                  ← env-based config
│   └── infrastructure/          ← shared adapters (DB conn, Redis client)
│       ├── mysql/
│       │   ├── db.go
│       │   └── wire_set.go      ← MySQLConnSet provider set
│       └── redis/
│           ├── client.go
│           └── wire_set.go      ← RedisConnSet provider set
├── migrations/                  ← SQL migration files
└── docs/                        ← architecture diagrams
```

## Adding a new module (e.g. `user`)

1. Create `internal/user/` mirroring the `wallet/` structure
2. Add `user.CommandSet`, `user.QuerySet` to `wire.Build(...)` in `cmd/api/wire.go`

Nothing else changes. Each bounded context is independently extractable into a microservice.

## Getting started

```bash
cp .env.example .env
docker compose up -d
go run ./cmd/api
```

## Running tests

```bash
go test ./...
```
