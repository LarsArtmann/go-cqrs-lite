package metaengine

type scanConfig struct {
	filters     []FilterSpec
	orGroups    [][]FilterSpec
	sort        *SortSpec
	sortCols    []SortColumn
	cursor      any
	limit       int
	exact       bool
	ranges      []RangeSpec
	inSpecs     []InSpec
	prefetch    *PrefetchCache
	prefetchSet bool
}

// prefetchCacheFor resolves the cache a scan should use: an explicit
// [WithPrefetch] scan option wins over the reader-level
// [TypedReader.WithPrefetch] default (including an explicit nil, which turns
// caching off for that call).
func (c scanConfig) prefetchCacheFor(readerDefault *PrefetchCache) *PrefetchCache {
	if c.prefetchSet {
		return c.prefetch
	}

	return readerDefault
}

// RangeSpec declares a range filter (SQL BETWEEN) on a column.
type RangeSpec struct {
	Column string
	Low    any
	High   any
}

// InSpec declares an IN filter (SQL WHERE col IN (...)) on a column.
type InSpec struct {
	Column string
	Values []any
}

// ScanOption tunes a TypedReader.Scan call.
type ScanOption func(*scanConfig)

// WithFilter adds a comparison filter on a column.
func WithFilter(column string, op FilterOp, value any) ScanOption {
	return func(c *scanConfig) {
		c.filters = append(c.filters, FilterSpec{Column: column, Op: op, Value: value})
	}
}

// WithRange adds a range filter (low <= column <= high) on a column.
// On pushdown engines this generates SQL BETWEEN; on closure-based engines it
// generates two comparison predicates.
func WithRange(column string, low, high any) ScanOption {
	return func(c *scanConfig) {
		c.ranges = append(c.ranges, RangeSpec{Column: column, Low: low, High: high})
	}
}

// WithIn adds an IN filter (column IN values) on a column.
// On pushdown engines this generates SQL WHERE col IN (...); on closure-based
// engines it generates a membership predicate.
func WithIn(column string, values []any) ScanOption {
	return func(c *scanConfig) {
		c.inSpecs = append(c.inSpecs, InSpec{Column: column, Values: values})
	}
}

// WithSort sets the sort column and direction.
func WithSort(column string, desc bool) ScanOption {
	return func(c *scanConfig) {
		c.sort = &SortSpec{Column: column, Desc: desc}
	}
}

// SortColumn declares one column in a compound sort. It is an alias of
// SortSpec: a compound sort is a list of single-column sort directives, and
// the first column is already projected into the pushdown SortSpec, so the
// two names can never drift apart.
type SortColumn = SortSpec

// WithSortColumns sets a compound sort (multi-column ORDER BY). When set,
// single-column WithSort is ignored. Pushdown engines use only the first
// column; the full multi-column sort is applied in the closure fallback path.
func WithSortColumns(cols ...SortColumn) ScanOption {
	return func(c *scanConfig) {
		c.sortCols = cols
		if len(cols) > 0 {
			c.sort = &SortSpec{Column: cols[0].Column, Desc: cols[0].Desc}
		}
	}
}

// WithOr adds an OR group of filters. Each call adds one parenthesized OR
// group: at least one filter in the group must match. Multiple WithOr calls
// are ANDed together (and with WithFilter conditions).
//
// OR groups are never pushed down: no engine interface takes them. Scan and
// ScanPage therefore read through the engine's closure scan (every row of the
// collection is decoded and the groups are evaluated in Go) on every engine,
// and Count, Sum, Min, Max, Avg, Distinct, Grouped*, MultiAggregate and
// MultiGroupedAggregate skip their SQL aggregate and compute in Go from all
// matching rows (the scan limit does not apply to them). [TypedReader.Explain]
// shows only the AND filters for such a scan.
func WithOr(filters ...FilterSpec) ScanOption {
	return func(c *scanConfig) {
		if len(filters) > 0 {
			c.orGroups = append(c.orGroups, filters)
		}
	}
}

// WithLimit sets the maximum number of results. n <= 0 means unlimited
// (no SQL LIMIT clause). Note that Scan and ScanPage default to a limit of
// 100 when no WithLimit option is passed.
func WithLimit(n int) ScanOption {
	return func(c *scanConfig) { c.limit = n }
}

// WithExact makes Scan and ScanPage return [ErrScanTruncated] instead of a
// silently truncated result. Without it, a bounded scan that hits its limit is
// indistinguishable from a complete one at the call site.
//
// It composes with WithLimit: WithExact answers "was this the WHOLE result?",
// not "return more rows". With WithLimit(0) (unbounded) it can never fail.
func WithExact() ScanOption {
	return func(c *scanConfig) { c.exact = true }
}

// WithCursor sets the keyset pagination cursor (the last sort key from the
// previous page). Pass cursor.Value from a previous ScanPage result, or use
// WithCursorString to pass an encoded cursor string.
func WithCursor(v any) ScanOption {
	return func(c *scanConfig) { c.cursor = v }
}

// WithCursorString sets the keyset pagination cursor from an encoded cursor
// string produced by [Cursor.Encode]. This is the HTTP-safe counterpart to
// [WithCursor]: callers receive an opaque cursor string from ScanPage, pass
// it back via WithCursorString, and the PrefetchCache lookup matches because
// both trimAndCache and the cache check normalize through Cursor.Encode.
func WithCursorString(s string) ScanOption {
	return func(c *scanConfig) {
		cursor, err := ParseCursor(s)
		if err != nil || cursor == nil {
			return
		}

		c.cursor = cursor
	}
}

// WithPrefetch attaches a [PrefetchCache] to individual Scan/ScanPage calls
// (metaengine ≥ v4.21.0). It is the per-call form of
// [TypedReader.WithPrefetch]: the reader-level cache stays the default and an
// explicit option wins, so a shared cache can be threaded through a reader that
// is itself long-lived, or through several readers of the same collection.
//
// The option makes the scan fetch twice its limit and cache the overflow rows
// under the next-page cursor key, which the following call with the same cache,
// collection and cursor is then served from — one cache per concurrent
// pagination walk, not one per reader. Pass nil to scan without caching even
// when the reader has a default cache.
//
//	reader := metaengine.NewReader[Item](store, "items")
//	cache := metaengine.NewPrefetchCache()
//	page1, cur, _ := reader.ScanPage(ctx, metaengine.WithPrefetch(cache),
//	    metaengine.WithLimit(50))
//	page2, _, _ := reader.ScanPage(ctx, metaengine.WithPrefetch(cache),
//	    metaengine.WithLimit(50), metaengine.WithCursor(cur.Value))
func WithPrefetch(cache *PrefetchCache) ScanOption {
	return func(c *scanConfig) {
		c.prefetch = cache
		c.prefetchSet = true
	}
}
