package id_test

import (
	"errors"
	"testing"
	"unicode/utf8"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
)

// TestParse_RejectsInvalidUTF8 pins the v4 parity of the parsers: a value
// v5 accepts must never fail when v4 code reads it back.
func TestParse_RejectsInvalidUTF8(t *testing.T) {
	t.Parallel()

	const bad = "\xff\xfe"

	if _, err := id.ParseStreamID(bad); !isRejection(err, "id.parse_stream_not_utf8") {
		t.Errorf("ParseStreamID(invalid UTF-8): err = %v, want id.parse_stream_not_utf8", err)
	}

	if _, err := id.ParseStreamType(bad); !isRejection(err, "id.stream_type_not_utf8") {
		t.Errorf("ParseStreamType(invalid UTF-8): err = %v, want id.stream_type_not_utf8", err)
	}

	if !utf8.ValidString(bad) && !id.StreamIDFrom(stringer(bad)).IsZero() {
		t.Errorf("StreamIDFrom(invalid UTF-8): got %q, want the zero StreamID", id.StreamIDFrom(stringer(bad)).Get())
	}
}

func isRejection(err error, code string) bool {
	var coded interface{ Code() string }

	return errors.As(err, &coded) && coded.Code() == code &&
		errorfamily.Classify(err) == errorfamily.Rejection
}

type stringer string

func (s stringer) String() string { return string(s) }
