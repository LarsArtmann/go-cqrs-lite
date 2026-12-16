package dgraphengine_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// neighborIDs asserts the walk's element shape (a string per node, what the
// directed walk returns) and returns the ids sorted, so a duplicate shows up
// as a repeated entry.
func neighborIDs(t *testing.T, items []any) []string {
	t.Helper()

	out := make([]string, 0, len(items))

	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("neighbor %v is %T, want string", item, item)
		}

		out = append(out, s)
	}

	slices.Sort(out)

	return out
}

// assertNeighbors runs one walk and compares its sorted answer with want.
func assertNeighbors(t *testing.T, got []any, err error, want ...string) {
	t.Helper()

	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}

	if have := neighborIDs(t, got); !slices.Equal(have, want) {
		t.Errorf("neighbors = %v, want %v", have, want)
	}
}

// addGraphEdges adds every edge in the given order and fails on the first
// error.
func addGraphEdges(t *testing.T, eng metaengine.Engine, col string, edges ...metaengine.Edge) {
	t.Helper()

	for _, e := range edges {
		if err := eng.(graphBackend).GraphAddEdge(context.Background(), col, e); err != nil {
			t.Fatalf("GraphAddEdge %v: %v", e, err)
		}
	}
}

// TestDgraphGraph_DirectedWalkFollowsStoredDirection pins issue #184 on the
// chain A -> B -> C: GraphNeighbors follows the stored direction (Edge.From ->
// Edge.To) exactly like every other engine, so depth 2 from C, a node without
// outgoing edges, is empty where the old symmetric storage answered A, B.
// Only GraphNeighborsUndirected answers both ways. Both insertion orders of
// the two edges must give the same answers.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_DirectedWalkFollowsStoredDirection(t *testing.T) {
	chain := []metaengine.Edge{{From: "A", To: "B"}, {From: "B", To: "C"}}

	orders := []struct {
		name  string
		edges []metaengine.Edge
	}{
		{name: "forward_insertion_order", edges: chain},
		{name: "reverse_insertion_order", edges: []metaengine.Edge{chain[1], chain[0]}},
	}

	for _, order := range orders {
		t.Run(order.name, func(t *testing.T) {
			eng := mustNewDgraphEngine(t)
			gb := eng.(graphBackend)
			ug := eng.(graphExtBackend)
			ctx := context.Background()
			col := uniqueCollection(t, "graph_directed")

			addGraphEdges(t, eng, col, order.edges...)

			got, err := gb.GraphNeighbors(ctx, col, "A", 2)
			assertNeighbors(t, got, err, "B", "C")

			got, err = gb.GraphNeighbors(ctx, col, "C", 2)
			assertNeighbors(t, got, err)

			got, err = gb.GraphNeighbors(ctx, col, "B", 1)
			assertNeighbors(t, got, err, "C")

			got, err = ug.GraphNeighborsUndirected(ctx, col, "C", 2)
			assertNeighbors(t, got, err, "A", "B")
		})
	}
}

// TestDgraphGraph_RemoveEdgeLeavesTheRestOfTheChain: removing A -> B empties
// A's reach while the edges behind it keep their own answers, and adding the
// edge back restores the walk.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_RemoveEdgeLeavesTheRestOfTheChain(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	gb := eng.(graphBackend)
	gx := eng.(graphExtBackend)
	ctx := context.Background()
	col := uniqueCollection(t, "graph_remove_chain")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "C"},
		metaengine.Edge{From: "C", To: "D"},
	)

	if err := gx.GraphRemoveEdge(ctx, col, metaengine.Edge{From: "A", To: "B"}); err != nil {
		t.Fatalf("GraphRemoveEdge: %v", err)
	}

	got, err := gb.GraphNeighbors(ctx, col, "A", 2)
	assertNeighbors(t, got, err)

	// B -> C and C -> D were not touched by the removal.
	got, err = gb.GraphNeighbors(ctx, col, "B", 1)
	assertNeighbors(t, got, err, "C")

	got, err = gb.GraphNeighbors(ctx, col, "C", 1)
	assertNeighbors(t, got, err, "D")

	addGraphEdges(t, eng, col, metaengine.Edge{From: "A", To: "B"})

	got, err = gb.GraphNeighbors(ctx, col, "A", 2)
	assertNeighbors(t, got, err, "B", "C")
}

