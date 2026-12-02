package event

import (
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
)

// art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
type builder struct {
	eventType  Type
	streamID   id.StreamID
	streamType id.StreamType
	version    Version
	payload    []byte
	opts       []Option
}

// testStreamType and testStreamVersion are the fixed identity every test
// builder uses — the varying axes are event type and stream ID.
const (
	testStreamType    = id.StreamType("TestStream")
	testStreamVersion = Version(1)
)

func newBuilder(eventType Type, streamID id.StreamID) *builder {
	return &builder{
		eventType:  eventType,
		streamID:   streamID,
		streamType: testStreamType,
		version:    testStreamVersion,
		payload:    nil,
		opts:       nil,
	}
}

func (b *builder) WithPayload(payload []byte) *builder {
	b.payload = slices.Clone(
		payload,
	) // art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26

	return b
}

func (b *builder) WithOptions(opts ...Option) *builder {
	b.opts = append(b.opts, opts...)

	return b
}

func (b *builder) WithCorrelationID(correlationID id.CorrelationID) *builder {
	b.opts = append(b.opts, WithCorrelationID(correlationID))

	return b
}

func (b *builder) WithCausationID(causationID id.CausationID) *builder {
	b.opts = append(b.opts, WithCausationID(causationID))

	return b
}

func (b *builder) WithUserID(userID id.UserID) *builder {
	b.opts = append(b.opts, WithUserID(userID))

	return b
}

func (b *builder) Build() (*ImmutableEvent, error) {
	err := validateEventParams(
		b.eventType,
		b.streamID,
		b.streamType,
		b.version,
		b.payload,
	)
	if err != nil {
		return nil, errorfamily.WrapCorruption(
			err,
			"event.build_failed",
			"build event "+string(b.eventType),
		)
	}

	return buildEvent(
		b.eventType,
		b.streamID,
		b.streamType,
		b.version,
		b.payload,
		b.opts,
	), nil
}
