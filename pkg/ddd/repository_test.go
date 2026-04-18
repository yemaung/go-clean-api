package ddd_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yemaungmaung/go-clean-api/pkg/ddd"
)

// testAggregate is a minimal Aggregate for testing.
type testAggregate struct {
	ddd.AggregateRoot
}

// mockStateSaver records calls and can be configured to return an error.
type mockStateSaver struct {
	called bool
	err    error
}

func (m *mockStateSaver) SaveState(_ context.Context, _ *testAggregate) error {
	m.called = true
	return m.err
}

// mockEventSaver records saved events and can be configured to return an error.
type mockEventSaver struct {
	saved []ddd.DomainEvent
	err   error
}

func (m *mockEventSaver) SaveEvents(_ context.Context, events []ddd.DomainEvent) error {
	m.saved = append(m.saved, events...)
	return m.err
}

func TestRepository_Save_persistsStateAndEvents(t *testing.T) {
	saver := &mockStateSaver{}
	eventStore := &mockEventSaver{}
	repo := ddd.NewRepository[*testAggregate](eventStore, saver)

	agg := &testAggregate{}
	agg.AddEvent(stubEvent{"created"})
	agg.AddEvent(stubEvent{"deposited"})

	if err := repo.Save(context.Background(), agg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !saver.called {
		t.Error("expected SaveState to be called")
	}
	if len(eventStore.saved) != 2 {
		t.Errorf("expected 2 events saved, got %d", len(eventStore.saved))
	}
	if len(agg.Events()) != 0 {
		t.Error("expected events to be cleared after Save")
	}
}

func TestRepository_Save_noEvents_skipsEventSaver(t *testing.T) {
	saver := &mockStateSaver{}
	eventStore := &mockEventSaver{}
	repo := ddd.NewRepository[*testAggregate](eventStore, saver)

	agg := &testAggregate{} // no events

	if err := repo.Save(context.Background(), agg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(eventStore.saved) != 0 {
		t.Errorf("expected 0 events saved, got %d", len(eventStore.saved))
	}
}

func TestRepository_Save_stateSaverError_abortsEarly(t *testing.T) {
	boom := errors.New("db down")
	saver := &mockStateSaver{err: boom}
	eventStore := &mockEventSaver{}
	repo := ddd.NewRepository[*testAggregate](eventStore, saver)

	agg := &testAggregate{}
	agg.AddEvent(stubEvent{"created"})

	err := repo.Save(context.Background(), agg)
	if !errors.Is(err, boom) {
		t.Errorf("expected %v, got %v", boom, err)
	}
	if len(eventStore.saved) != 0 {
		t.Error("expected event saver NOT to be called when state saver fails")
	}
	if len(agg.Events()) != 1 {
		t.Error("expected events to remain on aggregate when Save fails")
	}
}
