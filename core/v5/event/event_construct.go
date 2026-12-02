package event

import (
	"slices"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
)

// Clone returns a deep copy of the event. The returned event is fully independent —
// mutations to its payload or metadata will not affect the original.
func (e *ImmutableEvent) Clone() *ImmutableEvent {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	var clonedOpts *eventOptions

	if e.opts != nil {
		cloned := *e.opts
		clonedOpts = &cloned
	}

	return &ImmutableEvent{
		id:            e.id,
		eventType:     e.eventType,
		streamID:      e.streamID,
		streamType:    e.streamType,
		version:       e.version,
		schemaVersion: e.schemaVersion,
		encoding:      e.encoding,
		cause:         e.cause,
		payload:       slices.Clone(e.payload),
		metadata:      e.Metadata(),
		occurredAt:    e.occurredAt,
		opts:          clonedOpts,
	}
}

// NewEvent creates a new event with validation.
func NewEvent(
	eventType Type,
	streamID id.StreamID,
	streamType id.StreamType,
	version Version,
	payload []byte,
	opts ...Option,
) (*ImmutableEvent, error) {
	err := validateEventParams( // art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
		eventType,
		streamID,
		streamType,
		version,
		payload,
	)
	if err != nil {
		return nil, err
	}

	safePayload := slices.Clone(payload)

	return buildEvent(eventType, streamID, streamType, version, safePayload, opts), nil
}

// buildEvent constructs an ImmutableEvent from already-validated, already-copied fields.
func buildEvent(
	eventType Type,
	streamID id.StreamID,
	streamType id.StreamType,
	version Version,
	payload []byte,
	opts []Option,
) *ImmutableEvent {
	schemaV, _ := ParseSchemaVersion(1)

	evt := &ImmutableEvent{
		id:            id.NewEventID(),
		eventType:     eventType,
		streamID:      streamID,
		streamType:    streamType,
		version:       version,
		schemaVersion: schemaV,
		payload:       payload,
		metadata:      NewMetadata(),
	}

	for _, opt := range opts {
		opt(evt)
	}

	if evt.occurredAt.IsZero() {
		clk := defaultClock
		if evt.opts != nil && evt.opts.clock != nil {
			clk = evt.opts.clock
		}

		evt.occurredAt = clk()
	}

	return evt
}
