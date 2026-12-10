package benchkit

import (
	"context"
	"testing"
	"time"
)

// Run executes a benchmark against one backend and returns the result.
//
// The factory is called once to create the Bundle. All phases (write, read,
// read-model, projection, durability) run against that same Bundle. The Bundle
// is closed automatically after the run. When Warmup > 0, the factory is called
// a second time for a throwaway warmup Bundle that never pollutes measurement.
//
// When Config.Repeat > 1, the benchmark runs N times. Each repeat calls
// factory() fresh, so for in-memory backends each run is fully isolated.
// For persistent backends (SQLite file, Pebble directory), the factory opens
// the same path — meaning later repeats inherit earlier runs' data. To ensure
// isolation with persistent backends, provide a factory that creates a unique
// path per call (e.g., using a temp dir with a unique suffix).
// The returned Result holds the median run's full metrics, annotated with
// min/max throughput across all N runs plus cross-run dispersion for every
// measured metric (Result.MetricVariation). Callers that need the individual
// runs — for example to emit per-run benchstat samples — should call
// [RunRepeated] instead.
func Run(ctx context.Context, config Config, factory Factory) (*Result, error) {
	if config.Repeat > 1 {
		repeated, err := RunRepeated(ctx, config, factory)
		if err != nil {
			return nil, err
		}

		return repeated.Median, nil
	}

	if err := config.validate(); err != nil {
		return nil, err
	}

	return newRunner(config, factory).run(ctx)
}

// Compare executes the same benchmark against multiple backends and returns
// a map of backend name to Result. Each backend gets a fresh Bundle.
//
// Backends whose factory returns an error are included in the result map with
// a zero-valued Result containing the error message — they do not abort the
// comparison.
func Compare(
	ctx context.Context,
	config Config,
	factories map[string]Factory,
) (map[string]*Result, error) {
	results := make(map[string]*Result, len(factories))

	for name, factory := range factories {
		cfg := config
		cfg.Backend = name

		result, err := Run(ctx, cfg, factory)
		if err != nil {
			results[name] = &Result{
				Backend:   name,
				Profile:   cfg.Profile.Name,
				Timestamp: time.Now(),
				Error:     err.Error(),
			}

			continue
		}

		results[name] = result
	}

	return results, nil
}

// RunSuite runs a single benchkit benchmark and reports key metrics via
// b.ReportMetric. Use from a testing.B function to integrate benchkit
// benchmarks into the standard Go benchmark suite (go test -bench=).
//
// The function runs the benchmark once (not b.N iterations — each run is
// a full write+read+project workload). For multiple samples, use
// [RunSuiteRepeated] or go test -count=N.
//
// Example:
//
//	func BenchmarkBenchkitSuite_Memory(b *testing.B) {
//	    benchkit.RunSuite(b, benchkit.Config{
//	        Profile: benchkit.ProfileSmall,
//	    }, func() (*stack.Bundle, error) {
//	        return memory.New()
//	    })
//	}
//
// Run with: go test -bench=BenchmarkBenchkitSuite -benchtime=1x ./stack/bench/...
func RunSuite(b *testing.B, config Config, factory Factory) {
	b.Helper()

	ctx, cancel := context.WithTimeout(b.Context(), 30*time.Minute)
	defer cancel()

	result, err := Run(ctx, config, factory)
	if err != nil {
		b.Fatalf("benchkit.Run: %v", err)
	}

	reportSuiteResult(b, result)
}

// RunSuiteRepeated is the [RunSuite] variant for statistically honest
// benchmarks: it runs the workload Config.Repeat times (minimum 2; below
// that it delegates to the single-run [RunSuite]) and, on top of the median
// run's metrics, reports every metric's cross-run coefficient of variation
// as a "<metric>_cov%" custom metric. A go test -count run of these lines
// gives benchstat both the medians AND their dispersion, so a CI gate can
// refuse to judge a benchmark whose CoV says the machine was too loud.
// Noisy metrics (CoV >= [VariationThreshold]) are also surfaced via b.Log
// for -v runs.
func RunSuiteRepeated(b *testing.B, config Config, factory Factory) {
	b.Helper()

	if config.Repeat < 2 {
		RunSuite(b, config, factory)

		return
	}

	ctx, cancel := context.WithTimeout(b.Context(), 30*time.Minute)
	defer cancel()

	repeated, err := RunRepeated(ctx, config, factory)
	if err != nil {
		b.Fatalf("benchkit.RunRepeated: %v", err)
	}

	reportSuiteResult(b, repeated.Median)

	for _, v := range repeated.Median.MetricVariation {
		b.ReportMetric(v.CoV*100, v.Name+"_cov%")

		if !v.Reliable {
			b.Logf("NOISY metric %s: CoV=%.1f%% >= %.0f%% (not decision-grade at %d runs)",
				v.Name, v.CoV*100, VariationThreshold*100, len(repeated.Runs))
		}
	}
}

