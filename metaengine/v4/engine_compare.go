package metaengine

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"slices"
)

// CompareDiffLimit bounds every difference list of a [CollectionComparison]: a shadow that
// drifted on a million rows must still produce a report an operator can read.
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
	// KeysCompared is true when the left engine could enumerate keys; false means only the
	// VALUES were compared as a multiset.
	KeysCompared bool `json:"keys_compared"`
	// LeftOnly and RightOnly hold at most [CompareDiffLimit] sorted entries: with keys
	// compared, the KEYS present only on that side whose keys are known (the right keys are
	// unknown, so RightOnly stays empty); without keys, canonical value strings present
	// only on that side.
	LeftOnly  []string `json:"left_only,omitempty"`
	RightOnly []string `json:"right_only,omitempty"`
	// Changed holds at most [CompareDiffLimit] keys whose canonical value differs (only with
	// keys compared).
	Changed []string `json:"changed,omitempty"`
	// RightExtra counts, when keys are compared, the right rows without a left counterpart
	// whose keys are unknown and therefore not listed; 0 otherwise.
	RightExtra int `json:"right_extra"`
	// CounterDiffs lists, for [ADTCounter], the differing keys sorted by key, bounded.
	CounterDiffs []CounterDiff `json:"counter_differences,omitempty"`
}

// EngineComparison is the content comparison of two registered engines, one entry per
// planned collection: the operator-facing proof that a shadow engine mirrors the primary.
type EngineComparison struct {
	// Left and Right are the names of the compared engines.
	Left  string `json:"left"`
	Right string `json:"right"`
	// Collections is sorted by Query, so two reports of one store can be diffed.
	Collections []CollectionComparison `json:"collections"`
	// Equal is true when every comparable collection is equal AND at least one collection
	// was comparable: an engine pair on which nothing could be compared proves nothing.
	Equal bool `json:"equal"`
	// Compared counts the comparable collections; Skipped the collections that were not compared.
	Compared int `json:"compared"`
	Skipped  int `json:"skipped"`
}

