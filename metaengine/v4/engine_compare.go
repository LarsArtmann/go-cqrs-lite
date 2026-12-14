package metaengine

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
)


// CompareDiffLimit bounds every difference list so that a huge drift still yields a readable report.
const CompareDiffLimit = 20

// CounterDiff names one counter key whose value differs between the two compared engines.
// Both values are reported, so an operator can tell a lost increment from a double apply.
type CounterDiff struct {
	Key   string `json:"key"`
	Left  int64  `json:"left"`
	Right int64  `json:"right"`
}

// CollectionComparison is the content comparison of one planned collection on two engines.
// It lets an operator prove that a shadow engine mirrors the primary: a drift is reported
// by key (or by canonical value) instead of a bare "not equal".
type CollectionComparison struct {
	// Query is the query's registration name; it is also the collection name.
	Query string `json:"query"`
	// ADT is the planned abstract data type; it decides which comparison ran.
	ADT ADT `json:"adt"`
	// Comparable is false when the collection was not compared (Reason says why).
	Comparable bool `json:"comparable"`
	// Reason says why the collection was not compared; empty when Comparable is true.
	Reason string `json:"reason,omitempty"`
	// LeftRows and RightRows are the row counts (map) or key counts (counter) per engine.
	LeftRows  int `json:"left_rows"`
	RightRows int `json:"right_rows"`
	// Equal is true when both engines hold the same content; meaningful only when Comparable.
	Equal bool `json:"equal"`
	// KeysCompared is true when the left engine could enumerate keys; false: only VALUES were compared as a multiset.
	KeysCompared bool `json:"keys_compared"`
	// LeftOnly and RightOnly hold at most [CompareDiffLimit] sorted entries: with keys compared,
	// the KEYS present only on that side whose keys are known (the right keys are unknown, so
	// RightOnly stays empty); without keys, canonical value strings present only on that side.
	LeftOnly  []string `json:"left_only,omitempty"`
	RightOnly []string `json:"right_only,omitempty"`
	// Changed holds at most [CompareDiffLimit] keys whose canonical value differs (only with keys compared).
	Changed []string `json:"changed,omitempty"`
	// RightExtra counts, with keys compared, right rows without a left counterpart that are not listed; 0 otherwise.
	RightExtra int `json:"right_extra"`
	// CounterDiffs lists, for [ADTCounter], the differing keys sorted by key, bounded.
	CounterDiffs []CounterDiff `json:"counter_differences,omitempty"`
}

// EngineComparison is the content comparison of two registered engines, one entry per
// planned collection: the operator-facing proof that a shadow engine mirrors the primary.
type EngineComparison struct {
	Left  string `json:"left"`
	Right string `json:"right"`
	// Collections is sorted by Query, so two reports of one store can be diffed.
	Collections []CollectionComparison `json:"collections"`
	// Equal needs every comparable collection equal and at least one comparable (nothing compared proves nothing).
	Equal bool `json:"equal"`
	// Compared counts the comparable collections; Skipped the collections that were not compared.
	Compared int `json:"compared"`
	Skipped  int `json:"skipped"`
}

// compareQuery snapshots a planned collection: name is its registration name and its collection name.
type compareQuery struct {
	name string
	adt  ADT
}

// CompareEngines compares the CONTENT of every planned collection on two registered
// engines, the primary and its shadow, so an operator can prove the mirror is complete.
// It reads both engines and never writes. Map and sorted map collections are compared row
// by row when the left engine implements [KeyScanBackend] (it reads the base key/value rows,
// on SQLite the meta_map table, not a planned table), otherwise only the values are
// compared as a multiset; counters are compared key by key; other ADTs are not comparable.
// An unknown engine name returns an error wrapping [ErrUnknownEngine].
//
// The store lock only snapshots the planned collections and resolves both engines, and is
// released before the first engine call: engine reads can run for minutes, and role
// transitions and the shadow catch-up gate (they take the write lock) must never wait
// behind a comparison. Both engines are read without a snapshot, so a difference is proof
// of drift only while writes to both engines are paused.
func (s *Store) CompareEngines(ctx context.Context, left, right string) (EngineComparison, error) {
	queries := make([]compareQuery, 0, len(s.queries))
	s.mu.RLock()
	for _, meta := range s.queries {
		queries = append(queries, compareQuery{name: meta.QueryName(), adt: meta.QueryADT()})
	}
	leftEng, rightEng := s.engineByNameLocked(left), s.engineByNameLocked(right)
	s.mu.RUnlock()
	slices.SortFunc(queries, func(a, b compareQuery) int { return cmp.Compare(a.name, b.name) })
	if leftEng == nil || rightEng == nil {
		unknown := left
		if leftEng != nil {
			unknown = right
		}
		return EngineComparison{}, fmt.Errorf("metaengine.CompareEngines: %w: %q", ErrUnknownEngine, unknown)
	}
	result := EngineComparison{Left: left, Right: right, Collections: make([]CollectionComparison, 0, len(queries))}
	allEqual := true
	for _, query := range queries {
		res, err := compareCollection(ctx, leftEng, rightEng, query)
		if err != nil {
			return EngineComparison{}, err
		}
		result.Collections = append(result.Collections, res)
		if res.Comparable {
			result.Compared++
			allEqual = allEqual && res.Equal
		} else {
			result.Skipped++
		}
	}
	result.Equal = allEqual && result.Compared > 0
	return result, nil
}

