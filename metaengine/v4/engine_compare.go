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

// CompareDiffLimit bounds every difference list of a [CollectionComparison]. A shadow
// that drifted on a million rows must still produce a report an operator can read, so the
// lists are cut after the first entries instead of growing with the drift.
const CompareDiffLimit = 20

const (
	// compareKeyPageSize is the page size of the left engine's key scan. It is the
	// KeyScanBackend default, so one page is one round trip of a sensible size.
	compareKeyPageSize = 500

	// compareEnginesLabel prefixes every error of [Store.CompareEngines], so an operator
	// can tell which operation a failed engine read belongs to.
	compareEnginesLabel = "metaengine.CompareEngines"

	// maxExactJSONInteger is 2 to the power of 53. A JSON number decodes to float64, which
	// represents every integer below it exactly, so only those are rewritten to int64.
	maxExactJSONInteger = 1 << 53
)

// CounterDiff names one counter key whose value differs between the two compared engines.
// Both values are reported, so an operator can tell a lost increment from a double apply.
type CounterDiff struct {
	Key   string `json:"key"`
	Left  int64  `json:"left"`
	Right int64  `json:"right"`
}

// CollectionComparison is the content comparison of one planned collection on two engines.
// It exists so an operator can prove that a shadow engine mirrors the primary: a drift is
// reported by key (or by canonical value) instead of a bare "not equal".
type CollectionComparison struct {
	// Query is the query's registration name; it is also the collection name.
	Query string `json:"query"`
	// ADT is the planned abstract data type; it decides which comparison ran.
	ADT ADT `json:"adt"`
	// Comparable is false when the collection was not compared. A skipped collection must
	// never be mistaken for an equal one, which is why this is a separate flag.
	Comparable bool `json:"comparable"`
	// Reason explains why the collection was not compared (a missing engine capability or
	// an ADT without a content comparison); empty when Comparable is true.
	Reason string `json:"reason,omitempty"`
	// LeftRows and RightRows are the row counts of a map collection, or the key counts of
	// a counter, on each engine.
	LeftRows  int `json:"left_rows"`
	RightRows int `json:"right_rows"`
	// Equal is true when both engines hold the same content; it is meaningful only when
	// Comparable is true.
	Equal bool `json:"equal"`
	// KeysCompared is true when the left engine could enumerate keys ([KeyScanBackend]).
	// It is false when only the VALUES were compared as a multiset, so a reader knows that
	// rows were not matched by key.
	KeysCompared bool `json:"keys_compared"`
	// LeftOnly and RightOnly hold at most [CompareDiffLimit] sorted entries. With keys
	// compared they are the KEYS present only on that side whose keys are known (the right
	// keys are unknown, so RightOnly stays empty); without keys they are canonical value
	// strings present only on that side.
	LeftOnly  []string `json:"left_only,omitempty"`
	RightOnly []string `json:"right_only,omitempty"`
	// Changed holds at most [CompareDiffLimit] keys whose canonical value differs. It is
	// only filled when keys are compared, because without keys no row has an identity.
	Changed []string `json:"changed,omitempty"`
	// RightExtra counts, when keys are compared, the right rows without a left counterpart.
	// Their keys are not known (the right engine cannot enumerate keys), so they cannot be
	// listed and are only counted; 0 otherwise.
	RightExtra int `json:"right_extra"`
	// CounterDiffs lists, for [ADTCounter], the differing keys sorted by key and cut at
	// [CompareDiffLimit].
	CounterDiffs []CounterDiff `json:"counter_differences,omitempty"`
}

// EngineComparison is the content comparison of two registered engines, one entry per
// planned collection. It is the operator-facing proof that a shadow engine mirrors the
// primary, or the list of the collections that drifted.
type EngineComparison struct {
	// Left and Right are the names of the compared engines.
	Left  string `json:"left"`
	Right string `json:"right"`
	// Collections is sorted by Query, so two reports of one store can be diffed.
	Collections []CollectionComparison `json:"collections"`
	// Equal is true when every comparable collection is equal AND at least one collection
	// was comparable: an engine pair on which nothing could be compared proves nothing.
	Equal bool `json:"equal"`
	// Compared counts the comparable collections.
	Compared int `json:"compared"`
	// Skipped counts the collections that were not compared.
	Skipped int `json:"skipped"`
}

// compareQuery is the lock-free snapshot of one planned collection. name is the query's
// registration name, which is also the collection name (engine reads address collections
// by query name); adt decides how the collection is compared.
type compareQuery struct {
	name string
	adt  ADT
}

