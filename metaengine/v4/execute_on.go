package metaengine

import (
	"context"
	"fmt"
	"sync"
)

// ExecuteQueryByNameOn runs the query registered under queryName on exactly the
// engine named engineName (a shadow or a primary), bypassing the planner's
// routing and the health driven reroute (ADR-0137). It exists for A/B reviews:
// an operator runs the SAME query on the planned engine and on a named shadow
// engine and diffs the answers, which only means something when neither read
// can silently move to a different engine.
//
// The read is a diagnostic read, so it is neither recorded as an engine health
// signal nor rerouted: a failing shadow must surface its own error to the
// reviewer instead of being routed around (the diff would then compare the
// planned engine with itself) or being counted toward a quarantine.
//
// It returns [ErrNoQueryForName] when no query is registered under queryName
// and [ErrUnknownEngine] when no engine is registered under engineName. The
// store's poison check still applies ([ErrPoisoned]).
func (s *Store) ExecuteQueryByNameOn(
	ctx context.Context,
	engineName string,
	queryName string,
	input any,
) (any, error) {
	release, err := s.acquireRead(ctx, "ExecuteQueryByNameOn")
	if err != nil {
		return nil, err
	}

	// Idempotent on purpose: executeQueryOn unlocks before it reports an
	// unknown engine, and this deferred unlock still runs afterwards.
	unlock := sync.OnceFunc(release)
	defer unlock()

	q, ok := s.queries[queryName]
	if !ok {
		return nil, fmt.Errorf("%w: %q", errNoQueryForName, queryName)
	}

	return s.executeQueryOn(ctx, unlock, engineName, q, input)
}

// ExecuteQueryOn is like [Store.ExecuteQueryByNameOn], but resolves the query
// from the input value's type exactly as [Store.ExecuteCtx] does, so an A/B
// review can replay an ordinary ExecuteCtx call against a named engine without
// first looking up the query's registration name.
//
// Being type dispatch, it inherits the ambiguity of ExecuteCtx: when several
// queries share one input type, the most recently registered query wins. Use
// ExecuteQueryByNameOn to address such a query by name.
//
// It returns [ErrNoQueryForInputType] when no query is registered for the
// input's type and [ErrUnknownEngine] when no engine is registered under
// engineName. The read is a diagnostic read (see ExecuteQueryByNameOn), and
// the store's poison check still applies ([ErrPoisoned]).
func (s *Store) ExecuteQueryOn(ctx context.Context, engineName string, input any) (any, error) {
	release, err := s.acquireRead(ctx, "ExecuteQueryOn")
	if err != nil {
		return nil, err
	}

	// Idempotent on purpose: executeQueryOn unlocks before it reports an
	// unknown engine, and this deferred unlock still runs afterwards.
	unlock := sync.OnceFunc(release)
	defer unlock()

	inputType := qualifiedTypeName(input)

	queryName, ok := s.byInputType[inputType]
	if !ok {
		return nil, fmt.Errorf("%w: %q", errNoQueryForInputType, inputType)
	}

	return s.executeQueryOn(ctx, unlock, engineName, s.queries[queryName], input)
}

// executeQueryOn is the shared tail of the execute-on entry points, so they
// cannot drift in how a read is pinned to one engine. It runs q (already
// resolved by the caller) on the engine named engineName through
// executeQueryInner and NOT through executeQuery: the latter reroutes around
// quarantined engines and feeds the health counters and the OnExecute hook,
// any of which would move or misread a diagnostic read.
//
// The caller holds the store read lock and has deferred unlock, which MUST be
// idempotent (hence sync.OnceFunc in the entry points): an unknown engine
// unlocks FIRST, because EngineNames takes the same read lock and a recursive
// RLock deadlocks as soon as a writer queues behind the outer one.
func (s *Store) executeQueryOn(
	ctx context.Context,
	unlock func(),
	engineName string,
	q queryMeta,
	input any,
) (any, error) {
	eng := s.engineByNameLocked(engineName)
	if eng == nil {
		unlock()

		return nil, fmt.Errorf("%w: %q (engines: %v)", ErrUnknownEngine, engineName, s.EngineNames())
	}

	if err := s.IsPoisoned(q.QueryName()); err != nil {
		return nil, err
	}

	return s.executeQueryInner(ctx, shadowQuery{queryMeta: q, eng: eng}, input)
}
