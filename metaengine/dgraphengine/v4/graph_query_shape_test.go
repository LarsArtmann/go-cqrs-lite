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
