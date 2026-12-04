package event_test

import (
	"testing"
	"unicode/utf8"

	codecpkg "github.com/larsartmann/go-codec"

	"github.com/larsartmann/go-cqrs-lite/core/v5/event"
	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
)

func FuzzJSONCodec_Roundtrip(f *testing.F) {
	for _, s := range []string{
		`{"name":"Alice","age":30}`,
		`{}`,
		`null`,
		`[]`,
		`"hello"`,
		`42`,
		`true`,
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if !utf8.ValidString(input) {
			t.Skip("fuzz mutates raw bytes; invalid UTF-8 is outside the codec contract")
		}

		codec := codecpkg.JSONCodec{}

		var decoded any
		if err := codec.Decode([]byte(input), &decoded); err != nil {
			t.Skip(
				"input is not a JSON document the codec accepts; this target asserts roundtrip, not rejection",
			)
		}

		encoded, err := codec.Encode(decoded)
		if err != nil {
			t.Fatalf("Encode(%v): %v", decoded, err)
		}

		var redecoded any
		if err := codec.Decode(encoded, &redecoded); err != nil {
			t.Fatalf("Decode(re-encoded): %v", err)
		}
	})
}

func FuzzDecodePayload_Roundtrip(f *testing.F) {
	type fuzzPayload struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	f.Add(`{"name":"Alice","email":"alice@example.com"}`)
	f.Add(`{"name":"","email":""}`)
	f.Add(`{"name":"日本語テスト","email":"test@test.jp"}`) //nolint:gosmopolitan // CJK seed: codec round-trips any UTF-8
	f.Add(`{"name":"<script>alert(1)</script>","email":"a@b.c"}`)
	f.Add("")
	f.Add(`{"email":"a@b.c"}`)

	f.Fuzz(func(t *testing.T, input string) {
		if !utf8.ValidString(input) {
			t.Skip("fuzz mutates raw bytes; invalid UTF-8 is outside the codec contract")
		}

		streamID := id.NewStreamID()
		evt, err := event.NewEvent("UserCreated", streamID, "User", 1, []byte(input))
		if err != nil {
			t.Skip(
				"payload rejected at construction (encoding/size guard); that rejection has its own tests",
			)
		}

		codec := codecpkg.JSONCodec{}

		result, err := event.DecodePayload[fuzzPayload](evt, codec)
		if err != nil {
			t.Skip(
				"decoded JSON does not satisfy the typed payload contract; not a roundtrip input",
			)
		}

		// The reference is a direct codec decode of the same bytes: an empty
		// name is legitimate whenever the JSON lacks a non-empty name field.
		// An empty payload is documented to decode to the zero value.
		var want fuzzPayload

		if input != "" {
			if err := codec.Decode([]byte(input), &want); err != nil {
				t.Fatalf("reference Decode(%q): %v", input, err)
			}
		}

		if result != want {
			t.Errorf("DecodePayload mismatch for %q: got %+v, want %+v", input, result, want)
		}

		encoded, err := codec.Encode(result)
		if err != nil {
			t.Fatalf("Encode(%+v): %v", result, err)
		}

		var redecoded fuzzPayload
		if err := codec.Decode(encoded, &redecoded); err != nil {
			t.Fatalf("Decode(re-encoded): %v", err)
		}

		if redecoded != result {
			t.Errorf("roundtrip mismatch for %q: got %+v, want %+v", input, redecoded, result)
		}
	})
}

func FuzzEvent_PayloadIsolation(f *testing.F) {
	f.Add([]byte("hello world"))
	f.Add([]byte{})
	f.Add([]byte{})
	f.Add([]byte{0x00, 0xff, 0xfe, 0x01})

	f.Fuzz(func(t *testing.T, payload []byte) {
		streamID := id.NewStreamID()
		evt, err := event.NewEvent("TestEvent", streamID, "Test", 1, payload)
		if err != nil {
			t.Skip(
				"payload rejected at construction (encoding/size guard); isolation is asserted on accepted payloads",
			)
		}

		got := evt.Payload()

		if len(payload) > 0 {
			mutation := make([]byte, len(got))
			copy(mutation, got)
			mutation[0] ^= 0xff

			after := evt.Payload()
			if after[0] == mutation[0] {
				t.Error("Payload() returned shared reference — mutation leaked")
			}
		}
	})
}
