package system

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/watermill/v4"
)

const (
	// orderingEventType is the type the test projection consumes. The drained
	// event and the live event share it and differ by ID, so the handled order
	// is asserted on IDs.
	orderingEventType = event.Type("ordering.applied")

	// seedEventType is not consumed by the test projection: the seed ends the
	// initial drain without showing up in the handled order.
	seedEventType = event.Type("ordering.seeded")

	// hangGuard bounds every channel wait, so a call that parks on a regression
	// fails the test instead of stalling the suite.
	hangGuard = 30 * time.Second

	// handledBufferSize keeps the test projection from ever blocking a worker
	// or the bus loop, even on a failure path.
	handledBufferSize = 16
)

// parkedCatchUpJournal is a scripted journal with one seed event.
//
// The host reads it twice. The initial drain reads from the start and gets the
// seed. The catch-up drain, which starts after the live handler is registered,
// reads from behind the seed: that read parks until the test releases it and
// then returns the older event. A live event that arrives in the meantime
// reaches the registered handler while the drain is still in flight.
//
// The park is a method of this type and not eventtest.FakeStore's ReadFromFn
// hook because the hook gets no context: a read parked there could not be
// cancelled by Host.Stop and would outlive a failing test.
type parkedCatchUpJournal struct {
	seed  event.Event
	older event.Event
	newer event.Event

	// parked is closed once the catch-up read is in flight.
	parked chan struct{}
	// release lets the parked catch-up read return.
	release chan struct{}

	parkOnce    sync.Once
	releaseOnce sync.Once
}

// ReadAll reports the seed only: the host never reads the whole journal, it
// seeks with ReadFrom.
func (j *parkedCatchUpJournal) ReadAll(context.Context) ([]event.Event, error) {
	return []event.Event{j.seed}, nil
}

