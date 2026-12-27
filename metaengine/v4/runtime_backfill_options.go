package metaengine

// BackfillOption configures Backfill behavior.
type BackfillOption func(*backfillConfig)

type backfillConfig struct {
	force bool
}

// WithBackfillForce skips the idempotency check. Use ONLY when the target
// projections are known-empty (e.g. a freshly added engine). Replaying events
// into non-empty projections with non-idempotent folds will corrupt data.
func WithBackfillForce() BackfillOption {
	return func(c *backfillConfig) { c.force = true }
}

// isIdempotentFold reports whether replaying this fold produces the same result
// as the first application. Insert/Remove/Set folds are idempotent (overwrite or
// no-op). Update/Count/Edge/Multi/Append/Vector/Search/Spatial folds are NOT
// idempotent (they accumulate or depend on previous state).
func isIdempotentFold(f Fold) bool {
	switch f.Kind() {
	case FoldInsert, FoldRemove, FoldSet, FoldSkip:
		return true
	default:
		return false
	}
}
