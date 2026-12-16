package dgraphengine

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
)

// graphWalkChunkSize bounds how many frontier uids ONE query addresses, so a
// wide frontier cannot outgrow a query-size limit. Wider frontiers take one
// extra round trip per chunk. graph_query_shape_test.go pins this value
// against the live test that crosses the boundary.
const graphWalkChunkSize = 256

// graphWalkResolveQuery resolves the walk's start node to its uid with the
// directed walk's root lookup shape (node id plus collection filter).
const graphWalkResolveQuery = `query root($col: string, $node: string) {
			root(func: eq(cqrs.node_id, $node)) @filter(eq(cqrs.node_collection, $col)) {
				uid
			}
		}`

// graphWalkFrontierQuery fetches, for every uid in the $ids list, the forward
// (<pred>) and the reverse (<~pred>) neighbours in ONE query.
const graphWalkFrontierQuery = `query frontier($col: string, $ids: string) {
			frontier(func: uid($ids)) @filter(eq(cqrs.node_collection, $col)) {
				<%s> {
					uid
					cqrs.node_id
				}
				<~%s> {
					uid
					cqrs.node_id
				}
			}
		}`

// GraphNeighborsUndirected returns all nodes within depth hops when edges are
// followed in BOTH directions: as node ids (the directed walk's element
// shape), each node once, the start node excluded. It is an iterative
// breadth-first walk in Go with one Dgraph round trip per level.
func (e *dgraphEngine) GraphNeighborsUndirected(
	ctx context.Context,
	collection string,
	node any,
	depth int,
) ([]any, error) {
	if depth <= 0 {
		return []any{}, nil
	}

	start, err := e.graphWalkStart(ctx, collection, node)
	if err != nil {
		return nil, fmt.Errorf("dgraphengine.GraphNeighborsUndirected: resolve start: %w", err)
	}

	result, err := e.graphWalkLevels(ctx, collection, start, depth)
	if err != nil {
		return nil, fmt.Errorf("dgraphengine.GraphNeighborsUndirected: %w", err)
	}

	return result, nil
}

// graphWalkLevels runs the walk level by level, depth levels at most, and
// returns the node ids in discovery order.
func (e *dgraphEngine) graphWalkLevels(
	ctx context.Context,
	collection string,
	start []string,
	depth int,
) ([]any, error) {
	pred := graphEdgePredicate(collection)
	walk := newGraphWalk(start)
	frontier := start

	for range depth {
		if len(frontier) == 0 {
			break
		}

		found, err := e.graphWalkLevel(ctx, collection, pred, frontier)
		if err != nil {
			return nil, err
		}

		frontier = walk.absorb(found)
	}

	return walk.result, nil
}

// graphWalkLevel fetches both-direction neighbours of one frontier, in chunks
// of at most graphWalkChunkSize uids per query. The result is unfiltered: a
// node can appear once per frontier member that reaches it.
func (e *dgraphEngine) graphWalkLevel(
	ctx context.Context,
	collection, pred string,
	frontier []string,
) ([]graphWalkNode, error) {
	var found []graphWalkNode

	for chunk := range slices.Chunk(frontier, graphWalkChunkSize) {
		nodes, err := e.graphWalkQuery(ctx, collection, pred, chunk)
		if err != nil {
			return nil, err
		}

		found = append(found, nodes...)
	}

	return found, nil
}

// graphWalkStart resolves the start node to its uids. An unknown node resolves
// to no uid and the walk stays empty.
func (e *dgraphEngine) graphWalkStart(
	ctx context.Context,
	collection string,
	node any,
) ([]string, error) {
	vars := colVars(collection)
	vars[dqlNodeVar] = fmt.Sprint(node)

	resp, err := e.readTx().QueryWithVars(ctx, graphWalkResolveQuery, vars)
	if err != nil {
		return nil, fmt.Errorf("resolve start: %w", err)
	}

	return graphWalkStartUIDs(resp.GetJson())
}

