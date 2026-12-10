package benchkit

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// writePhase writes events to all streams concurrently and collects
// write latency percentiles plus overall throughput.
func (r *runner) writePhase(ctx context.Context) error {
	coll := r.newCollector(0)

	var totalEvents atomic.Int64

	profile := r.config.Profile
	start := time.Now()

	err := runConcurrent(
		ctx, profile.Streams, r.concurrency,
		func(ctx context.Context, aggIdx int) error {
			return r.writeOneAggregate(ctx, aggIdx, coll, &totalEvents)
		},
	)

	elapsed := time.Since(start)
	r.result.WriteLatency = coll.Stats()
	r.result.TotalEvents = int(totalEvents.Load())

	if elapsed > 0 && err == nil {
		r.result.WriteThroughput = float64(totalEvents.Load()) / elapsed.Seconds()
	}

	if err == nil && !r.config.ReplayOnly {
		r.verifyIntegrity(ctx)
	}

	return err
}

// maxIntegritySamples caps the number of streams verified to keep the check
// fast even for large profiles. Sampling is sufficient — if 20 random streams
// all round-trip correctly, systemic corruption is extremely unlikely.
const maxIntegritySamples = 20

// verifyIntegrity reads back a sample of written streams and verifies:
//   - Event count matches EventsPerStream
//   - Each event's payload decodes to BenchPayload
//   - Version numbers are sequential starting from 1
//
// Failures increment r.result.IntegrityErrors. This catches silent data
// corruption that would otherwise be invisible in latency/throughput metrics.
func (r *runner) verifyIntegrity(ctx context.Context) {
	if r.bundle.EventSource == nil || len(r.refs) == 0 {
		r.warn("integrity check skipped: no EventSource or no streams written")

		return
	}

	sampleCount := min(len(r.refs), maxIntegritySamples)

	expected := r.config.Profile.EventsPerStream

	for i := range sampleCount {
		if ctx.Err() != nil {
			return
		}

		ref := r.refs[i]

		events, err := r.bundle.EventSource.Load(ctx, ref)
		if err != nil {
			r.result.IntegrityErrors++

			continue
		}

		if len(events) != expected {
			r.result.IntegrityErrors++

			continue
		}

		for j, evt := range events {
			if _, err := event.DecodePayloadAuto[BenchPayload](evt); err != nil {
				r.result.IntegrityErrors++

				break
			}

			want := event.Version(uint(j + 1))
			if evt.Version() != want {
				r.result.IntegrityErrors++

				break
			}
		}
	}
}

func (r *runner) writeOneAggregate(
	ctx context.Context,
	aggIdx int,
	coll *LatencyCollector,
	total *atomic.Int64,
) error {
	ref := r.refs[aggIdx]
	aggID := r.aggIDs[aggIdx]
	profile := r.config.Profile

	var version event.Version

	written := 0

	for written < profile.EventsPerStream {
		if ctx.Err() != nil {
			return nil //nolint:nilerr // ctx done; graceful skip
		}

		batchSize := min(profile.BatchSize, profile.EventsPerStream-written)

		events, err := r.createBatch(aggID, version, batchSize)
		if err != nil {
			return err
		}

		start := time.Now()

		if err := r.bundle.EventSink.Save(ctx, ref, events, version); err != nil {
			return err
		}

		coll.Record(time.Since(start))

		version = version.Add(uint(batchSize))
		written += batchSize
		total.Add(int64(batchSize))
	}

	return nil
}

func (r *runner) createBatch(
	aggID id.StreamID,
	version event.Version,
	batchSize int,
) ([]event.Event, error) {
	events := make([]event.Event, batchSize)

	for j := range batchSize {
		evt, err := event.New(
			benchEventType, aggID, benchStreamType,
			version.Add(uint(j+1)), r.gen.Payload(),
			event.WithCodec(r.codec),
		)
		if err != nil {
			return nil, err
		}

		events[j] = evt
	}

	return events, nil
}

// phaseStep holds one benchmark phase entry with its skip flag and handler.
type phaseStep struct {
	skip  bool
	code  string
	msg   string
	phase func(context.Context) error
}

// phaseSteps returns the ordered list of benchmark phases with their skip
// flags resolved from the current config. Extracted from runPhases so
// countActivePhases can share the same definitions.
func (r *runner) phaseSteps() []phaseStep {
	return []phaseStep{
		{r.config.ReplayOnly, "benchkit.write_phase", "write phase", r.writePhase},
		{
			r.config.ReplayOnly || r.config.SkipBatchWrite,
			"benchkit.batch_write_phase",
			"batch write phase",
			r.batchWritePhase,
		},
		{r.config.SkipReads, "benchkit.read_phase", "read phase", r.readPhase},
		{
			r.config.SkipReads,
			"benchkit.versioned_read_phase",
			"versioned read phase",
			r.versionedReadPhase,
		},
		{
			r.config.SkipReadModels,
			"benchkit.read_model_phase",
			"read model phase",
			r.readModelPhase,
		},
		{
			r.config.SkipProjections,
			"benchkit.projection_phase",
			"projection phase",
			r.projectionPhase,
		},
		{
			r.config.SkipProjections,
			"benchkit.checkpoint_phase",
			"checkpoint phase",
			r.checkpointPhase,
		},
		{
			r.config.SkipMixed || r.config.ReplayOnly, "benchkit.mixed_workload",
			"mixed workload phase", r.mixedWorkloadPhase,
		},
		{
			r.config.ReplayOnly || r.config.SkipJourney,
			"benchkit.journey_phase",
			"journey phase",
			r.journeyPhase,
		},
		{r.config.SkipQuery, "benchkit.query_phase", "query phase", r.queryPhase},
		{
			r.config.ReplayOnly || r.config.SkipSnapshot,
			"benchkit.snapshot_phase",
			"snapshot phase",
			r.snapshotPhase,
		},
		{
			r.config.SkipMetaEngine,
			"benchkit.metaengine_phase",
			"metaengine phase",
			r.metaEnginePhase,
		},
		{
			r.config.ReplayOnly || r.config.SkipRawSink,
			"benchkit.raw_sink_phase",
			"raw sink phase",
			r.rawSinkPhase,
		},
	}
}
