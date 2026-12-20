package metaengine

import (
	"context"
	"errors"
	"fmt"
)

// The complete-at-add proof of a shadow engine (the rule behind
// [ReplicationStatus.Complete]) has two legs. The EventLog cannot carry it: the
// log lives in memory, so a store that restarts against a primary which kept
// its data starts with an empty log while the primary still holds records
// (GitHub issue #188). A shadow misses nothing only when
//
//  1. no record was applied through this store since it was planned (the
//     workload meter counts every apply and is never reset), and
//  2. no active engine held a record of a collection the store registered on
//     it when the engines were read.
//
// The durable leg reads engines, so it runs before the lock section that
// registers the replicator: an engine read under the store write lock can
// wait for the connection an in-flight batch transaction holds while the
// batch's next event waits for that lock. The in-memory leg closes the gap
// this leaves: an apply counts before it takes the read lock, so reading the
// meter inside the lock section sees every apply that began since the
// engines were read.

// provenCompleteAtAdd finishes the complete-at-add proof inside the lock
// section that registers the shadow: the active engines held no record when
// they were read, and no apply began before this lock section. The caller
// must hold s.mu (write).
func (s *Store) provenCompleteAtAdd(activeSideEmpty bool) bool {
	return activeSideEmpty && !s.appliedSincePlan()
}

// appliedSincePlan reports whether a record was applied through this store
// since it was planned. The meter counts an apply before it dispatches, so a
// failed apply counts as well, which only makes the proof stricter.
func (s *Store) appliedSincePlan() bool {
	return s.meter != nil && s.meter.writes() > 0
}

// writes returns the number of records applied through the store since it was
// planned. It is never reset: appliedSincePlan reads it.
func (m *workloadMeter) writes() int64 { return m.writeCount.Load() }

// recordHolding is an active engine's answer to whether it holds a record of
// the collections the store registered on it.
type recordHolding int

const (
	// holdingNone: every collection was read and none holds a record.
	holdingNone recordHolding = iota
	// holdingSome: a collection holds a record.
	holdingSome
	// holdingUnanswerable: no read capability says whether a collection holds
	// a record, and none that could be read holds one.
	holdingUnanswerable
	// holdingUnreadable: a read failed, which proves nothing either way.
	holdingUnreadable
)

// recordProbe pairs an active engine with the collections the store planned on it.
type recordProbe struct {
	engine      Engine
	collections []plannedCollection
}

// plannedCollection names a collection and the ADT that decides how it is read.
type plannedCollection struct {
	name string
	adt  ADT
}

// activeSideHoldsNoRecord is the durable leg: true when no active (routable)
// engine held a record of the store's collections when they were read. The
// answers are combined by [nothingHeld].
func (s *Store) activeSideHoldsNoRecord(ctx context.Context) bool {
	probes := s.activeRecordProbes()
	holdings := make([]recordHolding, 0, len(probes))

	for _, probe := range probes {
		holdings = append(holdings, probe.recordHolding(ctx))
	}

	return nothingHeld(holdings)
}

// nothingHeld combines the active engines' answers into the durable leg. A
// record found anywhere ends the proof, and so does a failed read. An engine
// that cannot answer counts as empty only when no engine can answer.
func nothingHeld(holdings []recordHolding) bool {
	answered, unanswerable := 0, 0

	for _, holding := range holdings {
		switch holding {
		case holdingSome, holdingUnreadable:
			return false
		case holdingNone:
			answered++
		case holdingUnanswerable:
			unanswerable++
		}
	}

	return unanswerable == 0 || answered == 0
}

