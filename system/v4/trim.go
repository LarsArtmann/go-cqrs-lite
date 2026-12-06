package system

import (
	"context"
	"errors"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// ErrTrimUnavailable names the missing-capability class: the backend behind
// the configured event store, or behind one of the two audit logs, implements
// neither (or not the requested one) of the metaengine trim capabilities.
// nil-surface facts, not miswires: the System simply was not built over an
// erasable journal.
var ErrTrimUnavailable error = errorfamily.NewRejection(
	"system.trim_unavailable",
	"system: journal trimming is not available on the configured event store",
)

// snapshotsCollection is the system's snapshot namespace on the engine's
// snapshot table — the same name buildSnapshotStore wires (roles.go) and
// TrimStream/TrimJournalBefore co-trim against.
const snapshotsCollection = "snapshots"

// trimBackend resolves the stream-log backend and its journal collection from
// the wired event store. Both trim surfaces are maintenance-only: they read
// the immutable adapter wiring (set once in New), so no System lock is taken.
func (s *System) trimBackend() (metaengine.StreamLogBackend, string, error) {
	ad, ok := trimAdapter(s.eventStore)
	if !ok {
		return nil, "", errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: event store %T is not the engine adapter",
			s.eventStore,
		)
	}

	return ad.Backend, ad.Collection, nil
}

// trimUnwrapDepth bounds the unwrap walk so a wrapper cycle cannot spin it.
const trimUnwrapDepth = 8

// trimAdapter walks the store's wrapper chain (schema decoration, cache
// tier, any later DecorateStore layer) to the engine adapter. Walking is
// preferred over caching the adapter beside the store because a later
// decorator would bypass a stale field, whereas Unwrap always leads to it.
func trimAdapter(store event.Store) (*EventAdapter, bool) {
	for range trimUnwrapDepth {
		if ad, ok := store.(*EventAdapter); ok {
			return ad, true
		}

		wrapper, ok := store.(interface{ Unwrap() event.Store })
		if !ok || wrapper.Unwrap() == nil || wrapper.Unwrap() == store {
			return nil, false
		}

		store = wrapper.Unwrap()
	}

	return nil, false
}

// TrimStream erases one stream's journal rows and its snapshot (#118,
// metaengine.StreamTrimmer): the GDPR-erasure maintenance primitive. The
// deletion DOMAIN event must already have been emitted and folded — this call
// settles the layer below (the bytes), after which the stream loads as
// never-written and replay never sees it. Returns the number of journal rows
// removed.
func (s *System) TrimStream(ctx context.Context, ref id.StreamRef) (int64, error) {
	backend, collection, err := s.trimBackend()
	if err != nil {
		return 0, err
	}

	trimmer, ok := backend.(metaengine.StreamTrimmer)
	if !ok {
		return 0, errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: backend %T implements metaengine.StreamTrimmer nowhere",
			backend,
		)
	}

	// Sticky-key resolution: a legacy-keyed stream's rows must be erased
	// under the key they actually live in (same rule as Save).
	sid, err := resolveStreamKey(ctx, backend, collection, ref)
	if err != nil {
		return 0, errorfamily.WrapInfrastructuref(
			err,
			"system.trim_resolve_stream_key",
			"system: trim %s: resolve stream key",
			ref,
		)
	}

	removed, err := trimmer.TrimStream(ctx, collection, snapshotsCollection, sid)
	if err != nil {
		return removed, errorfamily.WrapInfrastructuref(err, "system.trim_stream", "system: trim %s", ref)
	}

	if err := trimShadowedSnapshots(ctx, backend, ref, sid); err != nil {
		return removed, errorfamily.WrapInfrastructuref(err, "system.trim_stream", "system: trim %s", ref)
	}

	return removed, nil
}

