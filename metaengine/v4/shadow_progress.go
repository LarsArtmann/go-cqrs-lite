package metaengine

import (
	"context"
	"encoding/json/v2"
	"fmt"
)

const (
	// ShadowProgressCollection is the internal map collection on a SHADOW engine
	// (Backup or Migration role) that holds its durable catch-up progress: one
	// row, keyed by shadowProgressKey. The replicator writes the row in the
	// same engine transaction as the event's folds (on a [Transactional]
	// engine), so after any crash the row names exactly the journal record the
	// shadow is complete through and a catch-up resumed after a restart starts
	// there instead of from zero. It is a reserved collection name in the style
	// of [LayoutStampCollection]: folds never write it, and an engine reset
	// clears it with the other materialized collections (a reset shadow has no
	// position).
	ShadowProgressCollection = "meta_shadow_progress"

	// shadowProgressKey is the key of the single row in [ShadowProgressCollection].
	shadowProgressKey = "position"
)

// ShadowProgress is the durable catch-up position of a shadow engine: the
// engine's own answer to "which journal record are you complete through", so
// the answer survives a process restart.
//
// RecordID is the journal record ID the shadow is complete through (empty
// when nothing was recorded since the last reset). Applied is the number of
// replication jobs applied since the last reset.
type ShadowProgress struct {
	// RecordID is the journal record ID the shadow is complete through: the
	// folds of every event up to and including it are applied. It is empty
	// when nothing was recorded since the last reset, which means "catch up
	// from zero" and never "complete".
	RecordID string `json:"record_id"`

	// Applied is the number of replication jobs applied since the last reset.
	// It comes from the replicator's in-memory counter, which also counts jobs
	// that record nothing and restarts at zero with every new replicator (a
	// process restart, a new catch-up). It says how much work the last replay
	// did; it is not a position and must not be compared across restarts.
	Applied int64 `json:"applied"`
}

// ShadowProgress returns the shadow engine's durable catch-up position from
// the engine's own [ShadowProgressCollection] row. It is what lets a catch-up
// resumed after a process restart replay only what follows
// [ShadowProgress.RecordID] instead of starting from zero.
//
// A missing row returns the zero value: nothing is recorded (a shadow that
// never recorded, or one an engine reset emptied). Such a shadow catches up
// from zero, and so does an engine without [MapBackend], which returns the
// zero value and no error because it cannot hold the row. From zero means
// emptying the shadow first ([WithShadowReset]) unless every fold replays
// idempotently.
//
// The replicator is looked up under the store read lock, which is released
// before the engine is read. An unreadable or undecodable row is an error, not
// a zero position: a corrupt row passing for "nothing recorded" would send the
// caller into a from-zero replay it never chose.
func (s *Store) ShadowProgress(ctx context.Context, name string) (ShadowProgress, error) {
	s.mu.RLock()
	rep, ok := s.replicas[name]
	s.mu.RUnlock()

	if !ok {
		return ShadowProgress{}, fmt.Errorf("%w: %q", ErrShadowUnknown, name)
	}

	backend, ok := rep.engine.(MapBackend)
	if !ok {
		return ShadowProgress{}, nil
	}

	value, found, err := backend.MapGet(ctx, ShadowProgressCollection, shadowProgressKey)
	if err != nil {
		return ShadowProgress{}, fmt.Errorf("metaengine.ShadowProgress(%s): %w", name, err)
	}

	if !found {
		return ShadowProgress{}, nil
	}

	progress, err := decodeShadowProgress(value)
	if err != nil {
		return ShadowProgress{}, fmt.Errorf("metaengine.ShadowProgress(%s): %w", name, err)
	}

	return progress, nil
}

// decodeShadowProgress turns the value an engine hands back for the progress
// row into a ShadowProgress. Engines return the row as the JSON text this
// package wrote (a Go string, or []byte) or already parsed into
// map[string]any (engines that decode JSON themselves); any other value goes
// through the same JSON round trip. Whatever cannot be decoded is an error,
// because a corrupt row must not pass for "nothing recorded".
func decodeShadowProgress(value any) (ShadowProgress, error) {
	data, err := shadowProgressJSON(value)
	if err != nil {
		return ShadowProgress{}, err
	}

	var progress ShadowProgress

	if err = json.Unmarshal(data, &progress); err != nil {
		return ShadowProgress{}, fmt.Errorf("decode stored progress row: %w", err)
	}

	return progress, nil
}

// shadowProgressJSON returns the JSON text of a stored progress row for every
// shape an engine can hand it back in. A value that is neither text nor bytes
// (typically map[string]any) is encoded first; a nil row encodes to null,
// which decodes to the zero progress.
func shadowProgressJSON(value any) ([]byte, error) {
	switch stored := value.(type) {
	case string:
		return []byte(stored), nil
	case []byte:
		return stored, nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("re-encode stored progress row of type %T: %w", value, err)
	}

	return data, nil
}

// recordProgress stores the shadow's durable catch-up position. It is called
// right after a job's folds were applied and, when the engine is
// [Transactional], inside the same engine transaction: the row then commits
// or rolls back together with the folds, so after any crash it names exactly
// the record the shadow is complete through. Called outside a transaction the
// row can only lag the folds after a crash, which the next replay re-applies;
// it never names a record whose folds were not applied.
//
// A record without an ID (job.rec.ID is empty: a synthetic record with no
// journal position) records nothing and returns nil. An engine without
// [MapBackend] returns nil as well, because it cannot hold the row: such a
// shadow always catches up from zero.
func (r *replicator) recordProgress(ctx context.Context, job repJob) error {
	if job.rec.ID == "" {
		return nil
	}

	backend, ok := r.engine.(MapBackend)
	if !ok {
		return nil
	}

	// settled(job) counts this job only afterwards, so the row includes it here.
	data, err := json.Marshal(ShadowProgress{RecordID: job.rec.ID, Applied: r.applied.Load() + 1})
	if err != nil {
		return fmt.Errorf("shadow progress on %s: %w", r.name, err)
	}

	if err := backend.MapSet(ctx, ShadowProgressCollection, shadowProgressKey, string(data)); err != nil {
		return fmt.Errorf("shadow progress on %s: %w", r.name, err)
	}

	return nil
}