// CompareEngines compares the CONTENT of every planned collection on two registered
// engines, the primary and its shadow, so an operator can prove the mirror is complete.
// It reads both engines and never writes. Map and sorted map collections are compared row
// by row when the left engine implements [KeyScanBackend] (which reads the base key/value
// rows of an engine, on SQLite the meta_map table, not a planned table); otherwise only
// the values are compared as a multiset. Counters are compared key by key; every other ADT
// is reported as not comparable. An unknown engine name returns an error wrapping
// [ErrUnknownEngine]; a failing engine read returns an error naming the collection.
//
// The store lock is held only to snapshot the planned collections and resolve both engines,
// and is released before the first engine call: engine reads can run for minutes, and role
// transitions and the shadow catch-up gate (they take the write lock) must never wait
// behind a comparison. Both engines are read without a snapshot, so a difference is only
// proof of drift when writes to both engines are paused.
func (s *Store) CompareEngines(ctx context.Context, left, right string) (EngineComparison, error) {
	queries, leftEng, rightEng := s.snapshotForCompare(left, right)

	if leftEng == nil || rightEng == nil {
		unknown := left
		if leftEng != nil {
			unknown = right
		}

		return EngineComparison{}, fmt.Errorf("%s: %w: %q", compareEnginesLabel, ErrUnknownEngine, unknown)
	}

	var result EngineComparison

	result.Left = left
	result.Right = right
	result.Collections = make([]CollectionComparison, 0, len(queries))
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

// snapshotForCompare copies the planned collections and resolves both engines under the
// store's read lock. The lock is released when it returns, before any engine call.
func (s *Store) snapshotForCompare(left, right string) ([]compareQuery, Engine, Engine) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	queries := make([]compareQuery, 0, len(s.queries))

	for _, meta := range s.queries {
		queries = append(queries, compareQuery{name: meta.QueryName(), adt: meta.QueryADT()})
	}

	slices.SortFunc(queries, func(a, b compareQuery) int { return cmp.Compare(a.name, b.name) })

	return queries, s.engineByNameLocked(left), s.engineByNameLocked(right)
}

// compareCollection dispatches one planned collection to the comparison its ADT supports.
func compareCollection(
	ctx context.Context,
	leftEng Engine,
	rightEng Engine,
	query compareQuery,
) (CollectionComparison, error) {
	switch query.adt {
	case ADTMap, ADTSortedMap:
		return compareMapCollection(ctx, leftEng, rightEng, query)
	case ADTCounter:
		return compareCounterCollection(ctx, leftEng, rightEng, query)
	default:
		reason := fmt.Sprintf("adt %s: content comparison is not implemented", query.adt)

		return skippedCollection(query, reason), nil
	}
}

// skippedCollection reports a collection that was not compared. The reason names what was
// missing, so a skipped collection is never read as an equal one.
func skippedCollection(query compareQuery, reason string) CollectionComparison {
	var result CollectionComparison

	result.Query = query.name
	result.ADT = query.adt
	result.Reason = reason

	return result
}

// newComparableCollection starts the report of a collection that was compared.
func newComparableCollection(query compareQuery) CollectionComparison {
	var result CollectionComparison

	result.Query = query.name
	result.ADT = query.adt
	result.Comparable = true

	return result
}

// lacksCapability builds the reason for an engine that cannot take part in a comparison.
// It names the engine and the missing optional capability, so the operator sees that the
// engine pair lacks the ability to compare instead of suspecting a drift.
func lacksCapability(side string, eng Engine, capability string) string {
	return fmt.Sprintf("%s engine %q does not implement %s", side, eng.Profile().Name, capability)
}

// compareMapCollection compares a map or sorted map collection on both engines. The right
// engine's capabilities are checked before anything is read, so the left side is never
// paged for a comparison that cannot take place.
func compareMapCollection(
	ctx context.Context,
	leftEng Engine,
	rightEng Engine,
	query compareQuery,
) (CollectionComparison, error) {
	rightScan, rightCanScan := rightEng.(ScanBackend)
	if !rightCanScan {
		return skippedCollection(query, lacksCapability("right", rightEng, "ScanBackend")), nil
	}

	keyScan, leftCanEnumerate := leftEng.(KeyScanBackend)
	if leftCanEnumerate {
		rightGet, rightCanGet := rightEng.(MapBackend)
		if !rightCanGet {
			return skippedCollection(query, lacksCapability("right", rightEng, "MapBackend")), nil
		}

		return compareRowsByKey(ctx, keyScan, rightGet, rightScan, query)
	}

	leftScan, leftCanScan := leftEng.(ScanBackend)
	if !leftCanScan {
		return skippedCollection(query, lacksCapability("left", leftEng, "ScanBackend")), nil
	}

	return compareRowsByValue(ctx, leftScan, rightScan, query)
}

