package metaengine

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"slices"
)

// leftRow is one left row: the key as the engine returned it, and its canonical value.
type leftRow struct {
	key       any
	canonical string
}

// compareRowsByKey pages through the left keys and looks each one up on the right engine, in
// sorted order (so the bounded lists hold the smallest keys); right-only rows are only counted.
func compareRowsByKey(
	ctx context.Context, keyScan KeyScanBackend, rightGet MapBackend, rightScan ScanBackend, query compareQuery,
) (CollectionComparison, error) {
	rows := make(map[string]leftRow)
	var cursor any
	for {
		keys, values, hasMore, err := keyScan.MapScanKeyValues(ctx, query.name, cursor, 500)
		switch {
		case err != nil:
			return CollectionComparison{}, fmt.Errorf("metaengine.CompareEngines: %s: key scan: %w", query.name, err)
		case len(keys) == 0 && hasMore: // the cursor cannot advance, so this would loop forever
			return CollectionComparison{}, fmt.Errorf("metaengine.CompareEngines: %s: key scan: %w",
				query.name, errScanTruncated)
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
			return CollectionComparison{}, fmt.Errorf("metaengine.CompareEngines: %s: map get: %w", query.name, getErr)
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

// scanAllItems reads every row of a collection through MapScan (limit 0 means no limit).
func scanAllItems(ctx context.Context, scan ScanBackend, collection, side string) ([]any, error) {
	res, err := scan.MapScan(ctx, collection, nil, nil, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("metaengine.CompareEngines: %s: %s scan: %w", collection, side, err)
	}
	return res.Items, nil
}

// compareRowsByValue compares only the values as multisets: without keys no row has an identity.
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
		Query: query.name, ADT: query.adt, Comparable: true,
		Equal:    len(leftOnly) == 0 && len(rightOnly) == 0,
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

// canonicalValue renders one stored value so that two engines holding the same row compare
// equal: the memory engine returns the Go struct, SQL and graph engines return a map decoded
// from JSON, and JSON numbers arrive as float64. Marshal and decode again yields one generic
// tree; integral floats below 2^53 become int64 so 3 and 3.0 print alike; fmt prints the tree
// (it sorts map keys) because the JSON bytes are no canonical form: json/v2 does not sort keys.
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

// normalizeComparable turns every integral float64 below 2^53 into an int64, element wise.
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
