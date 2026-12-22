package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
	_ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // register the "sqlite" driver
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// go-cqrs-lite in ~140 lines — the simplest useful example.
//
// Pipeline: Command → Decider → Event Store → Projection Host → metaengine
// read model. The consumer declares only events, state, decide logic, and
// folds. The deployer picks engines in ONE place (in-memory here); swap
// memory → sqlite/postgres/pebble by changing a single EngineConfig line —
// the consumer code doesn't change.

const (
	evtIncremented = event.Type("counter.incremented")
	cmdIncrement   = command.Type("counter.increment")
	streamType     = "Counter"

	primaryEngine            = "primary"
	counterCollection        = "counter_increments"
	projectionSettleDeadline = 5 * time.Second
	projectionPollInterval   = 20 * time.Millisecond

	// jsonKeyCounter and jsonKeyValue name the CounterRow fields the read
	// refers to by string: the total is the sum of value per counter.
	jsonKeyCounter = "counter"
	jsonKeyValue   = "value"
)

var errProjectionConvergence = errors.New("projection did not converge")

type IncrementedPayload struct {
	Amount int `json:"amount"`
}

type CounterState struct{ Value int }

func applyCounter(s CounterState, evt event.Event) (CounterState, error) {
	if evt.Type() != evtIncremented {
		return s, nil
	}

	p, err := event.DecodePayloadAuto[IncrementedPayload](evt)
	if err != nil {
		return s, err
	}

	s.Value += p.Amount

	return s, nil
}

// increment returns a DecideFunc that the Repository executes against
// the current (replayed) state. Version enables optimistic concurrency.
func increment(aggID id.StreamID, amount int) decider.DecideFunc[CounterState] {
	return func(_ CounterState, v event.Version) ([]event.Event, error) {
		evt, err := event.New(evtIncremented, aggID, streamType,
			v.Increment(), IncrementedPayload{Amount: amount})
		if err != nil {
			return nil, err
		}

		return []event.Event{evt}, nil
	}
}

// IncrementCmd is the only write-side API callers need; the dispatcher
// routes it to the decider registered for streamType.
type IncrementCmd struct {
	*command.BasicCommand

	Amount int
}

// CounterRow is ONE row of the read model: the amount a single
// counter.incremented event added (Value), tagged with the counter it
// belongs to (Counter, the stream ID). The row is ABSOLUTE: it states the
// event's own amount, never a running total, so the same key always carries
// the same value.
type CounterRow struct {
	Counter string `json:"counter"`
	Value   int    `json:"value"`
}

// CounterView is what callers read: the counter's value, derived by a
// grouped sum over its CounterRow (see counterTotal). The total is never
// stored, so a replayed event cannot inflate it.
type CounterView struct {
	Value int `json:"value"`
}

// counterProjection declares the read model as ONE fold over the event
// type. Each event writes its own absolute row, keyed by the EVENT's ID
// (r.ID, stamped by the projection adapter); e.ID is the counter's stream
// ID, kept in the row so reads can group by it. metaengine upserts, so
// re-applying an event (replay, catch-up, rebuild) rewrites the same row
// instead of adding its amount a second time.
func counterProjection() ([]system.ProjectionDeclaration, *projectionadapter.TypeDecoder) {
	query := metaengine.Query[counterLookup, CounterRow](counterCollection,
		metaengine.OnRecordTyped(
			string(evtIncremented),
			projectionadapter.EventWithID[IncrementedPayload]{},
			func(r record.Record, e projectionadapter.EventWithID[IncrementedPayload]) (string, CounterRow) {
				return r.ID, CounterRow{Counter: e.ID, Value: e.Payload.Amount}
			},
		),
	)

	decoder := projectionadapter.NewTypeDecoder(
		projectionadapter.Register(evtIncremented, IncrementedPayload{}),
	)

	return []system.ProjectionDeclaration{system.RawQuery(query)}, decoder
}

// counterLookup is the (unused) query-input type; reads go through
// counterTotal, a grouped sum over the rows of one counter.
type counterLookup struct{}

