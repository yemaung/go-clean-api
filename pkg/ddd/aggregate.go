package ddd

// DomainEvent is the marker interface for all domain events.
type DomainEvent interface {
	EventName() string
}

// AggregateRoot is embedded by every aggregate to provide domain event collection.
// Concrete aggregates call AddEvent on every state-mutating operation, then
// pkg/ddd.Repository[T] drains and persists the events automatically on Save.
type AggregateRoot struct {
	events []DomainEvent
}

// AddEvent appends a domain event to the aggregate's pending event list.
func (a *AggregateRoot) AddEvent(e DomainEvent) {
	a.events = append(a.events, e)
}

// Events returns the pending domain events (read-only slice).
func (a *AggregateRoot) Events() []DomainEvent {
	return a.events
}

// ClearEvents removes all pending domain events.
// Called automatically by Repository[T].Save after events are persisted.
func (a *AggregateRoot) ClearEvents() {
	a.events = nil
}
