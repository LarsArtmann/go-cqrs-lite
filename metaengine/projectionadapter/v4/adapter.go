package projectionadapter

import (
	"context"
	"fmt"
	"log/slog"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
	"github.com/larsartmann/go-cqrs-lite/projection/v4"
)

// PayloadDecoder converts an event type + raw payload into a typed value
// that the metaengine fold handlers expect. The consumer provides this
// because only they know the concrete types of their events.
//
// If nil, the adapter hands the raw payload to Store.ApplyEncodedRecord, which
// detects the payload codec (JSON or CBOR) and decodes it per fold sample. That
// zero-config path is correct for every fold; a consumer-supplied decoder is
// only needed when the fold types cannot be derived from the sample.
//
// PayloadDecoder is sufficient for Counter and Set queries that don't need
// the entity ID. For Map ADT queries (where the entity ID is the projection
// key), use EventDecoder via WithEventDecoder instead — it is the recommended
// decoder for all query types because it provides full event context.
type PayloadDecoder func(eventType string, payload []byte) (any, error)

// EventDecoder converts a full event into a typed value that the metaengine
// fold handlers expect. Unlike PayloadDecoder, it has access to the event's
// StreamID, metadata, and version — needed for Map ADT queries where the
// entity ID (stream ID) is the projection key.
//
// This is the RECOMMENDED decoder for all metaengine queries. Use it via
// WithEventDecoder. When set, it takes precedence over the PayloadDecoder
// passed to New.
type EventDecoder func(evt event.Event) (any, error)

// AdapterOption tunes an Adapter at construction time.
type AdapterOption func(*Adapter)

// WithEventDecoder sets an EventDecoder on the Adapter. When set, the adapter
// uses it instead of the PayloadDecoder, giving fold handlers access to the
// full event (StreamID, metadata, version). This is required for Map ADT
// queries that key on the entity ID.
//
//	adapter := projectionadapter.New("tasks", store, nil,
//		projectionadapter.WithEventDecoder(myDecoder))
func WithEventDecoder(dec EventDecoder) AdapterOption {
	return func(a *Adapter) { a.eventDecoder = dec }
}

// WithLogger sets the structured logger used by [Adapter.Reset] to report a
// partial reset (an engine that could not be bulk-cleared). Default:
// slog.Default().
func WithLogger(l *slog.Logger) AdapterOption {
	return func(a *Adapter) { a.logger = l }
}

// Adapter wraps a [metaengine.Store] as a [projection.Projection], so a
// metaengine Store can be registered with [projectionhost.Host] and process
// events through the standard projection lifecycle (checkpoint, retry, DLQ).
//
// The adapter decodes each event's payload via the configured PayloadDecoder
// or EventDecoder. With neither configured it hands the raw bytes to
// Store.ApplyEncodedRecord, which detects the codec (JSON or CBOR) and decodes
// per fold sample — no map[string]any intermediate, which typed folds cannot
// consume.
//
// This package is intentionally separate from the core metaengine package
// to keep the core free of event/ and projection/ imports.
type Adapter struct {
	store        *metaengine.Store
	name         string
	decoder      PayloadDecoder
	eventDecoder EventDecoder
	types        []event.Type
	logger       *slog.Logger
}

// New creates a projection.Projection backed by a metaengine Store.
// The event types are derived from the store's planned queries — every
// event type that any query listens to is included.
//
// Pass WithEventDecoder as an option when fold handlers need the full event
// (e.g. Map ADT queries keyed by stream ID).
func New(
	name string,
	store *metaengine.Store,
	decoder PayloadDecoder,
	opts ...AdapterOption,
) *Adapter {
	rawTypes := store.EventTypes()

	types := make([]event.Type, len(rawTypes))
	for i, t := range rawTypes {
		types[i] = event.Type(t)
	}

	adapter := &Adapter{
		store:   store,
		name:    name,
		decoder: decoder,
		types:   types,
		logger:  slog.Default(),
	}

	for _, opt := range opts {
		opt(adapter)
	}

	return adapter
}

// Name implements projection.Projection.
func (a *Adapter) Name() string { return a.name }

// EventTypes implements projection.Projection.
func (a *Adapter) EventTypes() []event.Type { return a.types }