// ReadFrom serves a read from the start of the journal (the initial drain's)
// with the seed and parks every later read (the catch-up drain's).
func (j *parkedCatchUpJournal) ReadFrom(
	ctx context.Context,
	afterID id.EventID,
	_ int,
) ([]event.Event, error) {
	if afterID.IsZero() {
		return []event.Event{j.seed}, nil
	}

	j.parkOnce.Do(func() { close(j.parked) })

	select {
	case <-j.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return []event.Event{j.older}, nil
}

// releaseDrain lets the parked catch-up read return. Idempotent, so the test
// body and the cleanup can both call it.
func (j *parkedCatchUpJournal) releaseDrain() {
	j.releaseOnce.Do(func() { close(j.release) })
}

// handledRecorder is a projection that consumes orderingEventType and reports
// every handled event ID on a channel, so tests wait for handling on a channel
// instead of polling.
type handledRecorder struct {
	handled chan id.EventID
}

func (p *handledRecorder) Name() string { return "ordering-recorder" }

func (p *handledRecorder) EventTypes() []event.Type {
	return []event.Type{orderingEventType}
}

func (p *handledRecorder) Handle(_ context.Context, evt event.Event) error {
	p.handled <- evt.ID()

	return nil
}

// newOrderingEvent builds a valid event of the given type with a fresh ID.
func newOrderingEvent(t *testing.T, eventType event.Type) event.Event {
	t.Helper()

	return eventtest.NewEvent(t, eventType, id.NewStreamID(), "Ordering", 1, nil)
}

// startParkedHost builds a real projection host on a parkedCatchUpJournal with
// the given options, starts it and waits until the catch-up drain's read is
// parked: by then the live handler is registered and the drain is in flight.
func startParkedHost(
	t *testing.T,
	opts ...projectionhost.HostOption,
) (*parkedCatchUpJournal, *handledRecorder) {
	t.Helper()

	journal := &parkedCatchUpJournal{
		seed:    newOrderingEvent(t, seedEventType),
		older:   newOrderingEvent(t, orderingEventType),
		newer:   newOrderingEvent(t, orderingEventType),
		parked:  make(chan struct{}),
		release: make(chan struct{}),
	}
	recorder := &handledRecorder{handled: make(chan id.EventID, handledBufferSize)}

	host, err := projectionhost.New(journal, &memoryCheckpointStore{}, opts...)
	if err != nil {
		t.Fatalf("projectionhost.New: %v", err)
	}

	if err := host.Register(recorder); err != nil {
		t.Fatalf("host.Register: %v", err)
	}

	// Cleanups run last in, first out: the drain is released before the host
	// is stopped, so a failed assertion cannot leave a worker parked.
	t.Cleanup(func() { _ = host.Stop() })
	t.Cleanup(journal.releaseDrain)

	// Host.Start warns when its context is cancelled underneath a running
	// host, so the host gets a context that lives until Stop is called.
	if err := host.Start(context.WithoutCancel(t.Context())); err != nil {
		t.Fatalf("host.Start: %v", err)
	}

	receiveOrFail(t, journal.parked, "the catch-up drain's read to park")

	return journal, recorder
}

// receiveOrFail reads one value from a channel and fails the test instead of
// hanging when nothing arrives in time.
func receiveOrFail[T any](t *testing.T, values <-chan T, what string) T {
	t.Helper()

	select {
	case value := <-values:
		return value
	case <-time.After(hangGuard):
		t.Fatalf("timed out waiting for %s", what)
	}

	var zero T

	return zero
}

// assertNothingReceived fails when a channel holds a value the test did not
// expect. It never waits, so the caller must already know the producer is done.
func assertNothingReceived[T any](t *testing.T, values <-chan T, what string) {
	t.Helper()

	select {
	case value := <-values:
		t.Fatalf("unexpected %s: %v", what, value)
	default:
	}
}

// TestProjectionHostOptions_OrdersLiveDeliveryBehindTheCatchUpDrain pins the
// ordering the constructor hands every system.New consumer: with the bus the
// constructor builds, a live event that reaches the registered handler while
// the catch-up drain is still reading waits for the drained, older event.
func TestProjectionHostOptions_OrdersLiveDeliveryBehindTheCatchUpDrain(t *testing.T) {
	t.Parallel()

	bus := watermill.NewEventBus()
	t.Cleanup(func() { _ = bus.Close() })

	// The middleware runs on the bus loop right before the host's live
	// handler, so its signal proves the live event reached that handler while
	// the drain is still parked. Without the gate the handler applies the
	// event right there, ahead of the drained one.
	dispatched := make(chan struct{}, 1)
	if err := bus.Use(func(next event.Handler) event.Handler {
		return func(ctx context.Context, evt event.Event) error {
			select {
			case dispatched <- struct{}{}:
			default:
			}

			return next(ctx, evt)
		}
	}); err != nil {
		t.Fatalf("bus.Use: %v", err)
	}

	journal, recorder := startParkedHost(t, projectionHostOptions(DomainConfig{}, bus)...)

	// The in-process bus acknowledges synchronously: Publish returns only
	// after the handler returned, which the gate defers to the drain.
	published := make(chan error, 1)
	go func() {
		published <- bus.Publish(context.WithoutCancel(t.Context()), journal.newer)
	}()

	receiveOrFail(t, dispatched, "the live event to reach the host handler")

	journal.releaseDrain()

	if err := receiveOrFail(t, published, "Publish to return after the drain completed"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	got := []id.EventID{
		receiveOrFail(t, recorder.handled, "the drained event to be handled"),
		receiveOrFail(t, recorder.handled, "the live event to be handled"),
	}
	if want := []id.EventID{journal.older.ID(), journal.newer.ID()}; !slices.Equal(got, want) {
		t.Fatalf("handled order = %s, want %s: the older drained event must be handled before the newer live one",
			got, want)
	}

	assertNothingReceived(t, recorder.handled, "handled event")
}

// TestProjectionHostOptions_LeavesOtherSubscribersUnordered pins the other
// side of the rule: a subscriber that is not the constructor's in-process bus
// gets no gate. Its SubscribeAll returns, so the catch-up drain runs, and a
// live event delivered while that drain is in flight is applied at once.
func TestProjectionHostOptions_LeavesOtherSubscribersUnordered(t *testing.T) {
	t.Parallel()

	// eventtest.FakeBus is an event.Bus that is not a *watermill.EventBus.
	bus := eventtest.NewFakeBus()
	registered := make(chan event.Handler, 1)
	bus.SubscribeAllFn(func(handler event.Handler) error {
		registered <- handler

		return nil
	})

	journal, recorder := startParkedHost(t, projectionHostOptions(DomainConfig{}, bus)...)
	handler := receiveOrFail(t, registered, "the host to register its live handler")

	live := newOrderingEvent(t, orderingEventType)
	applied := make(chan error, 1)
	go func() {
		applied <- handler(context.WithoutCancel(t.Context()), live)
	}()

	// A gate on this subscriber would park the handler until the drain
	// completes, and the drain completes only once the test releases it.
	if err := receiveOrFail(t, applied, "the live handler to return while the drain is parked"); err != nil {
		t.Fatalf("live handler returned %v while the catch-up drain was parked, want nil: the subscriber was gated",
			err)
	}

	if got := receiveOrFail(t, recorder.handled, "the live event to be handled while parked"); got != live.ID() {
		t.Fatalf("handled %s while the drain was parked, want the live event %s", got, live.ID())
	}

	// The drained event is applied only once the read is released.
	journal.releaseDrain()

	if got := receiveOrFail(
		t,
		recorder.handled,
		"the drained event to be handled after the release",
	); got != journal.older.ID() {
		t.Fatalf("handled %s after the release, want the drained event %s", got, journal.older.ID())
	}

	assertNothingReceived(t, recorder.handled, "handled event")
}

// TestProjectionHostOptions_KeepsConsumerOptionsAndAddsTheSubscriber pins the
// shape of the assembled slice: the consumer's options lead in their original
// order and only the system's live subscription follows.
func TestProjectionHostOptions_KeepsConsumerOptionsAndAddsTheSubscriber(t *testing.T) {
	t.Parallel()

	// event.Bus embeds event.Subscriber, so every non-nil bus is a subscriber:
	// a nil bus is the only value that takes the no-subscription path.
	watermillBus := watermill.NewEventBus()
	t.Cleanup(func() { _ = watermillBus.Close() })

	tests := []struct {
		name     string
		bus      event.Bus
		appended int
	}{
		{name: "no subscriber", bus: nil, appended: 0},
		{name: "other subscriber", bus: eventtest.NewFakeBus(), appended: 1},
		{name: "watermill bus", bus: watermillBus, appended: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			consumer := []projectionhost.HostOption{
				projectionhost.WithBatchSize(2),
				projectionhost.WithShutdownTimeout(2 * time.Second),
			}
			got := projectionHostOptions(DomainConfig{ProjectionHostOptions: consumer}, tc.bus)

			if len(got) != len(consumer)+tc.appended {
				t.Fatalf("got %d options, want the %d consumer options plus %d", len(got), len(consumer), tc.appended)
			}

			// Function values do not compare, but the same option value has
			// the same code pointer.
			for i, want := range consumer {
				if reflect.ValueOf(got[i]).Pointer() != reflect.ValueOf(want).Pointer() {
					t.Fatalf("option %d is not the consumer's own", i)
				}
			}
		})
	}
}

// TestCreateEventBus_SubscribeAllReturnsWithoutAnEvent pins the property the
// live ordering rests on: the bus the constructor builds registers a handler
// and returns from SubscribeAll without delivering anything, so the
// projection host's catch-up drain can run, and an event published afterwards
// still reaches that handler.
func TestCreateEventBus_SubscribeAllReturnsWithoutAnEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		deployment DeploymentConfig
	}{
		{name: "no buses", deployment: DeploymentConfig{}},
		{name: "bus without driver", deployment: DeploymentConfig{
			Buses: map[string]BusConfig{"main": {}},
		}},
		{name: "gochannel bus", deployment: DeploymentConfig{
			Buses: map[string]BusConfig{"main": {Driver: "gochannel"}},
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bus, err := createEventBus(tc.deployment)
			if err != nil {
				t.Fatalf("createEventBus: %v", err)
			}

			wb, ok := bus.(*watermill.EventBus)
			if !ok {
				t.Fatalf("createEventBus returned %T, want *watermill.EventBus", bus)
			}
			t.Cleanup(func() { _ = wb.Close() })

			// Buffered: the handler must never block the bus loop on the test.
			handled := make(chan event.Event, 1)
			subscribed := make(chan error, 1)
			go func() {
				subscribed <- wb.SubscribeAll(func(_ context.Context, evt event.Event) error {
					handled <- evt

					return nil
				})
			}()

			// A blocking subscriber would never return from SubscribeAll.
			if err := receiveOrFail(t, subscribed, "SubscribeAll to return without an event"); err != nil {
				t.Fatalf("SubscribeAll: %v", err)
			}

			assertNothingReceived(t, handled, "delivery without a published event")

			evt := newOrderingEvent(t, orderingEventType)
			published := make(chan error, 1)
			go func() {
				published <- wb.Publish(context.WithoutCancel(t.Context()), evt)
			}()

			if got := receiveOrFail(t, handled, "the published event to reach the handler"); got.ID() != evt.ID() {
				t.Fatalf("handler received %s, want the published event %s", got.ID(), evt.ID())
			}

			if err := receiveOrFail(t, published, "Publish to return after the handler acknowledged"); err != nil {
				t.Fatalf("Publish: %v", err)
			}

			assertNothingReceived(t, handled, "delivery")
		})
	}
}
