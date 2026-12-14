package metaengine

import (
	"context"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// engineNameCall is one store method call that addresses an engine by name.
type engineNameCall struct {
	name string
	call func() error
}

// shadowEntryPoints lists the shadow catch-up entry points of the store, each called for the ghost engine.
func shadowEntryPoints(store *Store, ctx context.Context) []engineNameCall {
	atHead := func() (string, bool, error) { return shadowRecordID(1), true, nil }

	return []engineNameCall{
		{name: "BeginShadowCatchUp", call: func() error { return store.BeginShadowCatchUp(ctx, "ghost") }},
		{name: "ReplayShadow", call: func() error {
			_, err := store.ReplayShadow(ctx, "ghost", shadowJournal(1, 1))

			return err
		}},
		{name: "ResumeShadow", call: func() error {
			return store.ResumeShadow(ctx, "ghost", shadowRecordID(1))
		}},
		{name: "ResumeShadowWhenCaughtUp", call: func() error {
			_, err := store.ResumeShadowWhenCaughtUp(ctx, "ghost", atHead)

			return err
		}},
		{name: "ShadowProgress", call: func() error {
			_, err := store.ShadowProgress(ctx, "ghost")

			return err
		}},
	}
}

// unknownEngineReads lists the execute-on reads of the store, each called for the no-such-engine engine.
func unknownEngineReads(store *Store, ctx context.Context) []engineNameCall {
	input := roleFindItem{ID: "item-1"}

	return []engineNameCall{
		{name: "ExecuteQueryByNameOn", call: func() error {
			_, err := store.ExecuteQueryByNameOn(ctx, "no-such-engine", "role_items", input)

			return err
		}},
		{name: "ExecuteQueryOn", call: func() error {
			_, err := store.ExecuteQueryOn(ctx, "no-such-engine", input)

			return err
		}},
	}
}

func TestShadowCatchUp_UnknownName_ErrShadowUnknownOnEveryEntryPoint(t *testing.T) {
	t.Parallel()

	store, _ := arrangeCaughtUpMirror(t)

	for _, entry := range shadowEntryPoints(store, context.Background()) {
		t.Run(entry.name, func(t *testing.T) {
			t.Parallel()

			err := entry.call()
			assertShadowError(t, err, ErrShadowUnknown, "metaengine.shadow_unknown", errorfamily.Rejection)

			if !strings.Contains(err.Error(), `"ghost"`) {
				t.Fatalf("error = %q, want it to name the unknown engine", err)
			}
		})
	}
}

func TestExecuteQueryOn_UnknownEngine_ErrUnknownEngine(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAddMirror(t, store)

	for _, read := range unknownEngineReads(store, context.Background()) {
		t.Run(read.name, func(t *testing.T) {
			t.Parallel()

			err := read.call()
			assertShadowError(t, err, ErrUnknownEngine, "metaengine.unknown_engine", errorfamily.Rejection)

			if !strings.Contains(err.Error(), `"no-such-engine" (engines: [memory mirror])`) {
				t.Fatalf("error = %q, want it to name the engine and list the registered ones", err)
			}
		})
	}
}
