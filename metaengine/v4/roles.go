package metaengine

import (
	"context"
	"fmt"
)

// Valid reports whether r is one of the four defined projection roles.
func (r ProjectionRole) Valid() bool {
	switch r {
	case RoleActive, RoleDualUse, RoleMigration, RoleBackup:
		return true
	default:
		return false
	}
}

// IsShadow reports whether engines with this role mirror all collections via
// async replication instead of serving reads (Migration, Backup).
func (r ProjectionRole) IsShadow() bool {
	return r == RoleMigration || r == RoleBackup
}

// routable reports whether engines with this role may serve query reads
// (Active, DualUse).
func (r ProjectionRole) routable() bool {
	return r == RoleActive || r == RoleDualUse
}

// AddEngineOption configures AddEngine.
type AddEngineOption func(*addEngineConfig)

type addEngineConfig struct {
	role ProjectionRole
}

// WithEngineRole assigns the added engine a projection role (ADR-0124 §7,
// METAENGINE-LAYOUT-ROLES.md). Defaults to RoleActive.
//
// RoleActive and RoleDualUse engines are routable and synced synchronously
// through the fold pipeline. RoleMigration and RoleBackup engines are shadow
// engines: they mirror ALL collections via async replication (eventual
// consistency, failure-isolated) and never serve reads until promoted via
// PromoteEngine.
func WithEngineRole(role ProjectionRole) AddEngineOption {
	return func(c *addEngineConfig) { c.role = role }
}

// EngineRole returns the current projection role of a registered engine.
// The second return is false when no engine with that name is registered.
func (s *Store) EngineRole(name string) (ProjectionRole, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.roleByNameLocked(name)
}

// roleByNameLocked resolves a role by engine name. Missing entries mean the
// engine was present at Plan() time and defaults to RoleActive. The caller
// must hold the store lock (read or write).
func (s *Store) roleByNameLocked(name string) (ProjectionRole, bool) {
	for _, eng := range s.engines {
		if eng.Profile().Name == name {
			if role, ok := s.engineRoles[name]; ok {
				return role, true
			}

			return RoleActive, true
		}
	}

	return "", false
}

// routableLocked returns the engines allowed to serve reads. The caller must
// hold the store lock. Shadow engines (Backup/Migration) are excluded — a
// lagging mirror must never be observed by a query.
func (s *Store) routableLocked() []Engine {
	out := make([]Engine, 0, len(s.engines))

	for _, eng := range s.engines {
		name := eng.Profile().Name

		if role, ok := s.engineRoles[name]; !ok || role.routable() {
			// Quarantined engines keep their assignments but are never
			// re-planned onto (ADR-0137). healthMu is NOT held here (callers
			// hold s.mu only), so the safe wrapper takes it — reading
			// s.health lock-free raced health transitions (audit 2026-11-09).
			if !s.engineQuarantined(name) {
				out = append(out, eng)
			}
		}
	}

	return out
}

// ReplicationStatus describes a shadow engine's replication health.
type ReplicationStatus struct {
	// Role is the engine's current projection role.
	Role ProjectionRole

	// Queued is the number of accepted jobs waiting to be applied. An
	// approximate, point-in-time value.
	Queued int

	// Applied is the total number of replication jobs applied to the engine
	// (including synchronous backfill replay).
	Applied int64

	// Stale is true when replication halted: permanent failure, buffer
	// overflow, or shutdown. A stale mirror is behind and must be recovered
	// (remove, fix, re-add, backfill) before promotion.
	Stale bool

	// LastError describes why replication halted, if it did.
	LastError string

	// Complete is true when the shadow is known to hold every record the
	// store applied: it was a shadow before the first record, or a catch-up,
	// replay or backfill has reached the journal's head since it was added. A
	// shadow added afterwards starts incomplete and stays so until one of
	// those does.
	//
	// "Before the first record" is proven when the shadow is added, never
	// read off the EventLog: no record was applied through this store since
	// it was planned, and no active engine held a record of the collections
	// the store planned on it (one bounded read each; an engine without a
	// read for a collection counts as empty only when no engine can answer).
	// A mirror re-added after a restart, against a primary that kept its
	// data, therefore starts incomplete. PromoteEngine refuses while it is
	// false.
	Complete bool
}

