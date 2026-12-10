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
// not a scaling verdict.
func PrintSweep(w io.Writer, results []SweepResult) {
	if len(results) == 0 {
		return
	}

	param := results[0].Parameter
	withCoV := sweepHasRepeats(results)

	fmt.Fprintf(w, "\n%s Sweep\n", TitleCase(param))
	fmt.Fprintln(w, strings.Repeat("=", 100))

	header := fmt.Sprintf(
		"%-10s %10s %10s %10s %10s %10s %8s %8s",
		param, "WriteP50", "WriteP99", "LoadP50", "GCMaxPau", "Allocs/op", "WrtAmp", "Heap",
	)
	if withCoV {
		header += "     CoV"
	}

	fmt.Fprintln(w, header)
	fmt.Fprintln(w, strings.Repeat("-", len(header)))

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

		fmt.Fprintf(
			w, "%-10d %10s %10s %10s %10s %10s %8s %8s",
			sweepResult.Value,
			roundDuration(r.WriteLatency.P50),
			roundDuration(r.WriteLatency.P99),
			roundDuration(r.LoadLatency.P50),
			dashIfZero(r.GCMaxPause),
			allocsOp,
			wrtAmp,
			formatBytes(r.Memory.After),
		)

		if withCoV {
			fmt.Fprintf(w, " %7s", fmtCoVPercent(r.RepeatCoV))
		}

		fmt.Fprintln(w)
	}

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

func zzOnlyTestProbe() int { return 1 }

func zzDeadProbe() int { return 2 }
