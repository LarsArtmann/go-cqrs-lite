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
// reverse edge (<~pred>); the directed walk's queries and the walk's start
// lookup never do; an edge is written and deleted as ONE quad.
func TestGraphQueryShapesDirection(t *testing.T) {
	edgePred := "cqrs.edge_test"
	undirected := fmt.Sprintf(graphWalkFrontierQuery, edgePred, edgePred)

	if !strings.Contains(undirected, "<~"+edgePred+">") {
		t.Errorf("undirected frontier query must use the reverse edge <~%s>, got:\n%s",
			edgePred, undirected)
	}

	if !strings.Contains(undirected, "@filter(eq(cqrs.node_collection,") {
		t.Errorf("undirected frontier query must keep the collection filter, got:\n%s", undirected)
	}

	assertGraphQueryRootsOnNodeID(t, "undirected walk start lookup", graphWalkResolveQuery)

	directed := map[string]string{
		"GraphNeighbors depth 1":   fmt.Sprintf(graphNeighborsDepthOneQuery, edgePred),
		"GraphNeighbors recurse":   fmt.Sprintf(graphNeighborsRecurseQuery, 3, edgePred),
		"undirected walk start lookup": graphWalkResolveQuery,
	}

	for site, query := range directed {
		if strings.Contains(query, "~"+edgePred) {
			t.Errorf("%s must follow the stored direction only, found a reverse edge:\n%s", site, query)
		}
	}

	quads := map[string]string{
		"GraphAddEdge set":    string(graphEdgeSet("test").GetSetNquads()),
		"GraphRemoveEdge del": string(graphEdgeDelete("test").GetDelNquads()),
	}

	for site, quad := range quads {
		if want := "uid(from_node) <cqrs.edge.test> uid(to_node) ."; quad != want {
			t.Errorf("%s quad = %q, want the one stored-direction quad %q", site, quad, want)
		}
	}

	if got := graphWalkUIDList([]string{"0x1", "0x2"}); got != "[0x1,0x2]" {
		t.Errorf("graphWalkUIDList = %q, want a bracketed uid list without whitespace", got)
	}

	// The live test TestDgraphGraph_UndirectedWalkCrossesChunkBoundary builds
	// graphWalkChunkSize + 1 frontier nodes; the two must move together.
	if graphWalkChunkSize != 256 {
		t.Errorf("graphWalkChunkSize = %d, want 256", graphWalkChunkSize)
	}
}

// TestGraphQueryShapesUndirectedWalkDecoding pins how the undirected walk
// reads a frontier response (forward list under <pred>, reverse list under
// ~<pred>) and how the walk state absorbs it: each node once, the start node
// never, the next frontier made of the new uids only.
func TestGraphQueryShapesUndirectedWalkDecoding(t *testing.T) {
	edgePred := "cqrs.edge_test"

	start, err := graphWalkStartUIDs([]byte(`{"root":[{"uid":"0x1"}]}`))
	if err != nil || len(start) != 1 || start[0] != "0x1" {
		t.Fatalf("start uids = %v, %v; want [0x1]", start, err)
	}

	found, err := graphWalkDecode([]byte(`{"frontier":[{
		"uid":"0x1",
		"cqrs.edge_test":[{"uid":"0x2","cqrs.node_id":"B"}],
		"~cqrs.edge_test":[{"uid":"0x3","cqrs.node_id":"C"}]
	}]}`), edgePred)
	if err != nil || len(found) != 2 {
		t.Fatalf("decoded neighbours = %v, %v; want B (forward) and C (reverse)", found, err)
	}

	w := newGraphWalk(start)

	if next := w.absorb(found); len(next) != 2 || next[0] != "0x2" || next[1] != "0x3" {
		t.Errorf("next frontier = %v, want [0x2 0x3]", next)
	}

	if next := w.absorb(found); len(next) != 0 {
		t.Errorf("re-absorbing known nodes grew the frontier: %v", next)
	}

	if len(w.result) != 2 || w.result[0] != "B" || w.result[1] != "C" {
		t.Errorf("result = %v, want [B C] as strings", w.result)
	}

	if next := w.absorb([]graphWalkNode{{uid: "0x1", id: "A"}}); len(next) != 0 {
		t.Errorf("start node came back as a neighbour: %v", next)
	}

	if len(w.result) != 2 {
		t.Errorf("result = %v, want the start node excluded", w.result)
	}
}
