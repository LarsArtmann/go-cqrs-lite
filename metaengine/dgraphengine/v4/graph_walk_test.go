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

// assertDirected runs the directed walk from one node and compares its
// sorted answer with want.
func assertDirected(t *testing.T, eng metaengine.Engine, col, from string, depth int, want ...string) {
	t.Helper()

	got, err := eng.(graphBackend).GraphNeighbors(context.Background(), col, from, depth)
	assertNeighbors(t, got, err, want...)
}

// assertUndirected is assertDirected for the undirected walk.
func assertUndirected(t *testing.T, eng metaengine.Engine, col, from string, depth int, want ...string) {
	t.Helper()

	got, err := eng.(graphExtBackend).GraphNeighborsUndirected(context.Background(), col, from, depth)
	assertNeighbors(t, got, err, want...)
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

// removeEdge removes one edge and fails on an error.
func removeEdge(t *testing.T, eng metaengine.Engine, col string, edge metaengine.Edge) {
	t.Helper()

	if err := eng.(graphExtBackend).GraphRemoveEdge(context.Background(), col, edge); err != nil {
		t.Fatalf("GraphRemoveEdge %v: %v", edge, err)
	}
}

// TestDgraphGraph_DirectedWalkFollowsStoredDirection pins issue #184 on the
// chain A -> B -> C: GraphNeighbors follows the stored direction (Edge.From ->
// Edge.To) exactly like every other engine, so depth 2 from C, a node without
// outgoing edges, is empty where the old symmetric storage answered A, B.
// Only GraphNeighborsUndirected answers both ways. The chain is written in
// both insertion orders and must give the same answers either way.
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
			col := uniqueCollection(t, "graph_directed")

			addGraphEdges(t, eng, col, order.edges...)
			assertChainWalks(t, eng, col)
		})
	}
}

// assertChainWalks checks every walk on the two-hop chain A -> B -> C.
func assertChainWalks(t *testing.T, eng metaengine.Engine, col string) {
	t.Helper()

	assertDirected(t, eng, col, "A", 2, "B", "C")
	assertDirected(t, eng, col, "C", 2) // the issue's exact case
	assertDirected(t, eng, col, "B", 1, "C")
	assertUndirected(t, eng, col, "C", 2, "A", "B")
}

// TestDgraphGraph_EdgeIsReadableFromBothEnds: the one stored quad A -> B is
// read by the directed walk from A alone and by the undirected walk from
// both endpoints.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_EdgeIsReadableFromBothEnds(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	col := uniqueCollection(t, "graph_one_quad")

	addGraphEdges(t, eng, col, metaengine.Edge{From: "A", To: "B"})

	assertDirected(t, eng, col, "A", 1, "B")
	assertDirected(t, eng, col, "B", 1)
	assertUndirected(t, eng, col, "A", 1, "B")
	assertUndirected(t, eng, col, "B", 1, "A")
}

// TestDgraphGraph_RemoveEdgeLeavesTheRestOfTheChain: removing A -> B empties
// A's reach while the edges behind it keep their own answers, and adding the
// edge back restores the walk.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_RemoveEdgeLeavesTheRestOfTheChain(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	col := uniqueCollection(t, "graph_remove_chain")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "C"},
		metaengine.Edge{From: "C", To: "D"},
	)

	removeEdge(t, eng, col, metaengine.Edge{From: "A", To: "B"})

	assertDirected(t, eng, col, "A", 2)
	assertUndirected(t, eng, col, "A", 1)

	// B -> C and C -> D were not touched by the removal.
	assertDirected(t, eng, col, "B", 1, "C")
	assertDirected(t, eng, col, "C", 1, "D")
	assertUndirected(t, eng, col, "B", 1, "C")

	addGraphEdges(t, eng, col, metaengine.Edge{From: "A", To: "B"})

	assertDirected(t, eng, col, "A", 2, "B", "C")
	assertUndirected(t, eng, col, "A", 1, "B")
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
	col := uniqueCollection(t, "graph_remove_reverse")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "A"},
	)

	// The pre-#184 storage shape: each node once for the undirected walk.
	assertUndirected(t, eng, col, "A", 1, "B")

	removeEdge(t, eng, col, metaengine.Edge{From: "A", To: "B"})

	assertDirected(t, eng, col, "A", 1)
	assertDirected(t, eng, col, "B", 1, "A")
}

// TestDgraphGraph_UndirectedWalkShapes: the undirected walk never returns the
// start node (ring A -> B -> C -> A), answers nothing for an unknown start
// node and for depth 0, and counts depth in hops like the directed walk.
//
// Serial (no t.Parallel): writes upserts (see graph_ext_test.go).
func TestDgraphGraph_UndirectedWalkShapes(t *testing.T) {
	eng := mustNewDgraphEngine(t)
	col := uniqueCollection(t, "graph_undirected_ring")

	addGraphEdges(t, eng, col,
		metaengine.Edge{From: "A", To: "B"},
		metaengine.Edge{From: "B", To: "C"},
		metaengine.Edge{From: "C", To: "A"},
	)

	// Both neighbours of the ring, the start node never.
	assertUndirected(t, eng, col, "A", 1, "B", "C")
	assertUndirected(t, eng, col, "A", 3, "B", "C")
	assertUndirected(t, eng, col, "A", 0)

	// An unknown start node answers nothing.
	assertUndirected(t, eng, col, "missing", 2)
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
	col := uniqueCollection(t, "graph_wide_frontier")
	ctx := context.Background()

	addGraphEdges(t, eng, col, hubEdges(leaves)...)

	got, err := eng.(graphExtBackend).GraphNeighborsUndirected(ctx, col, "hub", 2)
	if err != nil {
		t.Fatalf("GraphNeighborsUndirected(hub, 2): %v", err)
	}

	if have := neighborIDs(t, got); len(have) != 2*leaves {
		t.Errorf("depth 2 from hub = %d nodes, want %d (every chunk's discoveries)",
			len(have), 2*leaves)
	}
}

// hubEdges builds the chunk-boundary fixture: hub -> leaf-i -> tip-i for
// every i, stored in that direction.
func hubEdges(leaves int) []metaengine.Edge {
	edges := make([]metaengine.Edge, 0, 2*leaves)

	for i := range leaves {
		leaf := fmt.Sprintf("leaf-%d", i)
		edges = append(edges,
			metaengine.Edge{From: "hub", To: leaf},
			metaengine.Edge{From: leaf, To: fmt.Sprintf("tip-%d", i)},
		)
	}

	return edges
}
