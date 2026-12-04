package sqliteengine

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func planDetails(t *testing.T, db *sql.DB, query string, args ...any) []string {
	t.Helper()

	rows, err := db.Query("EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatalf("EXPLAIN QUERY PLAN: %v", err)
	}

	defer rows.Close()

	var details []string

	for rows.Next() {
		var id, parent, unused int

		var detail string

		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatalf("scan plan row: %v", err)
		}

		details = append(details, detail)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("plan rows: %v", err)
	}

	return details
}

// openSchemaWithoutStats creates the schema straight from the DDL, the state
// every fresh store is in before any statistics exist.
func openSchemaWithoutStats(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(defaultSQLiteQueries().ddl); err != nil {
		t.Fatalf("ddl: %v", err)
	}

	return db
}

func recursiveStepArms(t *testing.T, details []string) []string {
	t.Helper()

	for i, detail := range details {
		if strings.Contains(detail, "RECURSIVE STEP") {
			return details[i+1:]
		}
	}

	t.Fatalf("plan has no RECURSIVE STEP: %q", details)

	return nil
}

// assertQueueIsOuterLoop checks that every edges search in the recursive step
// is driven by a queue scan and probes one node per queue row.
func assertQueueIsOuterLoop(t *testing.T, details, wantArms []string) {
	t.Helper()

	step := recursiveStepArms(t, details)

	var got []string

	for i, detail := range step {
		if !strings.HasPrefix(detail, "SEARCH g ") {
			continue
		}

		if i == 0 || !strings.HasPrefix(step[i-1], "SCAN w") {
			t.Fatalf("edges table is the outer loop: %q", step)
		}

		got = append(got, strings.TrimPrefix(detail, "SEARCH g "))
	}

	if fmt.Sprint(got) != fmt.Sprint(wantArms) {
		t.Fatalf("recursive arms = %q, want %q", got, wantArms)
	}
}

