// Package dgraphengine provides a Dgraph-backed metaengine Engine.
//
// Dgraph is a distributed graph database with native DQL (GraphQL+-) query
// support. This engine implements MapBackend, CounterBackend, ScanBackend,
// graph dispatch, SetBackend, and SearchBackend.
//
// Graph dispatch is Dgraph's native strength — O(degree^depth) traversal with
// zero degradation. SearchBackend leverages Dgraph's built-in term index
// (@index(term)) for efficient full-text search. MapBackend uses Dgraph's
// exact index (@index(exact)) for O(logN) point lookups.
//
// Pure Go (no CGo): uses the dgo v240 gRPC client.
//
// Calibrated cost model: gRPC round-trip + RAFT consensus write.
// Point-lookup benchmarks estimate ~10K ns/op (write) and ~8K ns/op (read)
// for a same-datacenter deployment. Dgraph uses single-leader replication
// per group (RAFT), so all writes go through the group leader.

package dgraphengine

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dgraph-io/dgo/v240"
	"github.com/dgraph-io/dgo/v240/protos/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// DG_NsPerOp models production Dgraph (RAFT consensus + gRPC round-trip).
// Calibrated 2026-08-08 via benchmarks against Dgraph 25.4.0 single-node:
// writes (MapSet, GraphAddEdge, SearchInsert) average ~2.5ms due to RAFT
// consensus commit. Reads are cheaper (see DG_NsPerRead).
const DG_NsPerOp = 2_500_000.0

// DG_NsPerRead models production Dgraph read-only transactions.
// Calibrated 2026-08-08: NewReadOnlyTxn bypasses RAFT entirely.
// Measured reads: MapGet 344µs, GraphNeighbors depth-1 420µs,
// SearchQuery 882µs, GraphNeighbors depth-3 963µs. Average ~650µs.
const DG_NsPerRead = 600_000.0

// DG_NsPerWrite models production Dgraph write transactions.
// Calibrated 2026-08-08: all writes go through RAFT consensus.
// Measured writes: MapSet 2.7ms, CounterIncrement 2.4ms, SetAdd 2.1ms,
// GraphAddEdge 2.8ms, SearchInsert 2.5ms. Average ~2.5ms.
const DG_NsPerWrite = 2_500_000.0

// DG_NsPerPointLookup: MapGet ~344µs (one RPC; OLogN ops × this value is
// an upper bound). Calibrated 2026-09-06.
const DG_NsPerPointLookup = 350_000

// DG_NsPerRowScan is the per-ROW marginal scan/filtered-scan cost (2026-09-06,
// BenchmarkCalibration_DgraphScaled, ephemeral Dgraph 25.4.0): slopes over
// 100/1K/10K rows converge to ~2.15-2.75 µs/row (FullScan 100→1K: 2.74,
// 1K→10K: 2.26; FilteredScan tracks FullScan because the predicate runs
// client-side over all returned rows). The single-RPC FIXED cost (~0.5-0.7 ms)
// does NOT scale with volume — bounded by the NetworkRTT prior instead, so
// the cost fields hold per-row numbers, never per-RPC totals.
const DG_NsPerRowScan = 2_200

// DG_NsPerAggregate: measured ~2663 ns/row (BenchmarkDgraph_CounterGet,
// ephemeral Dgraph 25.4.0 2026-09-01). ADR-0133: ReadAggregate executes
// CounterGet over the counter map — one gRPC round trip + JSON map decode,
// amortized over the counter-map size.
const DG_NsPerAggregate = 2_700

// grpcMaxRecvMsgBytes caps a single gRPC response; vector and wide-scan
// results can exceed the client default.
const grpcMaxRecvMsgBytes = 64 * 1024 * 1024

// schemaProbeTimeout covers the initial schema-application retry schedule
// (~4s worst) plus slow cold indexing.
const schemaProbeTimeout = 30 * time.Second

// dgraphEngine implements metaengine.Engine with Dgraph as the backend.
type dgraphEngine struct {
	metaengine.Calibration

	client *dgo.Dgraph
	mu     sync.Mutex
	done   bool
	// contentionObserver (set via WithContentionObserver) receives one call
	// per contention retry; nil = observability disabled.
	contentionObserver func(attempt int)
	schemaMu           sync.Mutex
	appliedSchemas     map[string]bool

	// txMu serializes RunInTx; activeTxn holds the shared transaction that
	// every read/write op joins while it runs (see transaction.go).
	txMu      sync.Mutex
	activeTxn atomic.Pointer[dgo.Txn]
}

