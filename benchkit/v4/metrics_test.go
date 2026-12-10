package benchkit

import (
	"runtime"
	"testing"
	"time"
)

func TestLatencyCollector_Empty(t *testing.T) {
	t.Parallel()

	lc := NewLatencyCollector(0)
	stats := lc.Stats()

	if stats.Count != 0 {
		t.Errorf("Count = %d, want 0", stats.Count)
	}
}

func TestLatencyCollector_BasicPercentiles(t *testing.T) {
	t.Parallel()

	lc := NewLatencyCollector(1000)

	for i := range 100 {
		lc.Record(time.Duration(i+1) * time.Microsecond)
	}

	stats := lc.Stats()

	if stats.Count != 100 {
		t.Errorf("Count = %d, want 100", stats.Count)
	}

	// For values 1..100µs, P50 should be around 50µs
	if stats.P50 < 40*time.Microsecond || stats.P50 > 60*time.Microsecond {
		t.Errorf("P50 = %v, want ~50µs", stats.P50)
	}

	// P100 should be 100µs
	if stats.P100 != 100*time.Microsecond {
		t.Errorf("P100 = %v, want 100µs", stats.P100)
	}

	// Mean should be ~50.5µs
	expected := time.Duration(int64(50.5 * float64(time.Microsecond)))
	if stats.Mean < expected-time.Microsecond || stats.Mean > expected+time.Microsecond {
		t.Errorf("Mean = %v, want ~%v", stats.Mean, expected)
	}

	// Percentiles should be ordered
	if stats.P50 > stats.P99 {
		t.Error("P50 > P99")
	}
}

func TestLatencyCollector_ReservoirSampling(t *testing.T) {
	t.Parallel()

	maxLen := 100
	lc := NewLatencyCollector(maxLen)

	for i := range 10_000 {
		lc.Record(time.Duration(i+1) * time.Nanosecond)
	}

	stats := lc.Stats()

	if stats.Count != 10_000 {
		t.Errorf("Count = %d, want 10000", stats.Count)
	}

	// The samples slice should be bounded by maxLen
	lc.mu.Lock()
	sampleCount := len(lc.samples)
	lc.mu.Unlock()

	if sampleCount > maxLen {
		t.Errorf("stored samples = %d, want <= %d", sampleCount, maxLen)
	}

	// P100 is the exact maximum, tracked on every Record — not the largest
	// value that happened to survive reservoir sampling.
	if stats.P100 != 10_000*time.Nanosecond {
		t.Errorf("P100 = %v, want exactly 10000ns", stats.P100)
	}

	// Mean should be approximately 5000ns
	if stats.Mean < 4_000*time.Nanosecond || stats.Mean > 6_000*time.Nanosecond {
		t.Errorf("Mean = %v, want ~5000ns", stats.Mean)
	}
}

func TestLatencyCollector_Concurrent(t *testing.T) {
	t.Parallel()

	lc := NewLatencyCollector(10_000)
	done := make(chan struct{})

	for range 10 {
		go func() {
			for range 100 {
				lc.Record(time.Microsecond)
			}

			done <- struct{}{}
		}()
	}

	for range 10 {
		<-done
	}

	stats := lc.Stats()

	if stats.Count != 1000 {
		t.Errorf("Count = %d, want 1000", stats.Count)
	}
}

// TestLatencyCollector_TailSpikeSurvivesReservoir guards the exact-maximum
// contract: a stall recorded early in a long run must appear in P100 even
// though Algorithm R almost certainly evicts it from the retained sample.
// With maxLen=1 over 1M records the spike survives the reservoir with
// probability 1e-6, so the old "P100 = samples[len-1]" implementation would
// report 1µs here essentially always.
func TestLatencyCollector_TailSpikeSurvivesReservoir(t *testing.T) {
	t.Parallel()

	const (
		spike = 5 * time.Second
		base  = time.Microsecond
		total = 1_000_000
	)

	lc := NewLatencyCollector(1)

	for i := range total {
		if i == 1 {
			lc.Record(spike)

			continue
		}

		lc.Record(base)
	}

	stats := lc.Stats()

	if stats.Count != total {
		t.Fatalf("Count = %d, want %d", stats.Count, total)
	}

	if stats.P100 != spike {
		t.Errorf("P100 = %v, want the exact maximum %v", stats.P100, spike)
	}

	if stats.P99 != base {
		t.Errorf("P99 = %v, want %v (tail percentiles stay reservoir estimates)", stats.P99, base)
	}
}

