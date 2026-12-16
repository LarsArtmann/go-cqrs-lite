package metaengine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ShadowState is the replication lifecycle state of a shadow engine
// (METAENGINE-LAYOUT-ROLES.md §5).
type ShadowState string

const (
	// ShadowCatchingUp: the replicator is suspended. Live jobs are DROPPED —
	// the caller is replaying the engine's history through
	// [Store.ReplayShadow] and finishes with [Store.ResumeShadowWhenCaughtUp].
	ShadowCatchingUp ShadowState = "catching-up"

	// ShadowReplicating: live jobs are applied in order.
	ShadowReplicating ShadowState = "replicating"

	// ShadowStale: replication halted (buffer overflow, permanent failure);
	// the engine is behind until a catch-up replays what it missed.
	ShadowStale ShadowState = "stale"
)

// ShadowCatchUpOption configures [Store.BeginShadowCatchUp].
type ShadowCatchUpOption func(*shadowCatchUpConfig)

type shadowCatchUpConfig struct {
	reset bool
}

// WithShadowReset empties the shadow engine's materialized state before the
// catch-up (via [EngineResetter]; an engine without it fails the call with
// [ErrShadowCatchUpUnsupported]). Use it whenever the engine's content is
// unknown: from zero, non-idempotent folds (counters, edges, logs) replay
// correctly. The emptied shadow is incomplete ([ReplicationStatus.Complete])
// until the catch-up reaches the journal's head.
func WithShadowReset() ShadowCatchUpOption {
	return func(c *shadowCatchUpConfig) { c.reset = true }
}

// BeginShadowCatchUp puts a shadow engine (Backup or Migration role) into the
// catching-up state: its replicator stops taking live jobs until
// [Store.ResumeShadowWhenCaughtUp] or [Store.ResumeShadow] ends the catch-up.
//
// The protocol is suspend → replay → resume. While suspended, live jobs are
// dropped on purpose — the caller supplies EVERY event through
// [Store.ReplayShadow], from the engine's last known position or from zero
// (WithShadowReset) — and the resume gate installs a watermark so a live job
// that arrives late for an already-replayed event is skipped, not applied
// twice. Exactness rests on the [SeekableJournal] precondition the projection
// host already relies on: record IDs are ordered like the journal.
//
// A stale or halted replicator is replaced by a fresh one, so the same call
// recovers a shadow that went stale. WithShadowReset waits for the old
// applier to exit before the engine is emptied.
func (s *Store) BeginShadowCatchUp(
	ctx context.Context,
	name string,
	opts ...ShadowCatchUpOption,
) error {
	cfg := shadowCatchUpConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	s.mu.Lock()

	eng := s.engineByNameLocked(name)
	if eng == nil {
		s.mu.Unlock()

		return fmt.Errorf("%w: %q (engines: %v)", ErrShadowUnknown, name, s.EngineNames())
	}

	old, shadow := s.replicas[name]
	if !shadow {
		s.mu.Unlock()

		return fmt.Errorf("%w: %q has role %s — only %s/%s engines catch up",
			ErrShadowUnknown, name, s.roleOfNameLocked(name), RoleBackup, RoleMigration)
	}

	if cfg.reset {
		if _, ok := eng.(EngineResetter); !ok {
			s.mu.Unlock()

			return fmt.Errorf("%w: %q", ErrShadowCatchUpUnsupported, name)
		}
	}

	fresh := s.newReplicatorLocked(eng)
	fresh.suspended = true
	fresh.watermark = old.watermark
	fresh.inheritCompletenessFrom(old, cfg.reset)
	s.replicas[name] = fresh

	go fresh.run()

	s.mu.Unlock()

	old.halt()

	select {
	case <-old.doneCh:
	case <-ctx.Done():
		err := fmt.Errorf("metaengine.BeginShadowCatchUp(%s): wait for the old applier: %w", name, ctx.Err())
		fresh.failHalt(err)

		return err
	}

	if cfg.reset {
		if err := eng.(EngineResetter).ResetEngine(
			ctx,
		); err != nil { //nolint:forcetypeassert // capability checked under the lock above
			err := fmt.Errorf("metaengine.BeginShadowCatchUp(%s): reset: %w", name, err)
			fresh.failHalt(err)

			return err
		}
	}

	return nil
}

// ReplayShadow applies events to EXACTLY one shadow engine, synchronously and
// in order, bypassing the primary engines. The shadow must be catching up
// ([Store.BeginShadowCatchUp]); replaying beside a live applier would apply
// events twice and out of order ([ErrShadowNotSuspended]).
//
// It returns how many events were applied before an error, so a caller that
// resumes after a failure advances its journal cursor by exactly that count.
// Events no query listens to settle without an engine write and still count.
// A replay whose last event is the newest record of the attached EventLog
// marks the shadow complete ([ReplicationStatus.Complete]).
func (s *Store) ReplayShadow(ctx context.Context, name string, events []EventInput) (int, error) {
	s.mu.RLock()
	rep, ok := s.replicas[name]
	s.mu.RUnlock()

	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrShadowUnknown, name)
	}

	if !rep.isSuspended() {
		return 0, fmt.Errorf("%w: engine %q is %s", ErrShadowNotSuspended, name, rep.state())
	}

	for i, evt := range events {
		job := repJobFor(evt)
		if err := rep.applyJob(ctx, job); err != nil {
			return i, fmt.Errorf("metaengine.ReplayShadow(%s): replay %s: %w", name, evt.Type, err)
		}

		rep.settled(job)
	}

	s.noteReplayAtHead(rep, events)

	return len(events), nil
}

