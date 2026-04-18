package ddd

import "context"

// Aggregate is the type constraint for all aggregate roots managed by Repository[T].
// Every aggregate embeds AggregateRoot, satisfying this interface automatically.
type Aggregate interface {
	Events() []DomainEvent
	ClearEvents()
}

// StateSaver persists an aggregate's own table state within the transaction carried by ctx.
// Implementations live in the infrastructure layer and use GORM (or any ORM/driver) internally.
type StateSaver[T Aggregate] interface {
	SaveState(ctx context.Context, agg T) error
}

// EventSaver persists a batch of domain events to the outbox within the same transaction.
// pkg/infrastructure/mysql.OutboxRepository implements this interface.
type EventSaver interface {
	SaveEvents(ctx context.Context, events []DomainEvent) error
}

// Repository[T] composes SaveState + SaveEvents into a single atomic Save call.
//
// Concrete repos embed *Repository[T] and only implement StateSaver[T].SaveState —
// the outbox write is inherited automatically, so no command handler ever calls
// SaveEvents directly.
type Repository[T Aggregate] struct {
	events EventSaver
	saver  StateSaver[T]
}

// NewRepository constructs a Repository[T] for the given state saver and event store.
func NewRepository[T Aggregate](events EventSaver, saver StateSaver[T]) *Repository[T] {
	return &Repository[T]{events: events, saver: saver}
}

// Save persists the aggregate's state and its pending domain events atomically.
// The caller is responsible for starting a transaction and injecting it into ctx
// (see pkg/infrastructure/mysql.WithTx / TxFromContext).
func (r *Repository[T]) Save(ctx context.Context, agg T) error {
	if err := r.saver.SaveState(ctx, agg); err != nil {
		return err
	}
	if events := agg.Events(); len(events) > 0 {
		if err := r.events.SaveEvents(ctx, events); err != nil {
			return err
		}
	}
	agg.ClearEvents()
	return nil
}