// leftRow is one row of the left engine: the key exactly as the engine returned it (so the
// right engine can look it up unchanged) and the canonical rendering of its value.
type leftRow struct {
	key       any
	canonical string
}

// scanLeftRows pages through the left engine's keys and values and indexes them by the
// text form of the key. A page that claims more rows but returns none cannot advance the
// cursor, so it is reported as a truncated scan instead of looping forever or silently
// comparing a partial left side.
func scanLeftRows(
	ctx context.Context,
	keyScan KeyScanBackend,
	collection string,
) (map[string]leftRow, error) {
	rows := make(map[string]leftRow)

	var cursor any

	for {
		keys, values, hasMore, err := keyScan.MapScanKeyValues(ctx, collection, cursor, compareKeyPageSize)
		if err != nil {
			return nil, fmt.Errorf("%s: collection %s: key scan: %w", compareEnginesLabel, collection, err)
		}

		for i := range keys {
			rows[fmt.Sprint(keys[i])] = leftRow{key: keys[i], canonical: canonicalValue(values[i])}
			cursor = keys[i]
		}

		if len(keys) == 0 && hasMore {
			return nil, fmt.Errorf(
				"%s: collection %s: key scan: %w", compareEnginesLabel, collection, errScanTruncated)
		}

		if !hasMore {
			break
		}
	}

	return rows, nil
}

// scanAllItems reads every row of a collection through MapScan; side names the engine in
// errors. The engines treat a limit of 0 as "no limit", so a result that still reports
// more rows is rejected: a silently truncated collection could compare as a false "equal".
func scanAllItems(
	ctx context.Context,
	scan ScanBackend,
	collection string,
	side string,
) ([]any, error) {
	result, err := scan.MapScan(ctx, collection, nil, nil, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: collection %s: %s scan: %w", compareEnginesLabel, collection, side, err)
	}

	if result.HasMore {
		return nil, fmt.Errorf(
			"%s: collection %s: %s scan: %w", compareEnginesLabel, collection, side, errScanTruncated)
	}

	return result.Items, nil
}

// compareRowsByKey compares a map collection row by row: the left engine enumerates its
// keys and every left key is looked up on the right engine. Keys are visited in sorted
// order, so the bounded lists hold the smallest differing keys. The right engine cannot
// enumerate keys, so its rows without a left counterpart can only be counted.
func compareRowsByKey(
	ctx context.Context,
	keyScan KeyScanBackend,
	rightGet MapBackend,
	rightScan ScanBackend,
	query compareQuery,
) (CollectionComparison, error) {
	rows, err := scanLeftRows(ctx, keyScan, query.name)
	if err != nil {
		return CollectionComparison{}, err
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
			return CollectionComparison{}, fmt.Errorf(
				"%s: collection %s: map get: %w", compareEnginesLabel, query.name, getErr)
		}

		if !found {
			leftOnlyCount++
			leftOnly = appendBounded(leftOnly, key)

			continue
		}

		if canonicalValue(value) != rows[key].canonical {
			changed = appendBounded(changed, key)
		}
	}

	rightExtra := max(len(rightItems)-(len(rows)-leftOnlyCount), 0)

	result := newComparableCollection(query)
	result.LeftRows = len(rows)
	result.RightRows = len(rightItems)
	result.Equal = leftOnlyCount == 0 && len(changed) == 0 && rightExtra == 0
	result.KeysCompared = true
	result.LeftOnly = leftOnly
	result.Changed = changed
	result.RightExtra = rightExtra

	return result, nil
}

// compareRowsByValue compares a map collection when the left engine cannot enumerate keys.
// Neither engine can then say which key owns a row, so only the values are compared, as a
// multiset of their canonical renderings.
func compareRowsByValue(
	ctx context.Context,
	leftScan ScanBackend,
	rightScan ScanBackend,
	query compareQuery,
) (CollectionComparison, error) {
	leftItems, err := scanAllItems(ctx, leftScan, query.name, "left")
	if err != nil {
		return CollectionComparison{}, err
	}

	rightItems, err := scanAllItems(ctx, rightScan, query.name, "right")
	if err != nil {
		return CollectionComparison{}, err
	}

	leftOnly, rightOnly, equal := diffSortedValues(canonicalValues(leftItems), canonicalValues(rightItems))

	result := newComparableCollection(query)
	result.LeftRows = len(leftItems)
	result.RightRows = len(rightItems)
	result.Equal = equal
	result.LeftOnly = leftOnly
	result.RightOnly = rightOnly

	return result, nil
}

// canonicalValues renders every scanned value canonically and sorts the result.
func canonicalValues(items []any) []string {
	values := make([]string, 0, len(items))

	for _, item := range items {
		values = append(values, canonicalValue(item))
	}

	slices.Sort(values)

	return values
}