// Handle implements projection.Projection.
func (a *Adapter) Handle(ctx context.Context, evt event.Event) error {
	eventType := string(evt.Type())

	if span := cqrsotel.SpanFromContext(ctx); span.IsRecording() {
		span.SetAttributes(
			cqrsotel.AttrString("projectionadapter.event_type", eventType),
			cqrsotel.AttrString("projectionadapter.stream_id", evt.StreamID().String()),
			cqrsotel.AttrString("projectionadapter.stream_type", string(evt.StreamType())),
			cqrsotel.AttrInt64("projectionadapter.version", int64(evt.Version())),
		)
	}

	input, err := a.inputFor(evt)
	if err != nil {
		return err
	}

	if a.eventDecoder == nil && a.decoder == nil {
		// No decoder configured: the store decodes the raw bytes itself.
		rawPayload, ok := input.Payload.([]byte)
		if !ok {
			return errorfamily.NewCorruption(
				"metaengine.projectionadapter.raw_payload_not_bytes",
				"projectionadapter: raw payload for "+eventType+" is not []byte",
			)
		}

		if applyErr := a.store.ApplyEncodedRecord(
			ctx, input.Record, rawPayload,
		); applyErr != nil {
			return fmt.Errorf("projectionadapter: apply %s: %w", input.Type, applyErr)
		}

		return nil
	}

	if err := a.store.ApplyRecord(ctx, input.Record, input.Payload); err != nil {
		return fmt.Errorf("projectionadapter: apply %s: %w", input.Type, err)
	}

	return nil
}

// inputFor is the one place a journal event becomes a store input; Handle and
// the shadow replay share it so a shadow can never decode differently from
// the primary.
func (a *Adapter) inputFor(evt event.Event) (metaengine.EventInput, error) {
	eventType := string(evt.Type())
	payload := evt.Payload()

	var decoded any

	var err error

	switch {
	// EventDecoder takes precedence; it has full event context (StreamID, etc.).
	case a.eventDecoder != nil:
		decoded, err = a.eventDecoder(evt)
	case a.decoder != nil:
		decoded, err = a.decoder(eventType, payload)
	default:
		// No decoder configured: Payload keeps the raw bytes and the store
		// decodes them itself through ApplyEncodedRecord. It detects JSON
		// vs CBOR and decodes per fold sample, which is the only shape a
		// typed fold can consume. A decode failure surfaces as a
		// Corruption-family error (see ApplyEncodedRecord).
		return metaengine.EventInput{
			Type:    eventType,
			Payload: payload,
			Record:  event.AsRecord(evt),
		}, nil
	}

	if err != nil {
		// A payload that cannot decode is deterministic; retrying cannot
		// fix the stored bytes; so it classifies as Corruption: hosts with
		// a DeadLetterStore quarantine it (ADR-0043 poison-message capture)
		// instead of crash-looping the worker on an unclassifiable error.
		return metaengine.EventInput{}, errorfamily.WrapCorruption(err,
			"projectionadapter.decode_payload",
			"projectionadapter: decode payload for "+eventType)
	}

	return metaengine.EventInput{
		Type:    eventType,
		Payload: decoded,
		Record:  event.AsRecord(evt),
	}, nil
}

// Compile-time assertion that Adapter implements projection.Projection.
var _ projection.Projection = (*Adapter)(nil)

// NewWithDecoder creates an Adapter using a TypeDecoder — the recommended
// constructor for all consumers. It replaces the boilerplate pattern of
// passing nil to New and overriding with WithEventDecoder:
//
// Before:
//
//	dec := buildDecoderManually() // 77-line switch/case function
//	adapter := projectionadapter.New("tasks", store, nil,
//	    projectionadapter.WithEventDecoder(dec))
//
// After:
//
//	dec := projectionadapter.NewTypeDecoder().
//	    On(evtTaskCreated, TaskCreatedPayload{}).
//	    On(evtTaskDeleted, TaskDeletedPayload{})
//	adapter := projectionadapter.NewWithDecoder("tasks", store, dec)
func NewWithDecoder(
	name string,
	store *metaengine.Store,
	decoder *TypeDecoder,
	opts ...AdapterOption,
) *Adapter {
	a := New(name, store, nil, opts...)
	a.eventDecoder = decoder.Decode

	return a
}

// RegisterWithHost is a convenience that creates an Adapter and registers it
// with a projectionhost.Host in one call. This is the one-liner for wiring
// a metaengine Store into the CQRS event sourcing lifecycle:
//
//	host, _ := projectionhost.New(journal, cpStore)
//	projectionadapter.RegisterWithHost(host, "users", store, decoder)
//	go host.Start(ctx)
//
// The event types are auto-derived from the store's planned queries.
func RegisterWithHost(
	host interface {
		Register(p projection.Projection) error
	},
	name string,
	store *metaengine.Store,
	decoder PayloadDecoder,
) error {
	adapter := New(name, store, decoder)

	if err := host.Register(adapter); err != nil {
		return fmt.Errorf("projectionadapter.RegisterWithHost: %w", err)
	}

	return nil
}