// ReplicationStatus returns the replication health of a shadow engine. The
// second return is false when the engine is not a shadow engine.
func (s *Store) ReplicationStatus(name string) (ReplicationStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rep, ok := s.replicas[name]
	if !ok {
		return ReplicationStatus{}, false
	}

	return ReplicationStatus{
		Role:      s.roleOfNameLocked(name),
		Queued:    rep.queued(),
		Applied:   rep.appliedCount(),
		Stale:     rep.isStale(),
		LastError: rep.lastError(),
		Complete:  rep.isComplete(),
	}, true
}

func (s *Store) roleOfNameLocked(name string) ProjectionRole {
	if role, ok := s.engineRoles[name]; ok {
		return role
	}

	return RoleActive
}

// PromoteEngine transitions a shadow engine (Backup or Migration) to RoleActive
// (ADR-0124 §7 cutover/promote, METAENGINE-LAYOUT-ROLES.md §4).
//
// Promotion drains the replication backlog and flips the role atomically with
// the re-plan's engine re-assignment (one write-lock section), so there is no
// window where events bypass the engine: before the transition it is mirrored,
// after it receives primary folds. The store re-plans with trigger
// "engine-promoted" so queries can be routed to the promoted engine.
//
// Promoting a stale engine fails: recover it first (remove, fix, re-add,
// backfill). Promoting an incomplete one fails as well, a shadow added after
// the store held records ([ReplicationStatus.Complete]): catch it up
// ([Store.BeginShadowCatchUp]) or [Store.Backfill] first. The context bounds
// the drain wait.
func (s *Store) PromoteEngine(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("metaengine.PromoteEngine: %w", err)
	}

	s.mu.RLock()
	role, known := s.roleByNameLocked(name)
	if !known {
		s.mu.RUnlock()
		return fmt.Errorf("metaengine.PromoteEngine: engine %q not found", name)
	}

	if !role.IsShadow() {
		s.mu.RUnlock()
		return fmt.Errorf(
			"metaengine.PromoteEngine: engine %q has role %s — only %s/%s engines can be promoted",
			name, role, RoleMigration, RoleBackup,
		)
	}

	rep, hasRep := s.replicas[name]
	stale := hasRep && rep.isStale()
	s.mu.RUnlock()

	if stale {
		return fmt.Errorf(
			"metaengine.PromoteEngine(%s): engine is stale (%s) — recover via remove+re-add+backfill",
			name,
			rep.lastError(),
		)
	}

	if hasRep && rep.isSuspended() {
		return fmt.Errorf(
			"metaengine.PromoteEngine(%s): engine is catching up (suspended), recover via ResumeShadow or ResumeShadowWhenCaughtUp first",
			name,
		)
	}

	if hasRep && !rep.isComplete() {
		return fmt.Errorf(
			"metaengine.PromoteEngine(%s): engine is incomplete (it was added after the store held records), "+
				"catch up via BeginShadowCatchUp or Backfill first",
			name,
		)
	}

	err := s.replanWithTransition(ctx, triggerEnginePromote, func() error {
		role, known := s.roleByNameLocked(name)
		if !known || !role.IsShadow() {
			return fmt.Errorf("engine %q is no longer promotable (role changed concurrently)", name)
		}

		rep, ok := s.replicas[name]
		if ok {
			if rep.isSuspended() {
				return fmt.Errorf("engine %q began catching up concurrently, resume it before promoting", name)
			}
			if !rep.isComplete() {
				return fmt.Errorf("engine %q was reset for a catch-up concurrently, catch up or backfill before promoting", name)
			}
			if err := rep.stopAndDrain(ctx); err != nil {
				return err
			}
		}

		delete(s.replicas, name)
		s.engineRoles[name] = RoleActive

		return nil
	})
	if err != nil {
		return fmt.Errorf("metaengine.PromoteEngine(%s): %w", name, err)
	}

	return nil
}
