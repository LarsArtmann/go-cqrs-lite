package projectionadapter_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-codec"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
)

func TestTypeDecoder_RegisterPlain_EmptyAndInvalid(t *testing.T) {
	t.Parallel()
	decoder := projectionadapter.NewTypeDecoder(projectionadapter.RegisterPlain(event.Type("item.plain"), assignedPayload{}))
	for _, tc := range []struct {
		name string
		payload []byte
		invalid bool
	}{
		{name: "empty", payload: []byte{}},
		{name: "invalid", payload: []byte("not json"), invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evt, err := event.NewEvent(event.Type("item.plain"), id.NewStreamID(), "Item", event.Version(1), tc.payload)
			if err != nil {
				t.Fatal(err)
			}
			got, err := decoder.Decode(evt)
			if tc.invalid {
				if err == nil || !strings.Contains(err.Error(), "projectionadapter: decode item.plain:") {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if err != nil || got != (assignedPayload{}) {
				t.Fatalf("got = %#v, error = %v", got, err)
			}
		})
	}
}

func TestTypeDecoder_RegisterPlain_Codecs(t *testing.T) {
	t.Parallel()
	decoder := projectionadapter.NewTypeDecoder(projectionadapter.RegisterPlain(event.Type("item.plain"), assignedPayload{}))
	for _, tc := range []struct {
		name string
		codec codec.Codec
		encoding codec.Encoding
	}{
		{name: "json", codec: codec.JSONCodec{}, encoding: codec.EncodingJSON},
		{name: "cbor", codec: codec.CBORCodec{}, encoding: codec.EncodingCBOR},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := tc.codec.Encode(assignedPayload{Assignee: "Ada"})
			if err != nil {
				t.Fatal(err)
			}
			evt, err := event.NewEvent(event.Type("item.plain"), id.NewStreamID(), "Item", 1, payload, event.WithEncoding(tc.encoding))
			if err != nil {
				t.Fatal(err)
			}
			got, err := decoder.Decode(evt)
			if err != nil || got != (assignedPayload{Assignee: "Ada"}) {
				t.Fatalf("got = %#v, error = %v", got, err)
			}
		})
	}
}

func TestTypeDecoder_RegisterPlain_MixedRegistrations(t *testing.T) {
	t.Parallel()
	decoder := projectionadapter.NewTypeDecoder(
		projectionadapter.Register(event.Type("item.created"), createdPayload{}),
		projectionadapter.RegisterPlain(event.Type("item.assigned"), assignedPayload{}),
	)
	wrappedEvent := makeTypedEvent(t, "item.created", createdPayload{Title: "created"})
	wrapped, err := decoder.Decode(wrappedEvent)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := wrapped.(projectionadapter.EventWithID[createdPayload]); !ok || got.ID != wrappedEvent.StreamID().Get() || got.Payload.Title != "created" {
		t.Fatalf("wrapped = %#v", wrapped)
	}
	plain, err := decoder.Decode(makeTypedEvent(t, "item.assigned", assignedPayload{Assignee: "Ada"}))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := plain.(assignedPayload); !ok || got.Assignee != "Ada" {
		t.Fatalf("plain = %#v", plain)
	}
}