// New creates a Dgraph-backed metaengine Engine from a gRPC address.
// The address should be in "host:port" format (e.g., "localhost:9080").
// The connection uses insecure transport (no TLS).
func New(addr string, opts ...Option) (metaengine.Engine, error) {
	client, err := dgo.NewClient(addr,
		dgo.WithGrpcOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
		dgo.WithGrpcOption(grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(grpcMaxRecvMsgBytes))),
		dgo.WithGrpcOption(grpc.WithUnaryInterceptor(boundNoDeadline)),
	)
	if err != nil {
		return nil, fmt.Errorf("dgraphengine.New: connect: %w", err)
	}

	eng := &dgraphEngine{client: client}

	for _, opt := range opts {
		opt(eng)
	}

	if err := eng.init(); err != nil {
		client.Close()

		return nil, err
	}

	return eng, nil
}

// NewFromClient wraps an existing dgo.Dgraph client.
func NewFromClient(client *dgo.Dgraph, opts ...Option) (metaengine.Engine, error) {
	eng := &dgraphEngine{client: client}

	for _, opt := range opts {
		opt(eng)
	}

	if err := eng.init(); err != nil {
		return nil, err
	}

	return eng, nil
}

func (e *dgraphEngine) init() error {
	schema := `
		cqrs.map_collection: string @index(exact) @upsert .
		cqrs.map_key: string @index(exact) @upsert .
		cqrs.map_value: string .
		cqrs.counter_collection: string @index(exact) @upsert .
		cqrs.counter_key: string @index(exact) @upsert .
		cqrs.counter_value: int .
		cqrs.set_collection: string @index(exact) @upsert .
		cqrs.set_key: string @index(exact) @upsert .
		cqrs.node_collection: string @index(exact) @upsert .
		cqrs.node_id: string @index(exact) @upsert .
		cqrs.search_collection: string @index(exact) .
		cqrs.search_id: string @index(exact) @upsert .
		cqrs.search_content: string @index(term) .
		cqrs.multimap_collection: string @index(exact) .
		cqrs.multimap_key: string @index(exact) .
		cqrs.multimap_value: string .
		cqrs.log_collection: string @index(exact) .
		cqrs.log_seq: int @index(int) .
		cqrs.log_value: string .
		cqrs.stream_log_collection: string @index(exact) .
		cqrs.stream_log_stream: string @index(exact) .
		cqrs.stream_log_seq: int @index(int) .
		cqrs.stream_log_value: string .
	`

	// Bounded construction: a wedged server-side Alter must fail New rather
	// than block forever (an unbounded init once stalled a whole test suite
	// via the shared-server reader lock; a consumer would hang identically).
	// 30s covers the retry schedule (~4s worst) plus slow cold indexing.
	ctx, cancel := context.WithTimeout(context.Background(), schemaProbeTimeout)
	defer cancel()

	return e.retryOnContention(ctx, false, func() error {
		return e.client.Alter(ctx, &api.Operation{Schema: schema})
	})
}

// Profile returns the cost profile for this Dgraph engine.
func (e *dgraphEngine) Profile() metaengine.EngineProfile {
	p := metaengine.EngineProfile{
		Name:        "dgraph",
		NsPerOp:     DG_NsPerOp,
		NsPerWrite:  DG_NsPerWrite,
		Persistence: metaengine.PersistencePersistent,
		Replication: metaengine.ReplicationSingleLeader,
		// Dgraph is a networked gRPC service using RAFT consensus. RequiresNetwork
		// declares the structural fact; NetworkRTT is a same-datacenter PRIOR replaced
		// by a live probe (healthcheck query) once ProbeEngine runs.
		RequiresNetwork: true,
		NetworkRTT:      DG_NetworkRTT,
		ReadCosts: metaengine.ReadCosts{
			NsPerPointLookup:  DG_NsPerPointLookup,
			NsPerFilteredScan: DG_NsPerRowScan,
			NsPerAggregate:    DG_NsPerAggregate,
			NsPerScan:         DG_NsPerRowScan,
		},
		Supports: map[metaengine.ADT]metaengine.Complexity{
			// ADTMap is O1 (decision 2026-09-07, TODO 07-43 §g2): every point
			// op (MapGet/MapSet/MapUpdate) is exactly ONE gRPC round trip —
			// the O(log N) index work runs server-side inside the measured
			// NsPerPointLookup. The previous OLogN declaration made the
			// planner multiply the per-RPC constant by log2(volume),
			// overstating a 1K-row point lookup ~10×. The remaining OLogN
			// ADTs (Set/Multimap/Log/StreamLog) keep their prior until each
			// gets the same one-RPC-vs-ops reassessment.
			metaengine.ADTMap:       metaengine.ComplexityO1,
			metaengine.ADTCounter:   metaengine.ComplexityO1,
			metaengine.ADTGraph:     metaengine.ComplexityODegree,
			metaengine.ADTSet:       metaengine.ComplexityOLogN,
			metaengine.ADTSortedMap: metaengine.ComplexityON,
			metaengine.ADTSearch:    metaengine.ComplexityOLogN,
			metaengine.ADTMultimap:  metaengine.ComplexityOLogN,
			metaengine.ADTLog:       metaengine.ComplexityOLogN,
			metaengine.ADTStreamLog: metaengine.ComplexityOLogN,
			metaengine.ADTVector:    metaengine.ComplexityON, // Go-side brute-force scan
		},
		DegradedADTs: map[metaengine.ADT]bool{
			metaengine.ADTSortedMap: true,
			metaengine.ADTVector:    true,
		},
		// ADR-0142 explicit capability refusal (never silence): DQL upsert
		// blocks cannot express lease-fenced claims — there is no SKIP
		// LOCKED row locking and no compare-and-set-with-expiry, so two
		// concurrent claimers can both succeed. Revisit only with a server
		// primitive that fences concurrent claimers atomically.
		RefusedADTs: map[metaengine.ADT]string{
			metaengine.ADTDueClaim: "DQL upserts cannot atomically fence concurrent claimers (no SKIP LOCKED / CAS-with-expiry)",
			metaengine.ADTDedup:    "DQL upserts cannot make check-and-set-with-TTL atomic — a dedup window needs both in one step",
		},
		Layouts: map[metaengine.ADT]metaengine.StorageLayout{
			metaengine.ADTMap:       metaengine.LayoutKV,
			metaengine.ADTCounter:   metaengine.LayoutKV,
			metaengine.ADTGraph:     metaengine.LayoutKV,
			metaengine.ADTSet:       metaengine.LayoutKV,
			metaengine.ADTSortedMap: metaengine.LayoutKV,
			metaengine.ADTSearch:    metaengine.LayoutKV,
		},
	}
	e.ApplyCalibration(&p)

	return p
}