// ResumeShadowWhenCaughtUp ends a catch-up at the exact hand-over point and
// reports whether the shadow is replicating again.
//
// The atHead callback runs under the store write lock: every apply that
// started before it has finished (and was dropped — the shadow was
// suspended), and every apply after it sees a replicating shadow. atHead
// reports whether the replay source holds nothing after the replayed history
// and returns the watermark to install — the record ID of the last replayed
// event. When the source is not at head the call returns (false, nil) without
// resuming: replay the tail and call again. Resuming at head marks the shadow
// complete ([ReplicationStatus.Complete]); [Store.ResumeShadow] does not.
func (s *Store) ResumeShadowWhenCaughtUp(
	ctx context.Context,
	name string,
	atHead func() (watermark string, ok bool, err error),
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("metaengine.ResumeShadowWhenCaughtUp: %w", err)
	}

	return s.resumeShadowWithGate(name, atHead, true)
}

// resumeShadowWithGate ends the catch-up of the shadow engine name under the
// store write lock and reports whether the shadow is replicating; gate is the
// at-head decision of [Store.ResumeShadowWhenCaughtUp] and names the watermark.
// provesHead marks the shadow complete once the gate answered at head: only
// [Store.ResumeShadowWhenCaughtUp] proves it, [Store.ResumeShadow] takes the
// caller's word.
func (s *Store) resumeShadowWithGate(
	name string,
	gate func() (watermark string, ok bool, err error),
	provesHead bool,
) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rep, ok := s.replicas[name]
	if !ok {
		return false, fmt.Errorf("%w: %q", ErrShadowUnknown, name)
	}

	if !rep.isSuspended() {
		return true, nil
	}

	watermark, atHeadNow, err := gate()
	if err != nil {
		return false, fmt.Errorf("metaengine.ResumeShadowWhenCaughtUp(%s): %w", name, err)
	}

	if !atHeadNow {
		return false, nil
	}

	rep.resume(watermark)
	if provesHead {
		rep.markComplete()
	}

	return true, nil
}

// ResumeShadow ends a catch-up without the gate, installing watermark. Use it
// only when the caller KNOWS the shadow is complete through watermark (a
// position persisted at a clean shutdown); otherwise use
// [Store.ResumeShadowWhenCaughtUp], which proves it. A shadow that is already
// replicating is left alone.
func (s *Store) ResumeShadow(ctx context.Context, name, watermark string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("metaengine.ResumeShadow: %w", err)
	}

	_, err := s.resumeShadowWithGate(name, func() (string, bool, error) { return watermark, true, nil }, false)

	return err
}

// DrainShadows stops every shadow replicator and waits until each accepted
// job is applied, bounded by ctx. It is a SHUTDOWN step: afterwards no shadow
// takes live jobs. A stale shadow cannot drain — its backlog was abandoned —
// so the call reports it as an error and the caller must not trust that
// shadow's completeness.
func (s *Store) DrainShadows(ctx context.Context) error {
	s.mu.RLock()
	reps := make([]*replicator, 0, len(s.replicas))
	for _, name := range slices.Sorted(maps.Keys(s.replicas)) {
		reps = append(reps, s.replicas[name])
	}
	s.mu.RUnlock()

	var errs []error

	for _, rep := range reps {
		if err := rep.stopAndDrain(ctx); err != nil {
			errs = append(errs, fmt.Errorf("metaengine.DrainShadows: %s: %w", rep.name, err))
		}
	}

	return errors.Join(errs...)
}

// engineByNameLocked returns the registered engine with this profile name, or
// nil. The caller must hold s.mu (read or write).
func (s *Store) engineByNameLocked(name string) Engine {
	for _, eng := range s.engines {
		if eng.Profile().Name == name {
			return eng
		}
	}

	return nil
}

// settled records one applied job: the applied counter and, when the record
// carries one, the shadow's position (its record ID).
func (r *replicator) settled(job repJob) {
	if job.rec.ID != "" {
		r.mu.Lock()
		r.position = job.rec.ID
		r.mu.Unlock()
	}

	r.applied.Add(1)
}

// behindWatermark reports whether a record was already covered by the history
// replay that ended at the watermark. The caller must hold r.mu. A missing ID
// on either side never skips: an unidentifiable job is applied.
func (r *replicator) behindWatermark(recordID string) bool {
	return r.watermark != "" && recordID != "" && recordID <= r.watermark
}

func (r *replicator) isSuspended() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.suspended
}

// resume ends a catch-up: live jobs are taken again, and the watermark skips
// the ones the replay covered.
func (r *replicator) resume(watermark string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.suspended = false
	r.watermark = watermark
}

func (r *replicator) state() ShadowState {
	r.mu.Lock()
	defer r.mu.Unlock()

	switch {
	case r.stale:
		return ShadowStale
	case r.suspended:
		return ShadowCatchingUp
	default:
		return ShadowReplicating
	}
}

// markers returns the shadow's position and watermark (record IDs, empty when
// none was seen). Position updates only while jobs settle.
func (r *replicator) markers() (position, watermark string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.position, r.watermark
}