func TestGraphCTEPlan_QueueIsOuterLoopWithoutStats(t *testing.T) {
	t.Parallel()

	db := openSchemaWithoutStats(t)

	var statTables int

	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'sqlite_stat1'`).
		Scan(&statTables); err != nil {
		t.Fatalf("stat1 lookup: %v", err)
	}

	if statTables != 0 {
		t.Fatal("store unexpectedly carries planner statistics")
	}

	t.Run("directed", func(t *testing.T) {
		assertQueueIsOuterLoop(t,
			planDetails(t, db, graphNeighborsCTE, "g", "hub", "g", 1, "hub"),
			[]string{"USING INDEX idx_graph_edges_from (collection=? AND from_node=?)"},
		)
	})

	t.Run("undirected", func(t *testing.T) {
		args := []any{"g", "hub", "g", "hub", "g", 1, "g", 1, "hub"}

		assertQueueIsOuterLoop(t, planDetails(t, db, graphNeighborsUndirectedCTE, args...),
			[]string{
				"USING INDEX idx_graph_edges_from (collection=? AND from_node=?)",
				"USING INDEX idx_graph_edges_to (collection=? AND to_node=?)",
			},
		)

		var secondAnchorSearched bool

		for _, detail := range planDetails(t, db, graphNeighborsUndirectedCTE, args...) {
			if detail == "SEARCH meta_graph_edges USING INDEX idx_graph_edges_to (collection=? AND to_node=?)" {
				secondAnchorSearched = true
			}
		}

		if !secondAnchorSearched {
			t.Fatal("second anchor does not probe idx_graph_edges_to per node")
		}
	})
}

func TestGraphCTEPlan_PlainFallbackStillEdgesOuter(t *testing.T) {
	t.Parallel()

	db := openSchemaWithoutStats(t)

	step := recursiveStepArms(t,
		planDetails(t, db, graphNeighborsCTEPlain, "g", "hub", "g", 1, "hub"))

	if len(step) < 2 || !strings.HasPrefix(step[0], "SEARCH g ") || step[1] != "SCAN w" {
		t.Fatalf("plain statement no longer reproduces the slow plan: %q", step)
	}
}

func TestGraphNeighbors_PinnedAndPlainAgree(t *testing.T) {
	t.Parallel()

	db := openSchemaWithoutStats(t)
	ctx := context.Background()

	for _, edge := range [][2]string{
		{"hub", "a"}, {"hub", "b"}, {"a", "c"}, {"d", "a"}, {"c", "hub"}, {"x", "y"},
	} {
		if _, err := db.ExecContext(ctx, defaultSQLiteQueries().graphAddEdge, "g", edge[0], edge[1]); err != nil {
			t.Fatalf("add edge: %v", err)
		}
	}

	sorted := func(t *testing.T, query string, args ...any) string {
		t.Helper()

		rows, err := db.QueryContext(ctx, query, args...)
		if err != nil {
			t.Fatalf("query: %v", err)
		}

		defer rows.Close()

		var nodes []string

		for rows.Next() {
			var node string

			if err := rows.Scan(&node); err != nil {
				t.Fatalf("scan: %v", err)
			}

			nodes = append(nodes, node)
		}

		return fmt.Sprint(nodes)
	}

	for _, depth := range []int{1, 2, 3} {
		pinned := sorted(t, graphNeighborsCTE, "g", "hub", "g", depth, "hub")
		if plain := sorted(t, graphNeighborsCTEPlain, "g", "hub", "g", depth, "hub"); pinned != plain {
			t.Fatalf("depth %d: pinned %s != plain %s", depth, pinned, plain)
		}

		args := []any{"g", "hub", "g", "hub", "g", depth, "g", depth, "hub"}
		pinned = sorted(t, graphNeighborsUndirectedCTE, args...)
		if plain := sorted(t, graphNeighborsUndirectedCTEPlain, args...); pinned != plain {
			t.Fatalf("depth %d undirected: pinned %s != plain %s", depth, pinned, plain)
		}
	}
}

// TestGraphNeighbors_HubTiming logs the wall time of both statement forms on
// the issue's fixture (662 out of one hub plus 20,000 unrelated edges). It
// asserts nothing about time; the plan tests above are the regression guard.
func TestGraphNeighbors_HubTiming(t *testing.T) {
	if testing.Short() {
		t.Skip("timing log only")
	}

	db := openSchemaWithoutStats(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	if _, err := tx.ExecContext(ctx, withRecursiveFixtureSQL); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	timeNeighbors(
		t,
		db,
		"undirected pinned",
		graphNeighborsUndirectedCTE,
		"g",
		"hub",
		"g",
		"hub",
		"g",
		1,
		"g",
		1,
		"hub",
	)
	timeNeighbors(
		t,
		db,
		"undirected plain",
		graphNeighborsUndirectedCTEPlain,
		"g",
		"hub",
		"g",
		"hub",
		"g",
		1,
		"g",
		1,
		"hub",
	)
	timeNeighbors(t, db, "directed pinned", graphNeighborsCTE, "g", "hub", "g", 1, "hub")
	timeNeighbors(t, db, "directed plain", graphNeighborsCTEPlain, "g", "hub", "g", 1, "hub")
}

const withRecursiveFixtureSQL = `WITH RECURSIVE hub(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM hub WHERE i < 662),
noise(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM noise WHERE i < 20000)
INSERT INTO meta_graph_edges
SELECT 'g', 'hub', 'leaf-' || i FROM hub
UNION ALL
SELECT 'g', 'noise-' || i || ':a', 'noise-' || i || ':b' FROM noise`

func timeNeighbors(t *testing.T, db *sql.DB, label, query string, args ...any) {
	t.Helper()

	start := time.Now()

	rows, err := db.Query(query, args...)
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}

	count := 0

	for rows.Next() {
		count++
	}

	rows.Close()

	t.Logf("%s: rows=%d took=%s", label, count, time.Since(start).Round(time.Microsecond))
}

func TestSQLiteEngine_PinEnabledOnFreshStore(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	defer func() { _ = db.Close() }()

	eng, err := NewSQLiteEngine(db)
	if err != nil {
		t.Fatalf("NewSQLiteEngine: %v", err)
	}

	defer func() { _ = eng.Close() }()

	se, ok := eng.(*sqliteEngine)
	if !ok {
		t.Fatalf("NewSQLiteEngine returned %T, want *sqliteEngine", eng)
	}

	if !se.graphPinned {
		t.Fatal("fresh store did not enable the pinned traversal statements")
	}

	if !se.graphCTE {
		t.Fatal("fresh store did not enable the recursive-CTE traversal")
	}
}

func TestProbeGraphIndexedBy_FalseWithoutTable(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	defer func() { _ = db.Close() }()

	if probeGraphIndexedBy(db) {
		t.Fatal("probe accepted INDEXED BY against a missing table")
	}
}
