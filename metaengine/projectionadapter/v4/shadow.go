package projectionadapter

import (
	"context"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// shadowReplayer is the metaengine catch-up surface this package needs; it is
// deliberately private because this module must build against the released
// metaengine train and therefore cannot name an unreleased method. At run
// time the linked metaengine satisfies it (its Store has ReplayShadow); an
// older metaengine does not, and [Adapter.ReplayShadow] then answers
// [ErrShadowReplayUnsupported] instead of failing to compile.
type shadowReplayer interface {
	ReplayShadow(ctx context.Context, name string, events []metaengine.EventInput) (int, error)
}

// ErrShadowReplayUnsupported is returned by [Adapter.ReplayShadow] when the
// linked metaengine cannot replay into a shadow engine. Consumers match it
// with errors.Is to pick a fallback (for example a full re-projection)
// instead of treating the shadow as broken.
var ErrShadowReplayUnsupported error = errorfamily.NewRejection(
	"projectionadapter.shadow_replay_unsupported",
	"the linked metaengine cannot replay into a shadow engine",
)

// ReplayShadow replays journal events into EXACTLY one shadow engine (Backup
// or Migration role) of the adapter's store through the SAME decode path
// [Adapter.Handle] uses ([Adapter.inputFor]), so a shadow can never decode an
// event differently from the primary. The shadow must be catching up
// (Store.BeginShadowCatchUp); the store refuses a live shadow, because
// replaying beside a running applier would apply events twice and out of
// order.
//
// It returns how many events the shadow applied, so a caller that resumes
// after a failure advances its journal cursor by exactly that count. An empty
// slice applies nothing and returns (0, nil).
//
// Errors: [ErrShadowReplayUnsupported] when the linked metaengine cannot
// replay into a shadow engine; the decode error unchanged (Corruption
// classified) when an event cannot be decoded; a store error wrapped as
// "projectionadapter: replay into shadow %q: ...".
func (a *Adapter) ReplayShadow(ctx context.Context, engineName string, evts []event.Event) (int, error) {
	// The conversion to any is REQUIRED: a.store is the concrete
	// *metaengine.Store, and a direct assertion to shadowReplayer would be a
	// compile time error against the published metaengine, whose Store has
	// no ReplayShadow method yet.
	replayer, ok := any(a.store).(shadowReplayer)
	if !ok {
		return 0, ErrShadowReplayUnsupported
	}

	if len(evts) == 0 {
		return 0, nil
	}

	inputs := make([]metaengine.EventInput, 0, len(evts))
	for _, evt := range evts {
		in, decodeErr := a.inputFor(evt)
		if decodeErr != nil {
			return 0, decodeErr
		}

		inputs = append(inputs, in)
	}

	applied, replayErr := replayer.ReplayShadow(ctx, engineName, inputs)
	if replayErr != nil {
		return applied, fmt.Errorf("projectionadapter: replay into shadow %q: %w", engineName, replayErr)
	}

	return applied, nil
}