// activeRecordProbes lists every active engine with the collections the store
// planned on it, a consistent snapshot taken under the store read lock.
func (s *Store) activeRecordProbes() []recordProbe {
	s.mu.RLock()
	defer s.mu.RUnlock()

	probes := make([]recordProbe, 0, len(s.engines))

	for _, eng := range s.engines {
		name := eng.Profile().Name
		if !s.roleOfNameLocked(name).routable() {
			continue
		}

		probe := recordProbe{engine: eng}

		for _, qname := range sortedQueryNames(s.queries) {
			meta := s.queries[qname]
			if planned := meta.QueryEngine(); planned != nil && planned.Profile().Name == name {
				probe.collections = append(probe.collections, plannedCollection{
					name: meta.QueryName(), adt: meta.QueryADT(),
				})
			}
		}

		probes = append(probes, probe)
	}

	return probes
}

// recordHolding asks the engine about every collection of the probe. A
// collection that holds a record ends the question and a failed read leaves
// it unreadable; a collection without a read capability leaves the engine
// unanswerable unless a later collection holds a record.
func (p recordProbe) recordHolding(ctx context.Context) recordHolding {
	state := holdingNone

	for _, collection := range p.collections {
		holds, err := collectionHoldsRecord(ctx, p.engine, collection)
		switch {
		case err != nil && !errors.Is(err, errRecordProbeUnsupported):
			return holdingUnreadable
		case err != nil:
			state = holdingUnanswerable
		case holds:
			return holdingSome
		}
	}

	return state
}

// errRecordProbeUnsupported reports that the engine has no read capability
// able to say whether a collection holds a record.
var errRecordProbeUnsupported = errors.New("no read capability answers whether the collection holds a record")

// collectionHoldsRecord reports whether the engine holds a record of the
// collection, with one bounded read served by the capability of its ADT: a
// single row for maps, the last entry for logs, the counter keys for counters
// (the only read CounterBackend offers) and the embedding count for vectors.
// An ADT without such a read answers [errRecordProbeUnsupported]: the engine
// could hold records there that this store cannot see.
func collectionHoldsRecord(
	ctx context.Context,
	eng Engine,
	collection plannedCollection,
) (bool, error) {
	switch collection.adt {
	case ADTMap, ADTSortedMap:
		return mapHoldsRecord(ctx, eng, collection.name)
	case ADTCounter:
		return counterHoldsRecord(ctx, eng, collection.name)
	case ADTLog:
		return logHoldsRecord(ctx, eng, collection.name)
	case ADTVector:
		return vectorHoldsRecord(ctx, eng, collection.name)
	default:
		return false, errRecordProbeUnsupported
	}
}

// mapHoldsRecord reads a single row of a map collection.
func mapHoldsRecord(ctx context.Context, eng Engine, collection string) (bool, error) {
	sb, ok := eng.(ScanBackend)
	if !ok {
		return false, errRecordProbeUnsupported
	}

	rows, err := sb.MapScan(ctx, collection, nil, nil, nil, 1)

	return len(rows.Items) > 0, probeError(collection, err)
}

// counterHoldsRecord reads the counter keys of a counter collection.
func counterHoldsRecord(ctx context.Context, eng Engine, collection string) (bool, error) {
	cb, ok := eng.(CounterBackend)
	if !ok {
		return false, errRecordProbeUnsupported
	}

	counts, err := cb.CounterGet(ctx, collection)

	return len(counts) > 0, probeError(collection, err)
}

// logHoldsRecord reads the last entry of a log collection.
func logHoldsRecord(ctx context.Context, eng Engine, collection string) (bool, error) {
	lb, ok := eng.(LogBackend)
	if !ok {
		return false, errRecordProbeUnsupported
	}

	entries, err := lb.LogTail(ctx, collection, 1)

	return len(entries) > 0, probeError(collection, err)
}

// vectorHoldsRecord reads the embedding count of a vector collection.
func vectorHoldsRecord(ctx context.Context, eng Engine, collection string) (bool, error) {
	counter, ok := eng.(VectorCounter)
	if !ok {
		return false, errRecordProbeUnsupported
	}

	count, err := counter.VectorCount(ctx, collection)

	return count > 0, probeError(collection, err)
}

// probeError wraps a failed read with the collection it read; nil stays nil.
func probeError(collection string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("metaengine: read the records of collection %s: %w", collection, err)
}