// TestDgraphGraph_RemoveEdgeKeepsASeparateReverseEdge: GraphRemoveEdge
// deletes ONE quad, so the separately added B -> A survives the removal of
// A -> B. Two forward quads between one pair are also the shape databases
// written before issue #184 hold for every edge: the undirected walk must
// answer each node once there.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_RemoveEdgeKeepsASeparateReverseEdge(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	gb := eng.(graphBackend)
	gx := eng.(graphExtBackend)
	ctx := context.Background()
	col := uniqueCollection(t, "graph_remove_reverse")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "A"},
	)

	got, err := gx.GraphNeighborsUndirected(ctx, col, "A", 1)
	assertNeighbors(t, got, err, "B")

	if err := gx.GraphRemoveEdge(ctx, col, metaengine.Edge{From: "A", To: "B"}); err != nil {
		t.Fatalf("GraphRemoveEdge: %v", err)
	}

	got, err = gb.GraphNeighbors(ctx, col, "A", 1)
	assertNeighbors(t, got, err)

	got, err = gb.GraphNeighbors(ctx, col, "B", 1)
	assertNeighbors(t, got, err, "A")
}

// TestDgraphGraph_UndirectedWalkShapes: the undirected walk never returns the
// start node (ring A -> B -> C -> A), answers nothing for an unknown start
// node and for depth 0, and counts depth in hops like the directed walk.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_UndirectedWalkShapes(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	ug := eng.(graphExtBackend)
	ctx := context.Background()
	col := uniqueCollection(t, "graph_undirected_ring")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "C"},
		metaengine.Edge{From: "C", To: "A"},
	)

	got, err := ug.GraphNeighborsUndirected(ctx, col, "A", 1)
	assertNeighbors(t, got, err, "B", "C")

	got, err = ug.GraphNeighborsUndirected(ctx, col, "A", 3)
	assertNeighbors(t, got, err, "B", "C")

	got, err = ug.GraphNeighborsUndirected(ctx, col, "A", 0)
	assertNeighbors(t, got, err)

	got, err = ug.GraphNeighborsUndirected(ctx, col, "missing", 2)
	assertNeighbors(t, got, err)
}

// TestDgraphGraph_UndirectedWalkCrossesChunkBoundary: a frontier wider than
// the per-query uid bound (graphWalkChunkSize) is fetched in several queries
// per level, and every chunk's discoveries must reach the answer. A hub with
// 257 leaves (the bound plus one), each leaf with one outgoing edge, gives a
// 257-uid frontier at level 2 and 514 nodes at depth 2.
//
// Serial (no t.Parallel): writes 514 edges.
func TestDgraphGraph_UndirectedWalkCrossesChunkBoundary(t *testing.T) {
	const leaves = 257

	eng := mustNewDgraphEngine(t)
	ug := eng.(graphExtBackend)
	ctx := context.Background()
	col := uniqueCollection(t, "graph_wide_frontier")

	edges := make([]metaengine.Edge, 0, 2*leaves)

	for i := range leaves {
		leaf := fmt.Sprintf("leaf-%d", i)

		edges = append(edges,
			metaengine.Edge{From: "hub", To: leaf},
			metaengine.Edge{From: leaf, To: fmt.Sprintf("tip-%d", i)},
		)
	}

	addGraphEdges(t, eng, col, edges...)

	got, err := ug.GraphNeighborsUndirected(ctx, col, "hub", 2)
	if err != nil {
		t.Fatalf("GraphNeighborsUndirected(hub, 2): %v", err)
	}

	if have := neighborIDs(t, got); len(have) != 2*leaves {
		t.Errorf("depth 2 from hub = %d nodes, want %d (every chunk's discoveries)",
			len(have), 2*leaves)
	}
}
