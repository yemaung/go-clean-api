package ddd_test

import (
	"testing"

	"github.com/yemaungmaung/go-clean-api/pkg/ddd"
)

type stubEvent struct{ name string }

func (s stubEvent) EventName() string { return s.name }

func TestAggregateRoot_AddAndReadEvents(t *testing.T) {
	var root ddd.AggregateRoot

	if len(root.Events()) != 0 {
		t.Fatalf("expected 0 events initially, got %d", len(root.Events()))
	}

	root.AddEvent(stubEvent{"foo"})
	root.AddEvent(stubEvent{"bar"})

	if len(root.Events()) != 2 {
		t.Fatalf("expected 2 events, got %d", len(root.Events()))
	}
	if root.Events()[0].EventName() != "foo" {
		t.Errorf("expected first event name 'foo', got %q", root.Events()[0].EventName())
	}
}

func TestAggregateRoot_ClearEvents(t *testing.T) {
	var root ddd.AggregateRoot
	root.AddEvent(stubEvent{"foo"})
	root.ClearEvents()

	if len(root.Events()) != 0 {
		t.Fatalf("expected 0 events after clear, got %d", len(root.Events()))
	}
}