func TestPercentile_SingleElement(t *testing.T) {
	t.Parallel()

	sorted := []time.Duration{42 * time.Microsecond}

	if p := percentile(sorted, 50); p != 42*time.Microsecond {
		t.Errorf("P50 = %v, want 42µs", p)
	}

	if p := percentile(sorted, 99); p != 42*time.Microsecond {
		t.Errorf("P99 = %v, want 42µs", p)
	}
}

func TestPercentile_Empty(t *testing.T) {
	t.Parallel()

	sorted := []time.Duration{}

	if p := percentile(sorted, 50); p != 0 {
		t.Errorf("P50 = %v, want 0", p)
	}
}

// sampleBallast holds a large allocation live for the duration of
// TestResourceSampler_SampleRaisesPeakOnly so the heap growth the test makes
// is what the sampler reads.
var sampleBallast []byte

func TestResourceSampler_PeakNeverBelowBaseline(t *testing.T) {
	t.Parallel()

	rs := newResourceSampler()

	peak, baseline := rs.stopAndSnapshot()

	if peak < baseline.heapAlloc {
		t.Errorf("peak = %d, want >= baseline.heapAlloc %d", peak, baseline.heapAlloc)
	}
}

// TestResourceSampler_SampleRaisesPeakOnly is deliberately sequential: a
// concurrent 32MiB allocation would skew the back-to-back heap readings that
// TestHeapObjectsBytes_MatchesMemStatsHeapAlloc compares.
func TestResourceSampler_SampleRaisesPeakOnly(t *testing.T) {
	// Free the ballast a previous -count iteration left behind before taking
	// the baseline, so a GC during the new allocation cannot reclaim 32MiB
	// that the baseline still counted.
	sampleBallast = nil
	runtime.GC()

	rs := newResourceSampler()

	heapBefore := heapObjectsBytes()

	// Allocate 32 MiB and touch every page so the runtime counts it as live
	// heap objects, then take one sample while it is still alive.
	sampleBallast = make([]byte, 32<<20)
	for i := 0; i < len(sampleBallast); i += 4096 {
		sampleBallast[i] = byte(i)
	}

	rs.sample()

	rs.mu.Lock()
	peakAfterAlloc := rs.peak
	rs.mu.Unlock()

	if peakAfterAlloc < heapBefore+16<<20 {
		t.Errorf(
			"peak = %d, want >= %d (heapBefore %d plus half the 32MiB ballast)",
			peakAfterAlloc,
			heapBefore+16<<20,
			heapBefore,
		)
	}

	// A reading must never lower the peak: plant an impossible value and
	// sample again.
	rs.mu.Lock()
	rs.peak = 1 << 62
	rs.mu.Unlock()

	rs.sample()

	rs.mu.Lock()
	peakAfterFake := rs.peak
	rs.mu.Unlock()

	if peakAfterFake != 1<<62 {
		t.Errorf("peak = %d, want unchanged at %d (a reading never lowers the peak)", peakAfterFake, uint64(1)<<62)
	}

	runtime.KeepAlive(sampleBallast)

	rs.stopAndSnapshot()
}

// TestHeapObjectsBytes_MatchesMemStatsHeapAlloc is sequential so no
// concurrent allocation lands between its two back-to-back heap readings.
func TestHeapObjectsBytes_MatchesMemStatsHeapAlloc(t *testing.T) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	viaMetrics := heapObjectsBytes()

	if viaMetrics == 0 {
		t.Fatal("heapObjectsBytes() = 0, want nonzero")
	}

	if ms.HeapAlloc == 0 {
		t.Fatal("MemStats.HeapAlloc = 0, want nonzero")
	}

	// Both APIs report the same quantity, but back-to-back reads under a
	// concurrent runtime are not bit-identical, so require each value to be
	// at least half of the other.
	if viaMetrics*2 < ms.HeapAlloc || ms.HeapAlloc*2 < viaMetrics {
		t.Errorf(
			"heapObjectsBytes() = %d, MemStats.HeapAlloc = %d, want each at least half the other",
			viaMetrics,
			ms.HeapAlloc,
		)
	}
}
