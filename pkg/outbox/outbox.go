package outbox

import (
	"context"
	"time"

	"github.com/yemaungmaung/go-clean-api/pkg/ddd"
)

// Record represents a single domain event stored in the outbox table.
type Record struct {
	ID        string
	EventName string
	Payload   []byte
	Status    string
	CreatedAt time.Time
}

// Repository is the outbox persistence port.
//
// The infrastructure layer (pkg/infrastructure/mysql.OutboxRepository) provides
// the concrete implementation. It also satisfies ddd.EventSaver, so it can be
// injected directly into ddd.NewRepository[T].
type Repository interface {
	// SaveEvents persists domain events within the transaction carried by ctx.
	// Must be called in the same transaction as the aggregate's SaveState.
	SaveEvents(ctx context.Context, events []ddd.DomainEvent) error

	// FetchPending returns up to limit unpublished events, oldest-first.
	// Used by the Relay to poll and forward events to the message broker.
	FetchPending(ctx context.Context, limit int) ([]Record, error)

	// MarkPublished marks an event as successfully delivered to the broker.
	MarkPublished(ctx context.Context, id string) error
}
