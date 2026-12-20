package dgraphengine

import (
	"fmt"
	"strings"
	"testing"
)

func assertGraphQueryRootsOnNodeID(t *testing.T, site, query string) {
	t.Helper()

	if !strings.Contains(query, "func: eq(cqrs.node_id,") {
		t.Errorf("%s: root function must be eq(cqrs.node_id), got:\n%s", site, query)
	}

	if !strings.Contains(query, "@filter(eq(cqrs.node_collection,") {
		t.Errorf("%s: collection filter must be kept, got:\n%s", site, query)
	}

	if strings.Contains(query, "func: eq(cqrs.node_collection") {
		t.Errorf("%s: cqrs.node_collection must not be the root function, got:\n%s", site, query)
	}
}

func TestGraphQueryShapesRootOnNodeID(t *testing.T) {
	edgePred := "cqrs.edge_test"

	templates := []struct {
		site  string
		query string
	}{
		{"GraphAddEdge upsert nodes", graphAddEdgeUpsertQuery},
		{"GraphRemoveEdge upsert nodes", graphRemoveEdgeUpsertQuery},
		{"GraphNeighbors depth 1", fmt.Sprintf(graphNeighborsDepthOneQuery, edgePred)},
		{"GraphNeighbors recurse", fmt.Sprintf(graphNeighborsRecurseQuery, 3, edgePred)},
	}

	for _, tpl := range templates {
		t.Run(tpl.site, func(t *testing.T) {
			assertGraphQueryRootsOnNodeID(t, tpl.site, tpl.query)
		})
	}
}

// TestGraphQueryShapesDirection pins the direction contract of issue #184 at
// the query-text level: only the undirected walk's frontier query carries the
// reverse edge (~pred); the directed walk's queries and the undirected walk's
// start lookup never do.
func TestGraphQueryShapesDirection(t *testing.T) {
	edgePred := "cqrs.edge_test"
	reverse := "~" + edgePred

	templates := []struct {
		site        string
		query       string
		reverseEdge bool
	}{
		{"GraphNeighbors depth 1", fmt.Sprintf(graphNeighborsDepthOneQuery, edgePred), false},
		{"GraphNeighbors recurse", fmt.Sprintf(graphNeighborsRecurseQuery, 3, edgePred), false},
		{"undirected walk start lookup", graphWalkResolveQuery, false},
		{"undirected walk frontier query", fmt.Sprintf(graphWalkFrontierQuery, edgePred, edgePred), true},
	}

	for _, tpl := range templates {
		t.Run(tpl.site, func(t *testing.T) {
			if got := strings.Contains(tpl.query, reverse); got != tpl.reverseEdge {
				t.Errorf("follows the reverse edge %s = %t, want %t:\n%s",
					reverse, got, tpl.reverseEdge, tpl.query)
			}
		})
	}
}

// TestGraphQueryShapesUndirectedFrontier pins how the undirected walk
// addresses a frontier: the reverse edge is spelled <~pred>, the collection
// filter is kept, a chunk travels as ONE bracketed uid list inside ONE query
// variable, and the chunk bound is 256, the fixture size of the live
// chunk-boundary test (TestDgraphGraph_UndirectedWalkCrossesChunkBoundary
// builds graphWalkChunkSize + 1 frontier nodes; the two must move together).
func TestGraphQueryShapesUndirectedFrontier(t *testing.T) {
	edgePred := "cqrs.edge_test"
	frontier := fmt.Sprintf(graphWalkFrontierQuery, edgePred, edgePred)

	if !strings.Contains(frontier, "<~"+edgePred+">") {
		t.Errorf("undirected frontier query must use the reverse edge <~%s>, got:\n%s", edgePred, frontier)
	}

	if !strings.Contains(frontier, "@filter(eq(cqrs.node_collection,") {
		t.Errorf("undirected frontier query must keep the collection filter, got:\n%s", frontier)
	}

	assertGraphQueryRootsOnNodeID(t, "undirected walk start lookup", graphWalkResolveQuery)

	if got := graphWalkUIDList([]string{"0x1", "0x2"}); got != "[0x1,0x2]" {
		t.Errorf("graphWalkUIDList = %q, want a bracketed uid list without whitespace", got)
	}

	if graphWalkChunkSize != 256 {
		t.Errorf("graphWalkChunkSize = %d, want 256", graphWalkChunkSize)
	}
}

// TestGraphQueryShapesEdgeQuad pins that an edge is ONE quad in the stored
// direction: GraphAddEdge sets exactly it and GraphRemoveEdge deletes exactly
// it.
func TestGraphQueryShapesEdgeQuad(t *testing.T) {
	const want = "uid(from_node) <cqrs.edge.test> uid(to_node) ."

	quads := map[string]string{
		"GraphAddEdge set":    string(graphEdgeSet("test").GetSetNquads()),
		"GraphRemoveEdge del": string(graphEdgeDelete("test").GetDelNquads()),
	}

	for site, quad := range quads {
		if quad != want {
			t.Errorf("%s quad = %q, want the one stored-direction quad %q", site, quad, want)
		}
	}
}

// TestGraphQueryShapesWalkDecoding pins how the undirected walk reads its
// responses: the start node's uids from the resolve block, and the forward
// (under pred) and the reverse (under ~pred) neighbours from a frontier block.
func TestGraphQueryShapesWalkDecoding(t *testing.T) {
	if _, err := graphWalkStartUIDs([]byte(`not json`)); err == nil {
		t.Error("graphWalkStartUIDs on a non-JSON payload must fail")
	}

	start, err := graphWalkStartUIDs([]byte(`{"root":[{"uid":"0x1"}]}`))
	if err != nil || len(start) != 1 || start[0] != "0x1" {
		t.Fatalf("start uids = %v, %v; want [0x1]", start, err)
	}

	found, err := graphWalkDecode([]byte(`{"frontier":[{
		"uid":"0x1",
		"cqrs.edge_test":[{"uid":"0x2","cqrs.node_id":"B"}],
		"~cqrs.edge_test":[{"uid":"0x3","cqrs.node_id":"C"}]
	}]}`), "cqrs.edge_test")
	if err != nil || len(found) != 2 {
		t.Fatalf("decoded neighbours = %v, %v; want B (forward) and C (reverse)", found, err)
	}

	want := []graphWalkNode{{uid: "0x2", id: "B"}, {uid: "0x3", id: "C"}}
	if found[0] != want[0] || found[1] != want[1] {
		t.Errorf("decoded neighbours = %v, want %v (forward list first)", found, want)
	}
}

// TestGraphQueryShapesWalkAbsorb pins the walk state: every node once, the
// start node never, the next frontier made of the new uids only.
func TestGraphQueryShapesWalkAbsorb(t *testing.T) {
	w := newGraphWalk([]string{"0x1"})
	found := []graphWalkNode{{uid: "0x2", id: "B"}, {uid: "0x3", id: "C"}}

	if next := w.absorb(found); len(next) != 2 || next[0] != "0x2" || next[1] != "0x3" {
		t.Errorf("next frontier = %v, want [0x2 0x3]", next)
	}

	if next := w.absorb(found); len(next) != 0 {
		t.Errorf("re-absorbing known nodes grew the frontier: %v", next)
	}

	if next := w.absorb([]graphWalkNode{{uid: "0x1", id: "A"}}); len(next) != 0 {
		t.Errorf("start node came back as a neighbour: %v", next)
	}

	if len(w.result) != 2 || w.result[0] != "B" || w.result[1] != "C" {
		t.Errorf("result = %v, want [B C] as strings", w.result)
	}
}
