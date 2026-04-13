# go-clean-api

A production-grade Go REST API and boilerplate built with:

- **Clean Architecture** — dependency rule enforced across all layers
- **DDD** — `Money` value object, `Wallet` aggregate root, domain events
- **CQRS** — separate `command/` and `query/` handlers in the application layer
- **google/wire** — compile-time dependency injection with per-package provider sets

## Folder structure

```
go-clean-api/
├── cmd/
│   └── api/
│       ├── main.go          ← entry point: config → InitApp → Run
│       ├── app.go           ← App struct + graceful shutdown
│       ├── wire.go          ← lightweight Wire composer (wireinject build tag)
│       └── wire_gen.go      ← Wire-generated composition root
├── internal/
│   ├── domain/              ← innermost ring — zero infra dependencies
│   │   ├── money.go         ← Money value object
│   │   ├── events.go        ← AggregateRoot base + domain events
│   │   ├── wallet.go        ← Wallet aggregate root + WalletRepository interface
│   │   └── transaction.go   ← Transaction entity + TransactionRepository interface
│   ├── application/         ← use case layer
│   │   ├── ports.go         ← WalletCache interface (shared port)
│   │   ├── command/         ← write side
│   │   │   ├── create_wallet.go
│   │   │   ├── deposit.go
│   │   │   ├── withdraw.go
│   │   │   └── wire_set.go  ← CommandSet provider set
│   │   └── query/           ← read side
│   │       ├── get_wallet.go
│   │       ├── get_transactions.go
│   │       └── wire_set.go  ← QuerySet provider set
│   ├── infrastructure/      ← concrete adapters
│   │   ├── mysql/
│   │   │   ├── db.go
│   │   │   ├── wallet_repository.go
│   │   │   ├── transaction_repository.go
│   │   │   └── wire_set.go  ← MySQLSet provider set
│   │   └── redis/
│   │       ├── client.go
│   │       ├── wallet_cache.go
│   │       └── wire_set.go  ← RedisSet provider set
│   └── delivery/
│       └── http/            ← chi handlers, router, request/response DTOs
├── pkg/
│   └── config/              ← env-based config
├── migrations/              ← SQL migration files
└── docs/                    ← architecture diagrams
```

## Adding a new module

Each module only requires two steps:
1. Add its packages under `internal/` — each with its own `wire_set.go`
2. Add its provider set to `wire.Build(...)` in `cmd/api/wire.go`

Nothing else in `cmd/api/` changes.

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
