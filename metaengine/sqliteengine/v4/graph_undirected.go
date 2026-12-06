package sqliteengine

import (
	"context"
	"database/sql"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// --- undirected graph traversal ---
//
// Undirected queries expand every node along BOTH edge directions (outgoing
// via idx_graph_edges_from, incoming via idx_graph_edges_to). Like directed
// traversal they run as a single recursive CTE when the driver supports it,
// falling back to per-node-per-level indexed lookups otherwise.

// graphNeighborsUndirectedCTE walks the depth-limited neighborhood in one
// query, expanding every node along BOTH edge directions (outgoing via
// from_node, incoming via to_node).
const graphNeighborsUndirectedCTEPlain = `WITH RECURSIVE walk(node, depth) AS (
	SELECT to_node, 1 FROM meta_graph_edges WHERE collection = ? AND from_node = ?
	UNION
	SELECT from_node, 1 FROM meta_graph_edges WHERE collection = ? AND to_node = ?
	UNION
	SELECT g.to_node, w.depth + 1
	FROM meta_graph_edges g JOIN walk w ON g.collection = ? AND g.from_node = w.node
	WHERE w.depth < ?
	UNION
	SELECT g.from_node, w.depth + 1
	FROM meta_graph_edges g JOIN walk w ON g.collection = ? AND g.to_node = w.node
	WHERE w.depth < ?
)
SELECT DISTINCT node FROM walk WHERE node <> ?`

// CROSS JOIN fixes walk as the outer loop; INDEXED BY picks the index per
// arm when the planner has no statistics. The plain form is the fallback for
// drivers that reject INDEXED BY.
const graphNeighborsUndirectedCTE = `WITH RECURSIVE walk(node, depth) AS (
	SELECT to_node, 1 FROM meta_graph_edges WHERE collection = ? AND from_node = ?
	UNION
	SELECT from_node, 1 FROM meta_graph_edges INDEXED BY idx_graph_edges_to
	WHERE collection = ? AND to_node = ?
	UNION
	SELECT g.to_node, w.depth + 1
	FROM walk w CROSS JOIN meta_graph_edges g INDEXED BY idx_graph_edges_from
		ON g.collection = ? AND g.from_node = w.node
	WHERE w.depth < ?
	UNION
	SELECT g.from_node, w.depth + 1
	FROM walk w CROSS JOIN meta_graph_edges g INDEXED BY idx_graph_edges_to
		ON g.collection = ? AND g.to_node = w.node
	WHERE w.depth < ?
)
SELECT DISTINCT node FROM walk WHERE node <> ?`

// neighborsUndirectedSQL returns the traversal statement the driver supports.
func (e *sqliteEngine) neighborsUndirectedSQL() string {
	if e.graphPinned {
		return graphNeighborsUndirectedCTE
	}

	return graphNeighborsUndirectedCTEPlain
}

// GraphNeighborsUndirected returns all nodes within depth hops when edges
// are followed in BOTH directions, via a recursive CTE (or the iterative
// fallback for drivers without WITH RECURSIVE).
func (e *sqliteEngine) GraphNeighborsUndirected(
	ctx context.Context,
	col string,
	node any,
	depth int,
) ([]any, error) {
	// art-dupl:accept CTE-vs-iterative dispatch mirrored in dep-isolated mysqlengine
	if depth <= 0 {
		return []any{}, nil
	}

	if e.graphCTE {
		return e.graphNeighborsUndirectedCTE(ctx, col, node, depth)
	}

	return e.graphNeighborsUndirectedIterative(ctx, col, node, depth)
}

func (e *sqliteEngine) graphNeighborsUndirectedCTE(
	ctx context.Context,
	col string,
	node any,
	depth int,
) ([]any, error) {
	start := encodeKey(node)
	rows, err := e.xd(ctx).QueryContext(ctx, e.neighborsUndirectedSQL(),
		col, start, col, start, col, depth, col, depth, start)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(err, "sqliteengine.graph_undirected_query",
			"sqliteengine.GraphNeighborsUndirected")
	}
	defer metaengine.DeferClose(rows)

	result, err := scanNeighborRows(rows)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(err, "sqliteengine.graph_undirected_row",
			"sqliteengine.GraphNeighborsUndirected")
	}

	return result, nil
}

// graphNeighborsUndirectedIterative is the fallback for drivers without
// WITH RECURSIVE: one indexed lookup per node per level per direction.
func (e *sqliteEngine) graphNeighborsUndirectedIterative(
	ctx context.Context,
	col string,
	node any,
	depth int,
) ([]any, error) {
	//nolint:wrapcheck // metaengine.GraphBFS wraps expand errors with the label prefix
	return metaengine.GraphBFS(ctx, node, depth, "sqliteengine.GraphNeighborsUndirected", encodeKey,
		func(ctx context.Context, n string) ([]string, error) {
			outgoing, err := e.queryGraphNeighbors(ctx, col, n)
			if err != nil {
				return nil, err
			}

			incoming, err := e.queryGraphReverseNeighbors(ctx, col, n)
			if err != nil {
				return nil, err
			}

			return append(outgoing, incoming...), nil
		})
}

// scanNeighborRows drains a neighbors query into []any, returning an empty
// (non-nil) slice for no rows.
func scanNeighborRows(rows *sql.Rows) ([]any, error) {
	// art-dupl:accept database/sql single-column drain; mysqlengine twin is dep-isolated
	var result []any
	for rows.Next() {
		var nb string
		if err := rows.Scan(&nb); err != nil {
			return nil, err //nolint:wrapcheck // wrapped by caller
		}

		result = append(result, nb)
	}

	if err := rows.Err(); err != nil {
		return nil, err //nolint:wrapcheck // wrapped by caller
	}

	if result == nil {
		result = []any{}
	}

	return result, nil
}
