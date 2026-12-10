package benchkit

import (
	"context"
	"fmt"
	"runtime"
	"sync"
)

func (r *runner) finalizeResult(peakMem uint64, baseline memSnapshot) {
	r.recordLoadEnd()

	r.result.Memory = ResourceStats{
		Before: baseline.heapAlloc,
		After:  peakMem,
	}

	if peakMem > baseline.heapAlloc {
		r.result.Memory.Delta = peakMem - baseline.heapAlloc
	}

	// Resident heap: force GC to flush write-phase temporaries, then measure
	// the settled heap. The delta from baseline is the actual RAM footprint
	// of the stored data, the metric for capacity planning. Both ReadMemStats
	// calls in this function run after the timed region closed (r.endUsage is
	// already taken), so their stop-the-world pause lands in no latency, CPU
	// or usage number of the result.
	runtime.GC()
	runtime.GC()

	var residentStats runtime.MemStats
	runtime.ReadMemStats(&residentStats)

	if residentStats.HeapAlloc >= baseline.heapAlloc {
		r.result.Memory.Resident = residentStats.HeapAlloc - baseline.heapAlloc
	}

	deriveUsage(&r.result, r.startUsage, r.endUsage)

	r.result.Disk.EventBytes = int64(r.result.TotalEvents) * int64(r.gen.MeanSize())

	if r.result.Disk.DatabaseBytes > 0 {
		r.result.Disk.OverheadBytes = r.result.Disk.DatabaseBytes - r.result.Disk.EventBytes
		r.result.Disk.OverheadPct = float64(r.result.Disk.OverheadBytes) /
			float64(r.result.Disk.DatabaseBytes) * 100

		if r.result.Disk.EventBytes > 0 {
			r.result.Disk.WriteAmplification = float64(
				r.result.Disk.DatabaseBytes,
			) / float64(
				r.result.Disk.EventBytes,
			)
		}
	}

	// GC pause metrics: capture final MemStats and compute deltas from baseline.
	var finalStats runtime.MemStats
	runtime.ReadMemStats(&finalStats)

	gc := computeGCMetrics(r.baselineMemStats, finalStats)
	r.result.GCCount = gc.Count
	r.result.GCTotalPause = gc.TotalPause
	r.result.GCMaxPause = gc.MaxPause
	r.result.GCMeanPause = gc.MeanPause

	// Allocation deltas — total heap allocations during the benchmark.
	if finalStats.Mallocs >= r.baselineMemStats.Mallocs {
		r.result.AllocCount = finalStats.Mallocs - r.baselineMemStats.Mallocs
	}

	if finalStats.TotalAlloc >= r.baselineMemStats.TotalAlloc {
		r.result.AllocBytes = finalStats.TotalAlloc - r.baselineMemStats.TotalAlloc
	}

	// Derived metrics — decision-grade rates computed from raw measurements.
	if r.result.TotalEvents > 0 {
		r.result.AllocsPerOp = float64(r.result.AllocCount) / float64(r.result.TotalEvents)
		r.result.BytesPerOp = float64(r.result.AllocBytes) / float64(r.result.TotalEvents)
	}

	if r.result.Duration > 0 {
		r.result.GCPercent = float64(r.result.GCTotalPause) /
			float64(r.result.Duration) * 100
	}

	if r.result.LoadLatency.P50 > 0 {
		r.result.TailRatio = float64(r.result.LoadLatency.P99) /
			float64(r.result.LoadLatency.P50)
	}

	// Write tail uses the TRUE max (WriteLatency.P100, tracked per Record),
	// matching the exact write_max_ns benchstat metric: a reservoir P99 can
	// look tame while the exact max shows the spike an ingestion pipeline
	// actually stalls on.
	if r.result.WriteLatency.P50 > 0 {
		r.result.WriteTailRatio = float64(r.result.WriteLatency.P100) /
			float64(r.result.WriteLatency.P50)
	}

	// The verdict reads everything above, so it is assigned last.
	r.result.Bound = classify(&r.result, r.loadWarnRatio())
	r.auditZeroValues()
}

// auditZeroValues warns when a phase's throughput and its sample count
// disagree. The pair is the most basic sanity check a report can make:
// throughput without samples (or samples without throughput) means a phase's
// accounting broke, and either number would be a lie dressed up as data.
func (r *runner) auditZeroValues() {
	auditPair := func(phase string, stats LatencyStats, throughput float64) {
		switch {
		case stats.Count == 0 && throughput > 0:
			r.warn(fmt.Sprintf(
				"%s reports throughput %.0f ops/s but recorded zero latency samples — inconsistent metrics, trust neither",
				phase,
				throughput,
			))
		case stats.Count > 0 && throughput == 0:
			r.warn(fmt.Sprintf(
				"%s recorded %d latency samples but zero throughput — check phase duration accounting",
				phase,
				stats.Count,
			))
		}
	}

	auditPair("write phase", r.result.WriteLatency, r.result.WriteThroughput)
	auditPair("raw sink phase", r.result.RawSinkLatency, r.result.RawSinkThroughput)
	auditPair("batch write phase", r.result.BatchWriteLatency, r.result.BatchWriteThroughput)
	auditPair(
		"metaengine apply",
		r.result.MetaEngineApplyLatency,
		r.result.MetaEngineApplyThroughput,
	)
}

// newCollector builds a latency collector honoring the runner's Config
// (InterpolatedPercentiles, ReservoirSize). Every phase creates its
// collectors through this so a config knob reaches all of them at once.
// maxLen <= 0 falls back to Config.ReservoirSize, then the library default.
func (r *runner) newCollector(maxLen int) *LatencyCollector {
	if maxLen <= 0 {
		maxLen = r.config.ReservoirSize
	}

	if r.config.InterpolatedPercentiles {
		return NewLatencyCollectorWithOptions(maxLen, WithInterpolatedPercentiles())
	}

	return NewLatencyCollector(maxLen)
}

// runConcurrent runs op for each index in [0, total) using at most
// concurrency goroutines. Returns the first error encountered.
func runConcurrent(
	ctx context.Context,
	total, concurrency int,
	op func(ctx context.Context, idx int) error,
) error {
	if concurrency <= 0 {
		concurrency = 1
	}

	if concurrency > total {
		concurrency = total
	}

	work := make(chan int)
	errCh := make(chan error, 1)

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg      sync.WaitGroup
		errOnce sync.Once
	)

	for range concurrency {
		wg.Go(func() {
			for idx := range work {
				if err := op(cancelCtx, idx); err != nil {
					errOnce.Do(func() { errCh <- err })
					cancel()

					return
				}
			}
		})
	}

	go func() {
		defer close(work)

		for i := range total {
			select {
			case work <- i:
			case <-cancelCtx.Done():
				return
			}
		}
	}()

	wg.Wait()

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}