// compareCollection compares one planned collection with the comparison its ADT supports.
func compareCollection(
	ctx context.Context, left, right Engine, query compareQuery,
) (CollectionComparison, error) {
	switch query.adt {
	case ADTMap, ADTSortedMap:
		return compareMapCollection(ctx, left, right, query)
	case ADTCounter:
		return compareCounters(ctx, left, right, query)
	default:
		return skippedf(query, "adt %s: content comparison is not implemented", query.adt), nil
	}
}

// skippedf reports a collection that was not compared; the reason names what is missing.
func skippedf(query compareQuery, format string, args ...any) CollectionComparison {
	return CollectionComparison{Query: query.name, ADT: query.adt, Reason: fmt.Sprintf(format, args...)}
}

// compareMapCollection compares a map or sorted map collection: by key when the left engine can, else by value.
func compareMapCollection(
	ctx context.Context, left, right Engine, query compareQuery,
) (CollectionComparison, error) {
	keyScan, leftEnumerates := left.(KeyScanBackend)
	leftScan, leftScans := left.(ScanBackend)
	rightScan, rightScans := right.(ScanBackend)
	rightGet, rightGets := right.(MapBackend)
	switch {
	case !rightScans:
		return skippedf(query, "right engine %q does not implement ScanBackend", right.Profile().Name), nil
	case leftEnumerates && !rightGets:
		return skippedf(query, "right engine %q does not implement MapBackend", right.Profile().Name), nil
	case leftEnumerates:
		return compareRowsByKey(ctx, keyScan, rightGet, rightScan, query)
	case !leftScans:
		return skippedf(query, "left engine %q does not implement ScanBackend", left.Profile().Name), nil
	default:
		return compareRowsByValue(ctx, leftScan, rightScan, query)
	}
}

// compareCounters compares a counter collection key by key (a key missing on one side is 0).
func compareCounters(
	ctx context.Context, left, right Engine, query compareQuery,
) (CollectionComparison, error) {
	leftCounter, leftCounts := left.(CounterBackend)
	rightCounter, rightCounts := right.(CounterBackend)
	if !leftCounts {
		return skippedf(query, "left engine %q does not implement CounterBackend", left.Profile().Name), nil
	}
	if !rightCounts {
		return skippedf(query, "right engine %q does not implement CounterBackend", right.Profile().Name), nil
	}
	leftValues, err := leftCounter.CounterGet(ctx, query.name)
	if err != nil {
		return CollectionComparison{}, fmt.Errorf(
			"metaengine.CompareEngines: %s: counter get (left): %w",
			query.name,
			err,
		)
	}
	rightValues, err := rightCounter.CounterGet(ctx, query.name)
	if err != nil {
		return CollectionComparison{}, fmt.Errorf(
			"metaengine.CompareEngines: %s: counter get (right): %w",
			query.name,
			err,
		)
	}
	keys := make(map[string]int64, len(leftValues)+len(rightValues))
	maps.Copy(keys, leftValues)
	maps.Copy(keys, rightValues)
	var diffs []CounterDiff
	for key := range keys {
		if leftValue, rightValue := leftValues[key], rightValues[key]; leftValue != rightValue {
			diffs = append(diffs, CounterDiff{Key: key, Left: leftValue, Right: rightValue})
		}
	}
	slices.SortFunc(diffs, func(a, b CounterDiff) int { return cmp.Compare(a.Key, b.Key) })
	diffs = diffs[:min(len(diffs), CompareDiffLimit)]
	return CollectionComparison{
		Query: query.name, ADT: query.adt, Comparable: true, Equal: len(diffs) == 0,
		LeftRows: len(leftValues), RightRows: len(rightValues), CounterDiffs: diffs,
	}, nil
}
