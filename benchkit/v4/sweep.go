package benchkit

import (
	"context"
	"fmt"
	"io"
	"runtime"
	"sort"
	"strings"
)

// SweepResult holds the result of a single scaling-sweep data point.
type SweepResult struct {
	Parameter string  `json:"parameter"`
	Value     int     `json:"value"`
	Result    *Result `json:"result"`
}

// ScalingSweep runs a benchmark for each value in values, applying modifier
// to a fresh copy of base before each run. Returns one SweepResult per value,
// in the same order as values. Failed runs have a non-empty Result.Error.
//
// base.Repeat is honored per data point: with Repeat > 1 each point is the
// median of its own repeats (Result.RepeatCount/RepeatCoV carry the
// dispersion) so a sweep can judge its own reliability.
//
// For GOMAXPROCS sweeps, the modifier must call runtime.GOMAXPROCS and the
// caller is responsible for restoring the original value (or use
// GOMAXPROCSSweep which handles this automatically).
func ScalingSweep(
	ctx context.Context,
	base Config,
	factory Factory,
	parameter string,
	values []int,
	modifier func(cfg *Config, v int),
) []SweepResult {
	results := make([]SweepResult, len(values))

	for i, v := range values {
		cfg := base
		modifier(&cfg, v)

		r, runErr := Run(ctx, cfg, factory)
		if r == nil {
			// Run failed before producing a Result (bad config, factory error,
			// cancelled context). Synthesize a stub so PrintSweep and other
			// callers see a FAILED row instead of nil-dereferencing.
			msg := "benchmark run failed"
			if runErr != nil {
				msg = runErr.Error()
			}

			r = &Result{Error: msg}
		}

		results[i] = SweepResult{
			Parameter: parameter,
			Value:     v,
			Result:    r,
		}
	}

	return results
}

// GOMAXPROCSSweep runs a benchmark at each GOMAXPROCS setting.
// The original GOMAXPROCS is restored after the sweep.
// NOT safe for parallel execution — GOMAXPROCS is a global setting.
func GOMAXPROCSSweep(
	ctx context.Context,
	base Config,
	factory Factory,
	procs []int,
) []SweepResult {
	prev := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(prev)

	return ScalingSweep(ctx, base, factory, "gomaxprocs", procs,
		func(_ *Config, v int) {
			runtime.GOMAXPROCS(v)
		})
}

// WorkerSweep runs a benchmark at each worker-count (Concurrency) setting.
func WorkerSweep(
	ctx context.Context,
	base Config,
	factory Factory,
	workers []int,
) []SweepResult {
	return ScalingSweep(ctx, base, factory, "workers", workers,
		func(cfg *Config, v int) {
			cfg.Concurrency = v
		})
}

// BatchSizeSweep runs a benchmark at each batch-size setting.
func BatchSizeSweep(
	ctx context.Context,
	base Config,
	factory Factory,
	sizes []int,
) []SweepResult {
	return ScalingSweep(ctx, base, factory, "batchSize", sizes,
		func(cfg *Config, v int) {
			cfg.Profile.BatchSize = v
		})
}

// StreamLengthSweep runs a benchmark at each events-per-stream setting.
// The total event count changes with each value, so throughput numbers
// are NOT directly comparable across data points — use latency percentiles
// and per-event overhead instead.
func StreamLengthSweep(
	ctx context.Context,
	base Config,
	factory Factory,
	lengths []int,
) []SweepResult {
	return ScalingSweep(ctx, base, factory, "streamLength", lengths,
		func(cfg *Config, v int) {
			cfg.Profile.EventsPerStream = v
		})
}

// PrintSweep writes a scaling-sweep comparison table with evidence-grade columns.
// When the sweep ran with Config.Repeat > 1 (each data point internally
// repeated), a CoV column shows the cross-run throughput coefficient of
// variation per point — a sweep number whose CoV is high is a coin flip,
// not a scaling verdict. Thrput, Speedup and OnCPU close every row, and a
// Saturation line under the table names where scaling stopped.
func PrintSweep(w io.Writer, results []SweepResult) {
	if len(results) == 0 {
		return
	}

	param := results[0].Parameter
	withCoV := sweepHasRepeats(results)

	header := fmt.Sprintf(
		"%-10s %10s %10s %10s %10s %10s %8s %8s %10s %8s %6s",
		param, "WriteP50", "WriteP99", "LoadP50", "GCMaxPau", "Allocs/op", "WrtAmp", "Heap",
		"Thrput", "Speedup", "OnCPU",
	)
	if withCoV {
		header += "     CoV"
	}

	fmt.Fprintf(w, "\n%s Sweep\n", TitleCase(param))
	fmt.Fprintln(w, strings.Repeat("=", len(header)))

	fmt.Fprintln(w, header)
	fmt.Fprintln(w, strings.Repeat("-", len(header)))

	// base is the first successful point's throughput, set after that point is printed, so it shows "-" itself.
	base, haveBase := 0.0, false

	for _, sweepResult := range results {
		r := sweepResult.Result
		if r == nil {
			fmt.Fprintf(w, "%-10d %s\n", sweepResult.Value, "FAILED: no result")

			continue
		}

		if r.Error != "" {
			fmt.Fprintf(w, "%-10d %s\n", sweepResult.Value, "FAILED: "+Truncate(r.Error, 50))

			continue
		}

		wrtAmp := "-"
		if r.Disk.WriteAmplification > 0 {
			wrtAmp = fmt.Sprintf("%.1fx", r.Disk.WriteAmplification)
		}

		allocsOp := "-"
		if r.AllocsPerOp > 0 {
			allocsOp = formatFloat(r.AllocsPerOp)
		}

		thrput, speedup := "-", "-"
		if r.WriteThroughput > 0 {
			thrput = formatFloat(r.WriteThroughput)
		}

		if r.WriteThroughput > 0 && base > 0 {
			speedup = fmt.Sprintf("%.1fx", r.WriteThroughput/base)
		}

		if !haveBase {
			base, haveBase = r.WriteThroughput, true
		}

		fmt.Fprintf(
			w, "%-10d %10s %10s %10s %10s %10s %8s %8s %10s %8s %6s",
			sweepResult.Value,
			roundDuration(r.WriteLatency.P50),
			roundDuration(r.WriteLatency.P99),
			roundDuration(r.LoadLatency.P50),
			dashIfZero(r.GCMaxPause),
			allocsOp,
			wrtAmp,
			formatBytes(r.Memory.After),
			thrput,
			speedup,
			fmtCPUShare(r),
		)

		if withCoV {
			fmt.Fprintf(w, " %7s", fmtCoVPercent(r.RepeatCoV))
		}

		fmt.Fprintln(w)
	}

	printSaturation(w, param, results)

	fmt.Fprintln(w)
}