// diffSortedValues merges two sorted lists as multisets. It returns the entries that exist
// on one side only, each cut at [CompareDiffLimit] and still sorted, and whether both lists
// hold the same entries (that is also false when only the cut-off excess differs).
func diffSortedValues(left, right []string) ([]string, []string, bool) {
	var leftOnly, rightOnly []string
	leftMissing, rightMissing := 0, 0
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		switch {
		case left[i] == right[j]:
			i++
			j++
		case left[i] < right[j]:
			leftMissing++
			leftOnly = appendBounded(leftOnly, left[i])
			i++
		default:
			rightMissing++
			rightOnly = appendBounded(rightOnly, right[j])
			j++
		}
	}

	for ; i < len(left); i++ {
		leftMissing++
		leftOnly = appendBounded(leftOnly, left[i])
	}

	for ; j < len(right); j++ {
		rightMissing++
		rightOnly = appendBounded(rightOnly, right[j])
	}

	return leftOnly, rightOnly, leftMissing == 0 && rightMissing == 0
}

// appendBounded appends entry unless list already holds [CompareDiffLimit] entries.
func appendBounded(list []string, entry string) []string {
	if len(list) >= CompareDiffLimit {
		return list
	}

	return append(list, entry)
}

// compareCounterCollection compares a counter collection key by key. A key that is missing
// on one engine counts as 0 there (the zero value a reader of the counter map sees), so
// only a real value difference is reported.
func compareCounterCollection(
	ctx context.Context,
	leftEng Engine,
	rightEng Engine,
	query compareQuery,
) (CollectionComparison, error) {
	leftCounter, leftCanCount := leftEng.(CounterBackend)
	if !leftCanCount {
		return skippedCollection(query, lacksCapability("left", leftEng, "CounterBackend")), nil
	}

	rightCounter, rightCanCount := rightEng.(CounterBackend)
	if !rightCanCount {
		return skippedCollection(query, lacksCapability("right", rightEng, "CounterBackend")), nil
	}

	leftValues, err := leftCounter.CounterGet(ctx, query.name)
	if err != nil {
		return CollectionComparison{}, fmt.Errorf(
			"%s: collection %s: left counter get: %w", compareEnginesLabel, query.name, err)
	}

	rightValues, err := rightCounter.CounterGet(ctx, query.name)
	if err != nil {
		return CollectionComparison{}, fmt.Errorf(
			"%s: collection %s: right counter get: %w", compareEnginesLabel, query.name, err)
	}

	var diffs []CounterDiff

	for key, leftValue := range leftValues {
		if rightValue := rightValues[key]; rightValue != leftValue {
			diffs = append(diffs, CounterDiff{Key: key, Left: leftValue, Right: rightValue})
		}
	}

	for key, rightValue := range rightValues {
		if _, found := leftValues[key]; !found && rightValue != 0 {
			diffs = append(diffs, CounterDiff{Key: key, Left: 0, Right: rightValue})
		}
	}

	slices.SortFunc(diffs, func(a, b CounterDiff) int { return cmp.Compare(a.Key, b.Key) })

	if len(diffs) > CompareDiffLimit {
		diffs = diffs[:CompareDiffLimit]
	}

	result := newComparableCollection(query)
	result.LeftRows = len(leftValues)
	result.RightRows = len(rightValues)
	result.Equal = len(diffs) == 0
	result.CounterDiffs = diffs

	return result, nil
}

// canonicalValue renders one stored value so that two engines holding the same row compare
// equal. Engines return different Go shapes for one row: the memory engine keeps the Go
// struct, SQL and graph engines return a map decoded from JSON, and JSON numbers arrive as
// float64. Marshalling and decoding again reduces every shape to the same generic tree,
// integral floats become int64 so 3 and 3.0 print alike, and the tree is printed with fmt
// (which sorts map keys) because the JSON bytes are no canonical form: encoding/json/v2
// does not sort map keys. A value that cannot be marshalled or decoded yields an
// uncomparable marker that names the error.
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

// normalizeComparable rewrites a JSON-decoded tree element wise so that numbers that are
// integral and exactly representable print as integers: an int64 struct field and the same
// number decoded as float64 must render alike.
func normalizeComparable(value any) any {
	switch typed := value.(type) {
	case float64:
		if typed == math.Trunc(typed) && math.Abs(typed) < maxExactJSONInteger {
			return int64(typed)
		}

		return typed
	case map[string]any:
		normalized := make(map[string]any, len(typed))
		for key, entry := range typed {
			normalized[key] = normalizeComparable(entry)
		}

		return normalized
	case []any:
		normalized := make([]any, len(typed))
		for i, entry := range typed {
			normalized[i] = normalizeComparable(entry)
		}

		return normalized
	default:
		return value
	}
}