// HealthCheck verifies the Dgraph gRPC connection is responsive by executing
// a trivial query. A healthy connection returns without error; a disconnected
// or unhealthy cluster returns an error.
// Implements [metaengine.HealthChecker] for Kubernetes-style liveness probes.
func (e *dgraphEngine) HealthCheck(ctx context.Context) error {
	_, err := e.client.NewTxn().Query(ctx, `{ health(func: uid(0x1)) { uid } }`)

	return err
}

// Close closes the underlying Dgraph client. Safe to call multiple times.
func (e *dgraphEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.done {
		return nil
	}

	e.done = true
	e.client.Close()

	return nil
}

// --- Helpers ---

// sanitizePredicate builds a safe Dgraph predicate name from components.
func sanitizePredicate(parts ...string) string {
	return metaengine.SanitizeIdent(".", "._", parts...)
}

// graphEdgePredicate returns the Dgraph predicate name for a graph edge collection.
func graphEdgePredicate(collection string) string {
	return sanitizePredicate("cqrs", "edge", collection)
}

// ensureEdgeSchema lazily creates the edge predicate schema as a uid list
// with @reverse. The reverse index is what GraphNeighborsUndirected walks
// (~pred), so it must be declared before the first edge is written.
func (e *dgraphEngine) ensureEdgeSchema(ctx context.Context, collection string) error {
	e.schemaMu.Lock()
	defer e.schemaMu.Unlock()

	if e.appliedSchemas == nil {
		e.appliedSchemas = make(map[string]bool)
	}

	pred := graphEdgePredicate(collection)
	if e.appliedSchemas[pred] {
		return nil
	}

	schema := fmt.Sprintf(graphEdgeSchema, pred)

	if err := e.retryOnContention(ctx, false, func() error {
		return e.client.Alter(ctx, &api.Operation{Schema: schema})
	}); err != nil {
		return fmt.Errorf("dgraphengine.ensureEdgeSchema: %w", err)
	}

	e.appliedSchemas[pred] = true

	return nil
}

// Compile-time assertions.
var (
	_ metaengine.Engine           = (*dgraphEngine)(nil)
	_ metaengine.MapBackend       = (*dgraphEngine)(nil)
	_ metaengine.CounterBackend   = (*dgraphEngine)(nil)
	_ metaengine.ScanBackend      = (*dgraphEngine)(nil)
	_ metaengine.SetBackend       = (*dgraphEngine)(nil)
	_ metaengine.SearchBackend    = (*dgraphEngine)(nil)
	_ metaengine.MultimapBackend  = (*dgraphEngine)(nil)
	_ metaengine.LogBackend       = (*dgraphEngine)(nil)
	_ metaengine.StreamLogBackend = (*dgraphEngine)(nil)
	_ metaengine.AtomicAppender   = (*dgraphEngine)(nil)
	_ metaengine.Calibratable     = (*dgraphEngine)(nil)
	_ metaengine.TrackerHost      = (*dgraphEngine)(nil)
	_ metaengine.Prober           = (*dgraphEngine)(nil)
	_ metaengine.TransactMeasurer = (*dgraphEngine)(nil)
)
