package id

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	cbid "github.com/larsartmann/go-branded-id"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/oklog/ulid/v2"
)

// StreamMarker is a phantom type for branding StreamIDs.
// Export it so domain packages can create domain-specific IDs interoperable with StreamID.
type StreamMarker struct{}

func (StreamMarker) Name() string { return "StreamMarker" }

// StreamID is a strongly-typed identifier for an event stream.
//
// # Why string-backed, not ULID-backed
//
// All other branded IDs (EventID, UserID, CommandID, etc.) are backed by
// ulid.ULID via Of[T]. StreamID is the exception: it is backed by plain
// string. This is a deliberate design decision, not an oversight.
//
// Stream IDs have a richer lifecycle than other IDs:
//
//   - NewStreamID() generates a ULID — the common case for new streams.
//   - DeriveStreamID() creates a deterministic SHA-256 hash — for stable
//     IDs in idempotent workflows (e.g., "lock:user1:resource2").
//   - StreamIDFrom() accepts any Stringer — for consumer-side branded IDs.
//   - ParseStreamID() accepts any non-empty valid-UTF-8 string — for legacy
//     data, migration imports, and domain-specific naming schemes.
//
// Forcing ULID-backing would break DeriveStreamID (SHA-256 hashes are not
// ULIDs) and prevent consumers from using meaningful domain identifiers.
//
// # When you need ULID guarantees
//
// Use ParseStreamIDStrict to validate that a StreamID IS a ULID.
// Use StreamTimestamp to extract the embedded timestamp.
// Use IsStreamIDULID to check at runtime.
//
// String comparison of ULID-formatted StreamIDs preserves chronological
// order (Crockford base32 is designed for this), so standard sorting works
// correctly for ULID-generated IDs.
//
// KEYING: String() renders the display form "StreamMarker:<value>" (the
// marker implements Name()); use Get() for map keys, storage rows, and every
// persisted boundary. See the package doc section "Keys and persistence".
type StreamID = cbid.ID[StreamMarker, string]

// NewStreamID generates a new StreamID backed by a ULID string.
// The ID is chronologically sortable and embeds a timestamp (via StreamTimestamp).
func NewStreamID() StreamID {
	ulidStr := newULID().String()

	return cbid.NewID[StreamMarker](ulidStr)
}

// ParseStreamID converts a string to a StreamID.
// Accepts any non-empty valid-UTF-8 string — not limited to ULID format.
// This supports ULID-based IDs, SHA-256 derived IDs, and domain-specific IDs.
// Invalid UTF-8 is rejected: json/v2 refuses to marshal it, so admitting it
// here would only move the failure to a later, harder-to-diagnose marshal.
//
// A leading brand prefix from String() ("StreamMarker:...") is stripped, so
// the round-trip law holds: ParseStreamID(id.String()) == id. String() is a
// display form; the underlying value (and MarshalText wire form) is bare.
//
// For ULID validation, use ParseStreamIDStrict.
func ParseStreamID(s string) (StreamID, error) {
	s = strings.TrimPrefix(s, StreamMarker{}.Name()+":")

	if s == "" {
		var zero StreamID

		return zero, errorfamily.Wrapf(
			ErrEmptyString,
			errorfamily.Rejection,
			"id.parse_stream_empty",
			"cannot parse empty string as StreamID",
		)
	}

	if !utf8.ValidString(s) {
		var zero StreamID

		return zero, errorfamily.NewRejection(
			"id.parse_stream_not_utf8",
			"cannot parse invalid UTF-8 string as StreamID",
		)
	}

	return cbid.NewID[StreamMarker](s), nil
}

// ParseStreamIDStrict converts a ULID string to a StreamID, validating
// that the string is a well-formed ULID.
//
// Use this when you need ULID guarantees: chronological sortability, timestamp
// extraction (via StreamTimestamp), or interop with ULID-backed ID types.
//
// For a lenient parse that accepts any non-empty string, use ParseStreamID.
func ParseStreamIDStrict(s string) (StreamID, error) {
	s = strings.TrimPrefix(s, StreamMarker{}.Name()+":")

	if s == "" {
		var zero StreamID

		return zero, errorfamily.Wrapf(
			ErrEmptyString,
			errorfamily.Rejection,
			"id.parse_stream_strict_empty",
			"cannot parse empty string as StreamID",
		)
	}

	ulidVal, err := ulid.Parse(s)
	if err != nil {
		var zero StreamID

		return zero, errorfamily.Wrapf(
			err,
			errorfamily.Rejection,
			"id.parse_stream_strict_not_ulid",
			"StreamID %q is not a valid ULID",
			s,
		)
	}

	return cbid.NewID[StreamMarker](ulidVal.String()), nil
}

// IsStreamIDULID reports whether the StreamID is a valid ULID.
// Returns false for SHA-256 derived IDs, domain-specific IDs, and empty IDs.
func IsStreamIDULID(id StreamID) bool {
	_, err := ulid.Parse(id.Get())

	return err == nil
}

// StreamTimestamp extracts the embedded timestamp from a ULID-formatted
// StreamID. Returns an error if the ID is not a valid ULID (e.g., a
// SHA-256 derived ID or a domain-specific string).
//
// For a predicate check, use IsStreamIDULID.
func StreamTimestamp(streamID StreamID) (time.Time, error) {
	ulidVal, err := ulid.Parse(streamID.Get())
	if err != nil {
		return time.Time{}, errorfamily.Wrapf(
			err,
			errorfamily.Rejection,
			"id.stream_timestamp_not_ulid",
			"StreamID %q is not a valid ULID, cannot extract timestamp",
			streamID.Get(),
		)
	}

	return ulid.Time(ulidVal.Time()), nil
}

// DeriveStreamID creates a deterministic StreamID from a namespace and
// one or more key strings using SHA-256. Same inputs always produce the same ID.
// Useful for stable IDs in idempotent workflows (e.g., "lock:" + userID + ":" + resourceID).
//
// Inputs containing a NUL byte are hashed under an unambiguous
// length-prefixed encoding with SHA-512/256; every other input is unchanged.
//
// The resulting ID is NOT a ULID — IsStreamIDULID returns false, and
// StreamTimestamp returns an error.
func DeriveStreamID(namespace string, keys ...string) StreamID {
	return cbid.NewID[StreamMarker](hex.EncodeToString(hashNamespacedKeys(namespace, keys...)))
}

// StreamIDFrom creates a StreamID from any fmt.Stringer.
// Useful for interop with consumer-side branded IDs that implement String().
// A leading brand prefix from String() is stripped (ParseStreamID semantics),
// so the raw value stays bare regardless of the source's display form.
//
// Zero-ID contract: if s is nil (the untyped nil literal), or s.String()
// is empty or invalid UTF-8, the returned StreamID is the zero value (empty
// backing) and the parse error is discarded — constructor ergonomics over
// loudness. A typed-nil Stringer still panics inside String(), same as fmt.
// Converting UNTRUSTED Stringers? Call ParseStreamID(s.String()) directly
// and surface its error instead. Zero StreamIDs are rejected downstream by
// StreamRef.Validate() (code id.nil_stream_id) and checkable with
// StreamID.IsZero().
func StreamIDFrom(s fmt.Stringer) StreamID {
	if s == nil {
		var zero StreamID

		return zero
	}

	id, _ := ParseStreamID(s.String())

	return id
}
