package benchkit

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// batchWritePhase benchmarks AppendBatch throughput for multi-event writes.
// Batch writes are a fundamentally different performance profile from single
// Save calls — backends may batch-fsync, amortize transaction overhead, or
// use copy-on-write optimizations that only apply to multi-event transactions.
func (r *runner) batchWritePhase(ctx context.Context) error {
	if r.skipPhase(ctx, "batch write phase", "bundle has no EventSink", r.bundle.EventSink != nil) {
		return nil
	}

	sink := r.bundle.EventSink
	profile := r.config.Profile

	batchSize := min(profile.EventsPerStream, maxBatchSize)
	if batchSize < 2 {
		r.warn("batch write phase: skipped (profile has < 2 events per stream)")

		return nil
	}

	sampleCount := min(maxBatchSamples, 20)
	coll := r.newCollector(0)
	totalEvents := 0
	startAll := time.Now()

	for range sampleCount {
		if ctx.Err() != nil {
			break
		}

		aggID := id.NewStreamID()
		ref := id.NewStreamRef(benchStreamType, aggID)

		events := make([]event.Event, 0, batchSize)
		for j := range batchSize {
			evt, err := event.New(
				benchEventType, aggID, benchStreamType,
				event.Version(j+1), r.gen.Payload(),
				event.WithCodec(r.codec),
			)
			if err != nil {
				return fmt.Errorf("create batch event: %w", err)
			}

			events = append(events, evt)
		}

		start := time.Now()
		err := sink.AppendBatch(ctx, ref, events)

		coll.Record(time.Since(start))

		if err != nil {
			return err
		}

		totalEvents += len(events)
	}

	elapsed := time.Since(startAll).Seconds()
	if elapsed > 0 && totalEvents > 0 {
		r.result.BatchWriteThroughput = float64(totalEvents) / elapsed
	}

	r.result.BatchWriteLatency = coll.Stats()

	return nil
}

const (
	maxBatchSize    = 50
	maxBatchSamples = 20
)

// rawSinkPhase pre-builds all events and then times only EventSink.Save,
// isolating backend write capacity from event generation and encoding overhead.
// Uses the main bundle but writes to SEPARATE stream IDs so it does not
// conflict with the write phase's streams.
//
// Boundary: the timed region starts at the first Save call and ends after the
// last Save returns. Event creation, payload generation, codec encoding, ID
// generation, and metadata construction are all performed BEFORE timing begins.
// This produces RawSinkLatency and RawSinkThroughput — the pure storage cost.
//
// Note: raw sink events are written to the same store and will appear in the
// journal. They are NOT counted in Result.TotalEvents (which reflects only
// the write phase). Tests that assert journal contents or replay event counts
// should set Config.SkipRawSink = true.
func (r *runner) rawSinkPhase(ctx context.Context) error {
	if r.skipPhase(ctx, "raw sink phase", "bundle has no EventSink", r.bundle.EventSink != nil) {
		return nil
	}

	profile := r.config.Profile

	// Separate stream IDs for raw sink measurement.
	rawIDs := make([]id.StreamID, profile.Streams)
	rawRefs := make([]id.StreamRef, profile.Streams)

	for i := range profile.Streams {
		rawIDs[i] = id.NewStreamID()
		rawRefs[i] = id.NewStreamRef(benchStreamType, rawIDs[i])
	}

	// Pre-build all events (not timed).
	type prebuiltBatch struct {
		ref     id.StreamRef
		events  []event.Event
		version event.Version
	}

	allBatches := make([][]prebuiltBatch, profile.Streams)

	for i := range profile.Streams {
		var version event.Version

		written := 0

		for written < profile.EventsPerStream {
			batchSize := min(profile.BatchSize, profile.EventsPerStream-written)

			events, err := r.createBatch(rawIDs[i], version, batchSize)
			if err != nil {
				return err
			}

			allBatches[i] = append(allBatches[i], prebuiltBatch{
				ref:     rawRefs[i],
				events:  events,
				version: version,
			})

			version = version.Add(uint(batchSize))
			written += batchSize
		}
	}

	// Time only the Save calls.
	coll := r.newCollector(0)

	var totalEvents atomic.Int64

	start := time.Now()

	err := runConcurrent(
		ctx, profile.Streams, r.concurrency,
		func(ctx context.Context, aggIdx int) error {
			for _, batch := range allBatches[aggIdx] {
				startSave := time.Now()

				if err := r.bundle.EventSink.Save(
					ctx,
					batch.ref,
					batch.events,
					batch.version,
				); err != nil {
					return err
				}

				coll.Record(time.Since(startSave))
				totalEvents.Add(int64(len(batch.events)))
			}

			return nil
		},
	)

	elapsed := time.Since(start)
	r.result.RawSinkLatency = coll.Stats()

	if elapsed > 0 && err == nil {
		r.result.RawSinkThroughput = float64(totalEvents.Load()) / elapsed.Seconds()
	}

	// Context cancellation during raw sink is not fatal — the main phases
	// still produced their measurements.
	if ctx.Err() != nil {
		return nil //nolint:nilerr // ctx done; not fatal
	}

	return err
}
