// Package decider implements the pure-function stream pattern for event sourcing.
//
// A Decider[State] replaces a mutable entity with a pure fold: the
// Apply function takes the current state and an event, returning the new state.
// The decision logic (command → events) is supplied separately as a
// [DecideFunc] to Repository.ExecuteRef — it is NOT a field on Decider[State].
//
// The Repository[State] handles the full lifecycle: load → apply → decide → save → publish.
//
// # Quick Start
//
//	d := decider.Decider[UserState]{
//	    Initial: UserState{},
//	    Apply: func(s UserState, evt event.Event) (UserState, error) {
//	        switch evt.Type() {
//	        case "user.created":
//	            return applyCreated(s, evt)
//	        }
//	        return s, nil
//	    },
//	}
//
//	repo, _ := decider.NewRepository[UserState](store, bus, d)
//
//	err := repo.ExecuteRef(ctx, id.NewStreamRef("User", aggID),
//	    func(state UserState, version event.Version) ([]event.Event, error) {
//	        return event.NewEvents(aggID, "User", version,
//	            []event.Type{"user.created"},
//	            []any{UserCreated{Name: "Alice"}},
//	        )
//	    },
//	)
//
// # Time Travel
//
//	userRef := id.NewStreamRef("User", aggID)
//	state, version, _ := repo.LoadRef(ctx, userRef)
//	state, version, _ = repo.LoadAtVersionRef(ctx, userRef, 3)
//	state, version, _ = repo.LoadAtTimeRef(ctx, userRef, cutoff)
//
// # Schema Evolution (Upcasting)
//
// Connect decider with the schema/ module by decorating the store before
// passing it to NewRepository. The decorated store implements event.Store
// transparently — the decider loads upcasted events without any code change:
//
//	store := event.DecorateStore(rawStore, nil,
//	    schema.UpcastSourceTransform(
//	        schema.NewUpcaster("user.created", 1, upcastV1ToV2),
//	    ),
//	)
//	repo, _ := decider.NewRepository[UserState](store, bus, d)
//	// repo.Load now returns events with schema version 2, even if stored as v1
//
// # Load Coalescing
//
// Repository uses singleflight.Group internally to coalesce concurrent Load
// calls for the same stream into a single store.Load query. When N goroutines
// execute commands targeting the same stream simultaneously, only one DB read
// occurs — all callers receive the same immutable event slice. This is transparent:
// no API change, no configuration needed. Only load is coalesced; Save and Publish
// still execute independently per caller.
//
// To disable coalescing (e.g. when the store provides its own caching), pass
// WithLoadCoalescing[State](false):
//
//	repo, _ := decider.NewRepository(store, bus, d,
//	    decider.WithLoadCoalescing[MyState](false))
//
// # Hot-State Cache
//
// WithStateCache enables an in-memory TinyLFU cache of folded stream state.
// On a cache hit, Load fetches only events since the cached version
// (O(new events)) instead of replaying the full history (O(total events)).
// Execute updates the cache after every successful write, keeping it fresh.
//
//	cache := decider.NewStateCache[MyState](256)
//	repo, _ := decider.NewRepository(store, bus, d,
//	    decider.WithStateCache[MyState](cache))
//
// Benchmark: 7.4x faster Load (2090→283 ns/op) with 500-event history,
// measured before #209 added the clone comparison (about 0.15 µs per hit on
// a host under load).
// The cache is process-local and best-effort — misses fall back to the normal
// load path. Profile before enabling; for small streams the fold cost may
// be negligible.
//
// The cache stores and hands out CBOR clones of the state and keeps a state
// only when its clone is indistinguishable from it. A state that holds a
// time.Time never is (the codec cuts its fraction and replaces its zone), so
// it is never cached and every Load replays the stream. Keep a moment in
// event.Instant or in unix nanoseconds; NewStateCache lists the other shapes
// that fail.
//
// # Read-Pressure Snapshot Strategy
//
// Combine WithSnapshotStrategy with snapshot.NewReadPressure to snapshot
// streams that are read frequently but written rarely. EveryNEvents only
// triggers on write count; ReadPressure triggers on read count:
//
//	rp, _ := snapshot.NewReadPressure(50)
//	repo, _ := decider.NewRepository(store, bus, d,
//	    decider.WithSnapshotStore[MyState](snapStore),
//	    decider.WithCodec[MyState](codec.JSONCodec{}),
//	    decider.WithSnapshotStrategy[MyState](rp))
//	// After 50 Loads, the next Execute saves a snapshot automatically.
package decider
