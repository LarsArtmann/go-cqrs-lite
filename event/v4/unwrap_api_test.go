package event_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
)

// TestDecorateStore_UnwrapIsReachableFromOutside pins Unwrap as public API:
// a caller outside the package resolves the base store through a decorator.
func TestDecorateStore_UnwrapIsReachableFromOutside(t *testing.T) {
	t.Parallel()

	base := eventtest.NewFakeStore()
	pass := func(events []event.Event) ([]event.Event, error) { return events, nil }

	decorated := event.DecorateStore(base, pass, nil)

	wrapper, ok := decorated.(interface{ Unwrap() event.Store })
	if !ok {
		t.Fatalf("decorated store %T does not expose Unwrap", decorated)
	}

	if got := wrapper.Unwrap(); got != event.Store(base) {
		t.Fatalf("Unwrap() = %T, want the base store", got)
	}
}