// buildSystem wires the composition root. dsn == "" selects the in-memory
// engine; any other value selects SQLite at that path. This is the ONE
// function an operator changes to deploy differently. Drivers self-register
// via init(), so each backend the deployment might use needs one blank
// import (the sqlite import above).
func buildSystem(ctx context.Context, dsn string) (*system.System, error) {
	projection, typeDecoder := counterProjection()

	engine := system.EngineConfig{Driver: "memory"}
	if dsn != "" {
		engine = system.EngineConfig{Driver: "sqlite", DSN: dsn}
	}

	deployment := system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{primaryEngine: engine},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: primaryEngine},
			{Role: system.RoleProjections, Engine: primaryEngine},
		},
	}

	domain := system.DomainConfig{
		Commands: func(sys *system.System) {
			if err := system.RegisterDecider(sys, streamType, decider.Decider[CounterState]{
				Initial: CounterState{},
				Apply:   applyCounter,
			}); err != nil {
				panic(err)
			}

			err := system.RegisterCommand[IncrementCmd, CounterState](sys, cmdIncrement,
				func(cmdCtx context.Context, cmd IncrementCmd) system.Op[CounterState] {
					return system.Execute(cmdCtx, cmd.StreamID(), streamType,
						increment(cmd.StreamID(), cmd.Amount))
				})
			if err != nil {
				panic(err)
			}
		},
		Projections:           projection,
		ProjectionTypeDecoder: typeDecoder,
	}

	return system.New(ctx, domain, deployment)
}

// counterTotal returns the counter's value: a grouped sum over the
// counter_increments rows, grouped by the counter field. The engine answers
// it with one SQL GROUP BY when it can; WithLimit(0) keeps the Go-side
// fallback from summing only the first 100 rows. found is false until the
// projection has delivered at least one event of that counter.
func counterTotal(
	ctx context.Context,
	store *metaengine.Store,
	counterID id.StreamID,
) (CounterView, bool, error) {
	reader := metaengine.NewReader[CounterRow](store, counterCollection)

	sums, err := reader.GroupedSum(ctx, jsonKeyValue, jsonKeyCounter, metaengine.WithLimit(0))
	if err != nil {
		return CounterView{}, false, err
	}

	sum, found := sums[counterID.Get()]

	return CounterView{Value: int(sum)}, found, nil
}

// runPipeline starts the projection host (it replays the journal, then
// follows live), dispatches the increments, and reads the projected total,
// polling until the projection catches up.
func runPipeline(
	ctx context.Context,
	sys *system.System,
	counterID id.StreamID,
) (CounterView, error) {
	hostCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() { _ = sys.ProjectionHost().Start(hostCtx) }()

	if err := dispatchIncrements(ctx, sys, counterID); err != nil {
		return CounterView{}, err
	}

	return awaitCounterTotal(ctx, sys.MetaEngine(), counterID)
}

// dispatchIncrements appends the example's three increments (+5, +3, +2)
// to the counter's stream through the command dispatcher.
func dispatchIncrements(ctx context.Context, sys *system.System, counterID id.StreamID) error {
	for _, amt := range []int{5, 3, 2} {
		bc, err := command.New(cmdIncrement, counterID)
		if err != nil {
			return err
		}

		if err := sys.CommandDispatcher().
			Dispatch(ctx, IncrementCmd{BasicCommand: bc, Amount: amt}); err != nil {
			return err
		}
	}

	return nil
}

// awaitCounterTotal polls counterTotal until the read model holds the
// expected value; past the deadline it names the seams that could have
// stalled it instead of returning a bare timeout.
func awaitCounterTotal(
	ctx context.Context,
	store *metaengine.Store,
	counterID id.StreamID,
) (CounterView, error) {
	deadline := time.Now().Add(projectionSettleDeadline)

	for {
		view, found, err := counterTotal(ctx, store, counterID)
		if err != nil {
			return CounterView{}, err
		}

		if found && view.Value == 10 {
			return view, nil
		}

		if time.Now().After(deadline) {
			return CounterView{}, convergenceError(view, found)
		}

		time.Sleep(projectionPollInterval)
	}
}

// convergenceError reports a total that never settled and names the seams.
func convergenceError(view CounterView, found bool) error {
	return fmt.Errorf(
		"%w: got %+v (found=%t); name the seam before touching margins: "+
			"(a) a non-idempotent fold (each event must rewrite its own row: see counterProjection), "+
			"(b) pin drift (engine pin predates the fix; cqrs-upgrade --strict), "+
			"(c) load (host saturated; re-run quiet)",
		errProjectionConvergence,
		view,
		found,
	)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	sys, err := buildSystem(ctx, "")
	if err != nil {
		return err
	}
	defer metaengine.DeferClose(sys)

	counterID := id.NewStreamID()

	view, err := runPipeline(ctx, sys, counterID)
	if err != nil {
		return err
	}

	fmt.Printf("Counter %s: value=%d (expected 10)\n", counterID, view.Value)

	// Swap in-memory → persistent by changing ONE EngineConfig line:
	//   system.EngineConfig{Driver: "sqlite", DSN: "counter.db"}
	// The domain code above doesn't change.

	return nil
}