// reportSuiteResult surfaces a Result's key metrics through testing.B's
// custom-metric channel so `go test -bench` output carries them and
// benchstat can consume the result directly.
func reportSuiteResult(b *testing.B, result *Result) {
	b.Helper()

	b.ReportMetric(result.WriteThroughput, "events/sec")
	b.ReportMetric(float64(result.WriteLatency.P50.Nanoseconds()), "ns/write-p50")
	b.ReportMetric(float64(result.WriteLatency.P99.Nanoseconds()), "ns/write-p99")

	if result.RawSinkThroughput > 0 {
		b.ReportMetric(result.RawSinkThroughput, "raw_sink_events/sec")
		b.ReportMetric(float64(result.RawSinkLatency.P50.Nanoseconds()), "ns/raw-sink-p50")
		b.ReportMetric(float64(result.RawSinkLatency.P99.Nanoseconds()), "ns/raw-sink-p99")
	}

	b.ReportMetric(float64(result.LoadLatency.P50.Nanoseconds()), "ns/load-p50")
	b.ReportMetric(float64(result.LoadLatency.P99.Nanoseconds()), "ns/load-p99")

	if result.ReadAllTime > 0 {
		b.ReportMetric(float64(result.ReadAllTime.Nanoseconds()), "ns/readall")
	}

	if result.ReadFromTime > 0 {
		b.ReportMetric(float64(result.ReadFromTime.Nanoseconds()), "ns/readfrom")
	}

	if result.ProjectionEvents > 0 {
		b.ReportMetric(float64(result.ProjectionEvents), "projection-events")
	}

	if result.RecoveryTime > 0 {
		b.ReportMetric(float64(result.RecoveryTime.Nanoseconds()), "ns/recovery")
	}

	// Evidence-grade metrics — surface GC pressure, allocation cost, and tail risk
	if result.GCCount > 0 {
		b.ReportMetric(float64(result.GCCount), "gc-cycles")
		b.ReportMetric(float64(result.GCMaxPause.Nanoseconds()), "ns/gc-max-pause")
		b.ReportMetric(result.GCPercent, "gc-percent")
	}

	if result.AllocsPerOp > 0 {
		b.ReportMetric(result.AllocsPerOp, "allocs/op")
		b.ReportMetric(result.BytesPerOp, "B/op")
	}

	if result.TailRatio > 0 {
		b.ReportMetric(result.TailRatio, "tail-ratio")
	}

	if result.WriteTailRatio > 0 {
		b.ReportMetric(result.WriteTailRatio, "write-tail-ratio")
	}

	if result.PeakRSSBytes > 0 {
		b.ReportMetric(result.CPUShare, "cpu-share")
		b.ReportMetric(result.SysShare, "sys-share")
		b.ReportMetric(float64(result.PeakRSSBytes), "B/peak-rss")
	}

	if result.ColdReadLatency.Count > 0 {
		b.ReportMetric(float64(result.ColdReadLatency.P99.Nanoseconds()), "ns/cold-read-p99")
	}

	if result.Disk.WriteAmplification > 0 {
		b.ReportMetric(result.Disk.WriteAmplification, "write-amp")
	}

	if result.IntegrityErrors > 0 {
		b.ReportMetric(float64(result.IntegrityErrors), "integrity-errors")
		b.Fatalf(
			"integrity check failed: %d events failed read-back verification",
			result.IntegrityErrors,
		)
	}

	if result.MetaEngineApplyLatency.Count > 0 {
		b.ReportMetric(float64(result.MetaEngineScanLatency.P99.Nanoseconds()), "ns/me-scan-p99")
		b.ReportMetric(
			float64(result.MetaEnginePointReadLatency.P99.Nanoseconds()),
			"ns/me-point-p99",
		)
		b.ReportMetric(result.MetaEngineApplyConcurrent, "me-events/sec-concurrent")

		if result.MetaEngineSQLiteScanLatency.Count > 0 {
			b.ReportMetric(
				float64(result.MetaEngineSQLiteScanLatency.P99.Nanoseconds()),
				"ns/me-sqlite-scan-p99",
			)
			b.ReportMetric(
				float64(result.MetaEngineSQLitePointReadLatency.P99.Nanoseconds()),
				"ns/me-sqlite-point-p99",
			)
			b.ReportMetric(result.MetaEngineSQLiteApplyThroughput, "me-sqlite-events/sec")
		}
	}
}