// graphWalkQuery runs ONE frontier query and returns the forward and the
// reverse neighbours of its uids.
func (e *dgraphEngine) graphWalkQuery(
	ctx context.Context,
	collection, pred string,
	uids []string,
) ([]graphWalkNode, error) {
	query := fmt.Sprintf(graphWalkFrontierQuery, pred, pred)
	vars := colVars(collection)
	vars[dqlUIDsVar] = graphWalkUIDList(uids)

	resp, err := e.readTx().QueryWithVars(ctx, query, vars)
	if err != nil {
		return nil, fmt.Errorf("frontier query: %w", err)
	}

	return graphWalkDecode(resp.GetJson(), pred)
}

// graphWalkUIDList renders a frontier chunk as the bracketed uid list Dgraph's
// uid() function reads from one query variable. The server parses the list
// strictly as numbers, and the uids are server-generated anyway.
func graphWalkUIDList(uids []string) string {
	return "[" + strings.Join(uids, ",") + "]"
}

// graphWalkEntries decodes a walk response into its query block: the object
// list stored under the block's name.
func graphWalkEntries(payload []byte, block string) ([]map[string]any, error) {
	var parsed map[string][]map[string]any

	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	return parsed[block], nil
}

// graphWalkStartUIDs extracts the start node's uids from the resolve response.
func graphWalkStartUIDs(payload []byte) ([]string, error) {
	entries, err := graphWalkEntries(payload, "root")
	if err != nil {
		return nil, fmt.Errorf("resolve start: %w", err)
	}

	uids := make([]string, 0, len(entries))

	for _, entry := range entries {
		if uid, ok := entry["uid"].(string); ok && uid != "" {
			uids = append(uids, uid)
		}
	}

	return uids, nil
}

// graphWalkDecode extracts the forward (pred) and reverse (~pred) neighbours
// from one frontier response.
func graphWalkDecode(payload []byte, pred string) ([]graphWalkNode, error) {
	entries, err := graphWalkEntries(payload, "frontier")
	if err != nil {
		return nil, fmt.Errorf("frontier query: %w", err)
	}

	var nodes []graphWalkNode

	for _, entry := range entries {
		nodes = append(nodes, graphWalkNodes(entry[pred])...)
		nodes = append(nodes, graphWalkNodes(entry["~"+pred])...)
	}

	return nodes, nil
}

// graphWalkNodes extracts the uid and the node id of every node in one edge
// list of a frontier response.
func graphWalkNodes(v any) []graphWalkNode {
	items, ok := v.([]any)
	if !ok {
		return nil
	}

	var nodes []graphWalkNode

	for _, item := range items {
		node, ok := item.(map[string]any)
		if !ok {
			continue
		}

		uid, _ := node["uid"].(string)
		id, _ := node[dqlNodeIDPred].(string)
		if uid != "" && id != "" {
			nodes = append(nodes, graphWalkNode{uid: uid, id: id})
		}
	}

	return nodes
}

// graphWalkNode is one node met at a frontier's edge: its uid addresses the
// next frontier, its id is the element the walk returns.
type graphWalkNode struct {
	uid string
	id  string
}

// graphWalk is the state of one undirected breadth-first walk: the visited
// uids (seeded with the start node, which is never returned) and the node ids
// found so far.
type graphWalk struct {
	visited map[string]bool
	result  []any
}

// newGraphWalk seeds the visited set with the start node's uids.
func newGraphWalk(start []string) *graphWalk {
	w := &graphWalk{visited: make(map[string]bool, len(start)), result: []any{}}

	for _, uid := range start {
		w.visited[uid] = true
	}

	return w
}

// absorb records every node of a level that was not seen before: appended to
// the result and returned as the next frontier.
func (w *graphWalk) absorb(found []graphWalkNode) []string {
	var next []string

	for _, n := range found {
		if w.visited[n.uid] {
			continue
		}

		w.visited[n.uid] = true
		w.result = append(w.result, n.id)
		next = append(next, n.uid)
	}

	return next
}