// sweepHasRepeats reports whether any sweep point carries repeat dispersion.
func sweepHasRepeats(results []SweepResult) bool {
	for _, sr := range results {
		if sr.Result != nil && sr.Result.RepeatCount > 1 {
			return true
		}
	}

	return false
}

// fmtCoVPercent renders a coefficient of variation as a percent string,
// "-" when there is no dispersion data (single-run point).
func fmtCoVPercent(cov float64) string {
	if cov <= 0 {
		return "-"
	}

	return fmt.Sprintf("%.1f%%", cov*100)
}

// fmtCPUShare renders the on-CPU share as a whole-number percent, "-" without a usage snapshot.
func fmtCPUShare(r *Result) string {
	if r.PeakRSSBytes == 0 {
		return "-"
	}

	return fmt.Sprintf("%.0f%%", r.CPUShare*100)
}

// saturationGain is the gain a step must exceed to still count as scaling; provisional.
const saturationGain = 0.10

// saturatingStep returns the successful points that carry a write throughput,
// in ascending parameter order, and stop: the index of the first one that
// gained no more than saturationGain over the point before it, 0 when every step gained more.
func saturatingStep(results []SweepResult) (points []SweepResult, stop int) {
	points = make([]SweepResult, 0, len(results))

	for _, sr := range results {
		if sr.Result != nil && sr.Result.Error == "" && sr.Result.WriteThroughput > 0 {
			points = append(points, sr)
		}
	}

	points = SortedSweepResults(points)

	for i := 1; i < len(points); i++ {
		// The slack absorbs float rounding: 100 to 110 is a gain of exactly saturationGain.
		prev, cur := points[i-1].Result.WriteThroughput, points[i].Result.WriteThroughput
		if (cur-prev)/prev <= saturationGain+1e-9 {
			return points, i
		}
	}

	return points, 0
}

// saturationPoint returns the first sweep point, in ascending parameter
// order, whose throughput gained less than 10 percent over the previous
// successful point, together with that point's on-CPU share. ok is false
// when there are fewer than two successful points or no step stayed under
// the gain. Failed points and points without throughput are skipped. Exactly saturationGain counts too.
func saturationPoint(results []SweepResult) (value int, previous int, share float64, ok bool) {
	points, stop := saturatingStep(results)
	if stop == 0 {
		return 0, 0, 0, false
	}

	return points[stop].Value, points[stop-1].Value, points[stop].Result.CPUShare, true
}

// printSaturation writes the one-line scaling verdict; fewer than two comparable points print nothing.
func printSaturation(w io.Writer, param string, results []SweepResult) {
	points, stop := saturatingStep(results)
	if len(points) < 2 {
		return
	}

	if stop == 0 {
		fmt.Fprintf(w, "Saturation: not reached, every step gained %.0f%% or more\n", saturationGain*100)

		return
	}

	fmt.Fprintf(w, "Saturation: at %d %s throughput gained under %.0f%% over %d (%s on-CPU there; "+
		"a low share says the points past it wait, a high share says the work itself stopped scaling)\n",
		points[stop].Value, param, saturationGain*100, points[stop-1].Value, fmtCPUShare(points[stop].Result))
}

// WriteSweepJSON serializes sweep results as a JSON array.
func WriteSweepJSON(w io.Writer, results []SweepResult) error {
	type export struct {
		Parameter string  `json:"parameter"`
		Value     int     `json:"value"`
		Result    *Result `json:"result"`
	}

	items := make([]export, len(results))
	for i, sr := range results {
		items[i] = export(sr)
	}

	return writeJSONAny(w, items)
}

// SortedSweepResults returns sweep results sorted by parameter value.
func SortedSweepResults(results []SweepResult) []SweepResult {
	sorted := make([]SweepResult, len(results))
	copy(sorted, results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value < sorted[j].Value
	})

	return sorted
}

// TitleCase returns s with its first character uppercased.
// Exported so sibling packages (cmd/cqrs-bench) can reuse it without
// re-implementing the same 3-line idiom.
func TitleCase(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}
