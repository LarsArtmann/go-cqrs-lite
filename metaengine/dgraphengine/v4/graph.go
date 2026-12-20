package dgraphengine

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"github.com/dgraph-io/dgo/v240/protos/api"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

const graphAddEdgeUpsertQuery = `query nodes($col: string, $from: string, $to: string) {
		from_node as var(func: eq(cqrs.node_id, $from)) @filter(eq(cqrs.node_collection, $col))
		to_node as var(func: eq(cqrs.node_id, $to)) @filter(eq(cqrs.node_collection, $col))
	}`

const graphRemoveEdgeUpsertQuery = `query nodes($col: string, $from: string, $to: string) {
		from_node as var(func: eq(cqrs.node_id, $from)) @filter(eq(cqrs.node_collection, $col))
		to_node as var(func: eq(cqrs.node_id, $to)) @filter(eq(cqrs.node_collection, $col))
	}`

const graphNeighborsDepthOneQuery = `query root($col: string, $node: string) {
			root(func: eq(cqrs.node_id, $node)) @filter(eq(cqrs.node_collection, $col)) {
				%s { cqrs.node_id }
			}
		}`

const graphNeighborsRecurseQuery = `query root($col: string, $node: string) {
			root(func: eq(cqrs.node_id, $node)) @filter(eq(cqrs.node_collection, $col)) @recurse(depth: %d, loop: false) {
				cqrs.node_id
				%s
			}
		}`

// graphEdgeQuad is the ONE quad an edge occupies, in the stored direction
// from_node -> to_node. GraphAddEdge sets it and GraphRemoveEdge deletes it.
const graphEdgeQuad = "uid(from_node) <%s> uid(to_node) ."

// graphEdgeSchema declares an edge predicate as a uid list with @reverse. The
// reverse index is what GraphNeighborsUndirected walks (~pred).
const graphEdgeSchema = "%s: [uid] @reverse ."

// --- Graph Operations ---
//
// Dgraph's native strength: O(degree^depth) graph traversal with zero
// degradation. An edge is ONE uid→uid quad in the stored direction
// (Edge.From -> Edge.To), and GraphNeighbors follows that direction on every
// engine. The edge predicate is declared @reverse; GraphNeighborsUndirected
// (graph_walk.go) walks that reverse edge to answer both ways.
//
// Databases written before issue #184 hold both directions of every edge in
// the forward predicate. For those edges GraphNeighbors keeps answering both
// ways until the collection is rebuilt (reset and replayed, or re-created).
//
// Writes route through doWrite, whose retryOnContention covers the
// read-then-write upsert aborts this engine used to special-case.

// GraphAddEdge stores the edge as ONE quad, Edge.From -> Edge.To, in two
// requests: the first upserts both nodes, the second writes the edge quad.
// The upsert resolves uid(from_node) and uid(to_node) before its own
// mutations run, so a node it created is not addressable until the next
// request.
func (e *dgraphEngine) GraphAddEdge(
	ctx context.Context,
	collection string,
	edge metaengine.Edge,
) error {
	if err := e.ensureEdgeSchema(ctx, collection); err != nil {
		return err
	}

	upsert := graphNodeUpsert(collection, fmt.Sprint(edge.From), fmt.Sprint(edge.To))

	if _, err := e.doWrite(ctx, upsert); err != nil {
		return fmt.Errorf("dgraphengine.GraphAddEdge: upsert nodes: %w", err)
	}

	req := &api.Request{}
	req.Query = upsert.GetQuery()
	req.Vars = upsert.GetVars()
	req.Mutations = []*api.Mutation{graphEdgeSet(collection)}

	if _, err := e.doWrite(ctx, req); err != nil {
		return fmt.Errorf("dgraphengine.GraphAddEdge: add edge: %w", err)
	}

	return nil
}

// graphNodeUpsert builds step 1 of GraphAddEdge: the request that resolves
// both endpoints (creating a node for whichever does not exist yet) and binds
// them to the from_node and to_node variables.
func graphNodeUpsert(collection, fromStr, toStr string) *api.Request {
	req := &api.Request{}
	req.Query = graphAddEdgeUpsertQuery
	req.Vars = map[string]string{dqlColVar: collection, "$from": fromStr, "$to": toStr}

	fromJSON, _ := json.Marshal(map[string]any{
		"uid":                  "_:from_new",
		"cqrs.node_collection": collection,
		dqlNodeIDPred:          fromStr,
		dqlTypePred:            []string{"GraphNode"},
	})
	toJSON, _ := json.Marshal(map[string]any{
		"uid":                  "_:to_new",
		"cqrs.node_collection": collection,
		dqlNodeIDPred:          toStr,
		dqlTypePred:            []string{"GraphNode"},
	})

	req.Mutations = []*api.Mutation{
		{SetJson: fromJSON, Cond: "@if(eq(len(from_node), 0))"},
		{SetJson: toJSON, Cond: "@if(eq(len(to_node), 0))"},
	}

	return req
}

