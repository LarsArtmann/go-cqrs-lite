package metaengine

import (
	"context"
	"slices"
	"testing"
	"time"
)

// sharedMetricsRecorder captures MetricsRecorder calls into a slice the
// test also appends previous-hook calls to, so firing order is observable.
type sharedMetricsRecorder struct {
	events *[]string
}

func (s *sharedMetricsRecorder) RecordApply(collection, eventType string, _ FoldKind, _ time.Duration, _ error) {
	*s.events = append(*s.events, "recapply:"+collection+":"+eventType)
}

func (s *sharedMetricsRecorder) RecordExecute(collection string, _ ReadPattern, _ time.Duration, _ int, _ error) {
	*s.events = append(*s.events, "recexec:"+collection)
}

// WithMetrics must merge with the store's existing hooks instead of
// replacing them: a previously configured OnFold/OnExecute/OnQuarantined
// keep firing (previous hooks before the recorder), and a real Apply and
// Execute still reach the recorder.
func TestWithMetrics_MergesWithPreviousHooks(t *testing.T) {
	t.Parallel()

	store, _, _ := healthTestStore(t)

	var calls []string

	WithHooks(store, Hooks{
		OnQuarantined: func(engine string, _ int, _ string) {
			calls = append(calls, "quarantined:"+engine)
		},
		OnFold: func(collection, eventType string, _ FoldKind, _ time.Duration, _ error) {
			calls = append(calls, "prevfold:"+collection+":"+eventType)
		},
		OnExecute: func(collection string, _ ReadPattern, _ time.Duration, _ error) {
			calls = append(calls, "prevexec:"+collection)
		},
	})

	WithMetrics(store, &sharedMetricsRecorder{events: &calls})

	ctx := context.Background()

	if err := store.Apply(ctx, "roleItemCreated", roleItemCreated{ID: "i1", Name: "n1"}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Execute(roleFindItem{ID: "i1"}); err != nil {
		t.Fatal(err)
	}

	// Health hooks have no dispatch site in a healthy run; fire the merged
	// set directly to prove the previous hook survived WithMetrics.
	store.CurrentHooks().OnQuarantined("primary", 3, "down")

	for _, want := range []string{
		"prevfold:role_items:roleItemCreated",
		"prevexec:role_items",
		"quarantined:primary",
		"recapply:role_items:roleItemCreated",
		"recexec:role_items",
	} {
		if !slices.Contains(calls, want) {
			t.Fatalf("hook call %q missing from %v", want, calls)
		}
	}

	// The previous OnFold runs before the recorder's on the same event.
	if slices.Index(calls, "prevfold:role_items:roleItemCreated") >
		slices.Index(calls, "recapply:role_items:roleItemCreated") {
		t.Fatalf("previous OnFold must fire before the recorder, got %v", calls)
	}
}

// A previous SlowQueryThreshold survives WithMetrics' merge.
func TestWithMetrics_KeepsPreviousSlowQueryThreshold(t *testing.T) {
	t.Parallel()

	store, _, _ := healthTestStore(t)

	WithHooks(store, Hooks{SlowQueryThreshold: 50 * time.Millisecond})

	var calls []string
	WithMetrics(store, &sharedMetricsRecorder{events: &calls})

	if h := store.CurrentHooks(); h.SlowQueryThreshold != 50*time.Millisecond {
		t.Fatalf("SlowQueryThreshold after WithMetrics = %v, want 50ms", h.SlowQueryThreshold)
	}
}