// compareQuery is the lock-free snapshot of one planned collection: name is the query's
// registration name, which is also the collection name (engine reads address it by query name).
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
	engines := map[string]Engine{left: s.engineByNameLocked(left), right: s.engineByNameLocked(right)}
	s.mu.RUnlock()
	slices.SortFunc(queries, func(a, b compareQuery) int { return cmp.Compare(a.name, b.name) })

	for name, eng := range engines {
		if eng == nil {
			return EngineComparison{}, fmt.Errorf("metaengine.CompareEngines: %w: %q", ErrUnknownEngine, name)
		}
	}

	result := EngineComparison{Left: left, Right: right, Collections: make([]CollectionComparison, 0, len(queries))}
	allEqual := true
	for _, query := range queries {
		res, err := compareCollection(ctx, engines[left], engines[right], query)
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

// skippedf reports a collection that was not compared; the formatted reason names what is
// missing, so a skipped collection is never read as an equal one.
func skippedf(query compareQuery, format string, args ...any) CollectionComparison {
	return CollectionComparison{Query: query.name, ADT: query.adt, Reason: fmt.Sprintf(format, args...)}
}

// compareErr wraps a failed engine read, naming the collection and the operation.
func compareErr(collection, op string, err error) error {
	return fmt.Errorf("metaengine.CompareEngines: collection %s: %s: %w", collection, op, err)
}

// compareMapCollection compares a map or sorted map collection: row by row when the left
// engine can enumerate its keys, otherwise only by value.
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

// leftRow is one row of the left engine: the key as the engine returned it (the right
// engine looks it up unchanged) and the canonical rendering of its value.
type leftRow struct {
	key       any
	canonical string
}

// compareRowsByKey pages through the left engine's keys and looks every key up on the right
// engine. Keys are visited in sorted order, so the bounded lists hold the smallest differing
// keys; right rows without a left counterpart have unknown keys and can only be counted.
func compareRowsByKey(
	ctx context.Context, keyScan KeyScanBackend, rightGet MapBackend, rightScan ScanBackend, query compareQuery,
) (CollectionComparison, error) {
	rows := make(map[string]leftRow)
	var cursor any
	for {
		keys, values, hasMore, err := keyScan.MapScanKeyValues(ctx, query.name, cursor, 500)
		if err != nil {
			return CollectionComparison{}, compareErr(query.name, "key scan", err)
		}
		for i := range keys {
			rows[fmt.Sprint(keys[i])] = leftRow{key: keys[i], canonical: canonicalValue(values[i])}
			cursor = keys[i]
		}
		if !hasMore {
			break
		}
	}
	rightItems, err := scanAllItems(ctx, rightScan, query.name, "right")
	if err != nil {
		return CollectionComparison{}, err
	}
	var leftOnly, changed []string
	leftOnlyCount := 0
	for _, key := range slices.Sorted(maps.Keys(rows)) {
		value, found, getErr := rightGet.MapGet(ctx, query.name, rows[key].key)
		if getErr != nil {
			return CollectionComparison{}, compareErr(query.name, "map get", getErr)
		}
		switch {
		case !found:
			leftOnlyCount++
			leftOnly = appendBounded(leftOnly, key)
		case canonicalValue(value) != rows[key].canonical:
			changed = appendBounded(changed, key)
		}
	}
	rightExtra := max(len(rightItems)-(len(rows)-leftOnlyCount), 0)
	return CollectionComparison{
		Query: query.name, ADT: query.adt, Comparable: true, KeysCompared: true,
		LeftRows: len(rows), RightRows: len(rightItems), RightExtra: rightExtra, LeftOnly: leftOnly,
		Changed: changed, Equal: leftOnlyCount == 0 && len(changed) == 0 && rightExtra == 0,
	}, nil
}

// scanAllItems reads every row of a collection through MapScan (limit 0 means no limit);
// side names the engine in errors.
func scanAllItems(ctx context.Context, scan ScanBackend, collection, side string) ([]any, error) {
	res, err := scan.MapScan(ctx, collection, nil, nil, nil, 0)
	if err != nil {
		return nil, compareErr(collection, side+" scan", err)
	}
	return res.Items, nil
}

// compareRowsByValue compares a map collection when the left engine cannot enumerate keys:
// no engine can then say which key owns a row, so only the values are compared, as multisets.
func compareRowsByValue(
	ctx context.Context, leftScan, rightScan ScanBackend, query compareQuery,
) (CollectionComparison, error) {
	leftItems, err := scanAllItems(ctx, leftScan, query.name, "left")
	if err != nil {
		return CollectionComparison{}, err
	}
	rightItems, err := scanAllItems(ctx, rightScan, query.name, "right")
	if err != nil {
		return CollectionComparison{}, err
	}
	balance := make(map[string]int, len(leftItems))
	for _, item := range leftItems {
		balance[canonicalValue(item)]++
	}
	for _, item := range rightItems {
		balance[canonicalValue(item)]--
	}
	var leftOnly, rightOnly []string
	for _, value := range slices.Sorted(maps.Keys(balance)) {
		for range max(balance[value], 0) {
			leftOnly = appendBounded(leftOnly, value)
		}
		for range max(-balance[value], 0) {
			rightOnly = appendBounded(rightOnly, value)
		}
	}
	return CollectionComparison{
		Query: query.name, ADT: query.adt, Comparable: true, Equal: len(balance) == 0,
		LeftRows: len(leftItems), RightRows: len(rightItems), LeftOnly: leftOnly, RightOnly: rightOnly,
	}, nil
}

// appendBounded appends entry unless list already holds [CompareDiffLimit] entries.
func appendBounded(list []string, entry string) []string {
	if len(list) < CompareDiffLimit {
		return append(list, entry)
	}
	return list
}

// compareCounters compares a counter collection key by key. A key that is missing on one
// engine counts as 0 there (the zero value a reader of the counter map sees).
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
		return CollectionComparison{}, compareErr(query.name, "left counter get", err)
	}
	rightValues, err := rightCounter.CounterGet(ctx, query.name)
	if err != nil {
		return CollectionComparison{}, compareErr(query.name, "right counter get", err)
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

// canonicalValue renders one stored value so that two engines holding the same row compare
// equal: the memory engine returns the Go struct, SQL and graph engines return a map decoded
// from JSON, and JSON numbers arrive as float64. Marshalling with json/v2 and decoding again
// reduces every shape to one generic tree; integral floats below 2^53 become int64 so 3 and
// 3.0 print alike; the tree is printed with fmt (which sorts map keys) because the JSON
// bytes are no canonical form: encoding/json/v2 does not sort map keys.
func canonicalValue(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("<uncomparable: %v>", err)
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return fmt.Sprintf("<uncomparable: %v>", err)
	}
	return fmt.Sprintf("%v", normalizeComparable(decoded))
}

// normalizeComparable rewrites a JSON-decoded tree element wise: an integral float64 whose
// absolute value is below 2^53 is exactly representable and becomes an int64.
func normalizeComparable(value any) any {
	switch typed := value.(type) {
	case float64:
		if typed == math.Trunc(typed) && math.Abs(typed) < 1<<53 {
			return int64(typed)
		}
		return typed
	case map[string]any:
		for key, entry := range typed {
			typed[key] = normalizeComparable(entry)
		}
		return typed
	case []any:
		for i, entry := range typed {
			typed[i] = normalizeComparable(entry)
		}
		return typed
	default:
		return value
	}
}