// graphEdgeSet returns the mutation that writes the edge's one quad.
func graphEdgeSet(collection string) *api.Mutation {
	pred := graphEdgePredicate(collection)

	return &api.Mutation{SetNquads: fmt.Appendf(nil, graphEdgeQuad, pred)}
}

// graphEdgeDelete returns the mutation that deletes the edge's one quad.
func graphEdgeDelete(collection string) *api.Mutation {
	pred := graphEdgePredicate(collection)

	return &api.Mutation{DelNquads: fmt.Appendf(nil, graphEdgeQuad, pred)}
}

// GraphRemoveEdge deletes the edge's ONE stored quad (ADR-0114 style
// tombstone dispatch; the quad GraphAddEdge wrote). A separately added edge
// in the other direction (To -> From) is a different quad and stays.
// Idempotent: when either node does not exist the upsert resolves no uids
// and the delete quad expands to nothing.
func (e *dgraphEngine) GraphRemoveEdge(
	ctx context.Context,
	collection string,
	edge metaengine.Edge,
) error {
	req := &api.Request{}
	req.Query = graphRemoveEdgeUpsertQuery
	req.Vars = map[string]string{
		dqlColVar: collection,
		"$from":   fmt.Sprint(edge.From),
		"$to":     fmt.Sprint(edge.To),
	}
	req.Mutations = []*api.Mutation{graphEdgeDelete(collection)}

	if _, err := e.doWrite(ctx, req); err != nil {
		return fmt.Errorf("dgraphengine.GraphRemoveEdge: %w", err)
	}

	return nil
}

// GraphNeighbors returns the nodes reachable from node within depth hops,
// following the stored direction of every edge (Edge.From -> Edge.To), as
// node ids. Depth counts hops like on every other engine, the start node is
// excluded, and each node is reported once. Only GraphNeighborsUndirected
// follows edges both ways.
func (e *dgraphEngine) GraphNeighbors(
	ctx context.Context,
	collection string,
	node any,
	depth int,
) ([]any, error) {
	if depth <= 0 {
		return []any{}, nil
	}

	pred := graphEdgePredicate(collection)
	start := fmt.Sprint(node)
	vars := colVars(collection)
	vars[dqlNodeVar] = start

	resp, err := e.readTx().QueryWithVars(ctx, graphNeighborsQuery(depth, pred), vars)
	if err != nil {
		return nil, fmt.Errorf("dgraphengine.GraphNeighbors: %w", err)
	}

	return graphNeighborsResult(resp.GetJson(), pred, depth, start)
}

// graphNeighborsQuery is the directed walk's query: the flat one for one hop,
// the @recurse one beyond.
func graphNeighborsQuery(depth int, pred string) string {
	if depth == 1 {
		return fmt.Sprintf(graphNeighborsDepthOneQuery, pred)
	}

	// Dgraph's @recurse(depth: N) counts node LEVELS (the root is level
	// 1), so it traverses only N-1 hops. Every other engine's depth
	// counts hops; request depth+1 to keep cross-engine parity.
	return fmt.Sprintf(graphNeighborsRecurseQuery, depth+1, pred)
}

// graphNeighborsResult decodes a directed-walk response into the node ids it
// found: each node once, the start node excluded.
func graphNeighborsResult(payload []byte, pred string, depth int, start string) ([]any, error) {
	var root struct {
		Root []map[string]any `json:"root"`
	}

	if err := json.Unmarshal(payload, &root); err != nil {
		return nil, fmt.Errorf("dgraphengine.GraphNeighbors: unmarshal: %w", err)
	}

	if len(root.Root) == 0 {
		return []any{}, nil
	}

	neighbors := extractNeighborIDs(root.Root[0][pred], pred, depth)

	// Deduplicate and exclude the start node (matches memory engine's visited set).
	return uniqueNodeIDs(neighbors, map[string]bool{start: true}), nil
}

// uniqueNodeIDs keeps every id seen[key] does not hold yet, marking each kept
// id as seen.
func uniqueNodeIDs(ids []any, seen map[string]bool) []any {
	result := make([]any, 0, len(ids))

	for _, id := range ids {
		key := fmt.Sprint(id)
		if !seen[key] {
			seen[key] = true

			result = append(result, id)
		}
	}

	return result
}

// extractNeighborIDs recursively extracts node IDs from the Dgraph response,
// handling both depth=1 (flat array) and depth>1 (nested @recurse response).
func extractNeighborIDs(v any, pred string, depth int) []any {
	nodes, ok := v.([]any)
	if !ok {
		return nil
	}

	var result []any

	for _, nodeVal := range nodes {
		node, ok := nodeVal.(map[string]any)
		if !ok {
			continue
		}

		if idStr, ok := node[dqlNodeIDPred].(string); ok {
			result = append(result, idStr)
		}

		if depth > 1 {
			if nested, ok := node[pred]; ok {
				result = append(result, extractNeighborIDs(nested, pred, depth-1)...)
			}
		}
	}

	return result
}