// trimShadowedSnapshots erases the stream's snapshot under the key forms the
// trimmer did not cover. Snapshots are always written under the bare key
// (SnapshotAdapter.Save), but a legacy-keyed stream's journal is trimmed
// under the legacy key: without this, the bare snapshot survives the erasure
// and Load still finds it. These deletes run outside the trimmer's
// transaction; a crash in between leaves a snapshot whose stream is gone,
// which Load still answers — re-running TrimStream completes the erasure.
func trimShadowedSnapshots(
	ctx context.Context,
	backend metaengine.StreamLogBackend,
	ref id.StreamRef,
	trimmedKey string,
) error {
	snaps, ok := backend.(metaengine.SnapshotBackend)
	if !ok {
		return nil
	}

	for _, key := range []string{ref.StreamKey(), legacyStreamKey(ref)} {
		if key == trimmedKey {
			continue
		}

		err := snaps.SnapshotDelete(ctx, snapshotsCollection, key)
		if err != nil && !errors.Is(err, metaengine.ErrNotFound) {
			return errorfamily.WrapInfrastructuref(
				err,
				"system.snapshot_delete",
				"system: delete snapshot under %q",
				key,
			)
		}
	}

	return nil
}

// TrimJournalBefore erases every journal row older than cutoff plus the
// co-trimmed snapshots (#118, metaengine.JournalSweeper): the age-sweep
// maintenance primitive for retention windows and bounded journals. The
// operator owns the correctness precondition: remaining rows must still fold
// to honest state. Returns the number of journal rows removed.
func (s *System) TrimJournalBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	backend, collection, err := s.trimBackend()
	if err != nil {
		return 0, err
	}

	sweeper, ok := backend.(metaengine.JournalSweeper)
	if !ok {
		return 0, errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: backend %T implements metaengine.JournalSweeper nowhere",
			backend,
		)
	}

	removed, err := sweeper.TrimJournalBefore(ctx, collection, snapshotsCollection, cutoff)
	if err != nil {
		return removed, errorfamily.WrapInfrastructuref(
			err, "system.sweep_journal", "system: sweep journal before %s", cutoff.Format(time.RFC3339),
		)
	}

	return removed, nil
}

// TrimQueryLogBefore erases every query audit record older than cutoff
// (#118, metaengine.JournalSweeper): the retention primitive for the log that
// [DomainConfig.QueryAudit] writes. An audit record is neither an event nor
// domain data, so what remains folds to the same state and no snapshot is
// co-trimmed. The backend must implement metaengine.JournalSweeper (the
// SQLite and Turso engines do); on any other engine, and on a deployment
// without a query store, the error matches [ErrTrimUnavailable]. Returns the
// number of records removed.
func (s *System) TrimQueryLogBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	ad, ok := s.queryStore.(*QueryAdapter)
	if !ok || ad == nil {
		return 0, errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: query store %T is not the engine adapter",
			s.queryStore,
		)
	}

	return sweepAuditLogBefore(ctx, ad.Backend, ad.Collection, cutoff)
}

// TrimCommandLogBefore erases every command audit record older than cutoff
// over the store behind [System.CommandStore]. The contract is that of
// [System.TrimQueryLogBefore]: no snapshot is co-trimmed, the backend must
// implement metaengine.JournalSweeper, and a deployment without a command
// store answers [ErrTrimUnavailable]. Returns the number of records removed.
func (s *System) TrimCommandLogBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	ad, ok := s.cmdStore.(*CommandAdapter)
	if !ok || ad == nil {
		return 0, errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: command store %T is not the engine adapter",
			s.cmdStore,
		)
	}

	return sweepAuditLogBefore(ctx, ad.Backend, ad.Collection, cutoff)
}

// sweepAuditLogBefore runs one age sweep over an audit log's journal. Like
// the other trim surfaces it is maintenance-only: it reads the immutable
// adapter wiring (set once in New), so no System lock is taken. Audit records
// have no snapshots, so the snapshot collection is empty.
func sweepAuditLogBefore(
	ctx context.Context,
	backend metaengine.StreamLogBackend,
	collection string,
	cutoff time.Time,
) (int64, error) {
	sweeper, ok := backend.(metaengine.JournalSweeper)
	if !ok {
		return 0, errorfamily.WrapRejectionf(
			ErrTrimUnavailable,
			"system.trim_unavailable",
			"system: backend %T implements metaengine.JournalSweeper nowhere",
			backend,
		)
	}

	removed, err := sweeper.TrimJournalBefore(ctx, collection, "", cutoff)
	if err != nil {
		return removed, errorfamily.WrapInfrastructuref(
			err,
			"system.sweep_audit_log",
			"system: sweep %s journal before %s",
			collection,
			cutoff.Format(time.RFC3339),
		)
	}

	return removed, nil
}
