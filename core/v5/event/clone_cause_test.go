package event

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
	"github.com/larsartmann/go-cqrs-lite/core/v5/record"
)

// TestClone_PreservesCause pins that the first-class cause field survives
// Clone: a clone that silently loses it reports "no cause" to AsRecord.
func TestClone_PreservesCause(t *testing.T) {
	t.Parallel()

	cause := record.Cause{Kind: record.CauseCommand, ID: "01HK154EJG2GP2SR75DK1Q1TBH"}

	evt, err := NewEvent(
		"UserCreated",
		id.StreamIDFrom(idtestULID(t)),
		"User",
		1,
		[]byte("original"),
		WithCause(cause),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if evt.Cause() != cause {
		t.Fatalf("original Cause = %+v, want %+v", evt.Cause(), cause)
	}

	if cloned := evt.Clone(); cloned.Cause() != cause {
		t.Errorf("cloned Cause = %+v, want %+v", cloned.Cause(), cause)
	}
}

func idtestULID(t *testing.T) string {
	t.Helper()

	s, err := id.ParseStreamID("01HK1540X0841Y0A6BSX1VKR95")
	if err != nil {
		t.Fatalf("parse stream id: %v", err)
	}

	return s.Get()
}
