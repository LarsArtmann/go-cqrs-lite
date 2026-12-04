package event_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
)

// TestDecorateStore_UnwrapReachesBase pins Unwrap as public API: a decorated
// store exposes its inner store, so nested decoration unwraps to the base.
func TestDecorateStore_UnwrapReachesBase(t *testing.T) {
	t.Parallel()

	base := eventtest.NewFakeStore()
	pass := func(events []event.Event) ([]event.Event, error) { return events, nil }

	if got := event.DecorateStore(base, nil, nil); got != event.Store(base) {
		t.Fatal("two nil transforms must return the store unchanged")
	}

	inner := event.DecorateStore(base, pass, nil)
	outer := event.DecorateStore(inner, nil, pass)

	wrapper, ok := outer.(interface{ Unwrap() event.Store })
	if !ok {
		t.Fatalf("decorated store %T does not expose Unwrap", outer)
	}

	if got := wrapper.Unwrap(); got != inner {
		t.Fatalf("outer Unwrap() = %T, want the inner decorator %T", got, inner)
	}

	if inner.(interface{ Unwrap() event.Store }).Unwrap() != event.Store(base) {
		t.Fatal("nested Unwrap() does not reach the base store")
	}
}
