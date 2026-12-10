package benchkit

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestScalingSweep_SynthesizesFailedWhenRunReturnsNil(t *testing.T) {
	t.Parallel()

	// A zero Profile fails Run's validation, so Run returns (nil, err) for every
	// data point without ever invoking the factory. Before the fix, ScalingSweep
	// stored a nil *Result, and any caller reading Result.Error (e.g. PrintSweep)
	// nil-dereferenced it. The fix synthesizes a FAILED stub instead.
	results := ScalingSweep(context.Background(), Config{}, nil,
		"workers", []int{1, 2, 4}, func(cfg *Config, v int) {
			cfg.Concurrency = v
		})

	if len(results) != 3 {
		t.Fatalf("expected 3 sweep results, got %d", len(results))
	}

	for i, r := range results {
		if r.Result == nil {
			t.Fatalf("result %d (%s=%d): Result is nil; expected synthesized FAILED stub",
				i, r.Parameter, r.Value)
		}

		if r.Result.Error == "" {
			t.Errorf("result %d (%s=%d): expected non-empty Error on failed run, got empty",
				i, r.Parameter, r.Value)
		}
	}

	// PrintSweep must not panic on the synthesized FAILED rows.
	var buf bytes.Buffer

	PrintSweep(&buf, results)

	if !strings.Contains(buf.String(), "FAILED") {
		t.Errorf("expected PrintSweep output to mark rows FAILED, got: %s", buf.String())
	}
}

// sweepPoint builds one successful point of a "workers" sweep.
func sweepPoint(value int, throughput float64) SweepResult {
	return SweepResult{
		Parameter: "workers",
		Value:     value,
		Result:    &Result{WriteThroughput: throughput},
	}
}

// sweepCurve builds a "workers" sweep at values 1..n with the given throughputs.
func sweepCurve(throughputs ...float64) []SweepResult {
	points := make([]SweepResult, len(throughputs))

	for i, throughput := range throughputs {
		points[i] = sweepPoint(i+1, throughput)
	}

	return points
}

// sweepFailure builds one failed point of a "workers" sweep.
func sweepFailure(value int) SweepResult {
	return SweepResult{Parameter: "workers", Value: value, Result: &Result{Error: "boom"}}
}

// sweepLines prints a sweep table and returns its lines.
func sweepLines(t *testing.T, results []SweepResult) []string {
	t.Helper()

	var buf bytes.Buffer

	PrintSweep(&buf, results)

	return strings.Split(buf.String(), "\n")
}

// sweepCells returns the whitespace-separated cells of the row printing value.
func sweepCells(t *testing.T, lines []string, value int) []string {
	t.Helper()

	for _, line := range lines {
		if strings.HasPrefix(line, fmt.Sprintf("%-10d ", value)) {
			return strings.Fields(line)
		}
	}

	t.Fatalf("no row for workers=%d in:\n%s", value, strings.Join(lines, "\n"))

	return nil
}

// assertRowEnds fails unless the row's last cells are want.
func assertRowEnds(t *testing.T, cells []string, want ...string) {
	t.Helper()

	if got := cells[len(cells)-len(want):]; !slices.Equal(got, want) {
		t.Errorf("row ends with %v, want %v", got, want)
	}
}

// saturationLine returns the one Saturation line of a printed sweep, or "".
func saturationLine(lines []string) string {
	for _, line := range lines {
		if strings.HasPrefix(line, "Saturation:") {
			return line
		}
	}

	return ""
}

// TestSaturationPoint pins the derived saturation verdict: the first point, in
// ascending parameter order, that gained too little over the previous one.
func TestSaturationPoint(t *testing.T) {
	t.Parallel()

	flat := sweepCurve(100, 105, 108)
	flat[1].Result.CPUShare = 0.37

	tests := []struct {
		name      string
		results   []SweepResult
		wantValue int
		wantPrev  int
		wantShare float64
		wantOK    bool
	}{
		{name: "linear curve keeps scaling", results: sweepCurve(100, 200, 300, 400)},
		{
			name:      "flat curve saturates at its second point",
			results:   flat,
			wantValue: 2,
			wantPrev:  1,
			wantShare: 0.37,
			wantOK:    true,
		},
		{name: "two points gaining half keep scaling", results: sweepCurve(100, 150)},
		{
			name:      "a gain of exactly ten percent saturates",
			results:   sweepCurve(100, 110),
			wantValue: 2,
			wantPrev:  1,
			wantOK:    true,
		},
		{
			name:      "a throughput drop saturates",
			results:   sweepCurve(100, 90),
			wantValue: 2,
			wantPrev:  1,
			wantOK:    true,
		},
		{
			name:      "failed points between are skipped",
			results:   []SweepResult{sweepPoint(1, 100), sweepFailure(2), sweepPoint(4, 105)},
			wantValue: 4,
			wantPrev:  1,
			wantOK:    true,
		},
		{
			name:      "points without throughput are skipped",
			results:   []SweepResult{sweepPoint(1, 100), sweepPoint(2, 0), sweepPoint(4, 105)},
			wantValue: 4,
			wantPrev:  1,
			wantOK:    true,
		},
		{
			name:      "a failed first point is no baseline",
			results:   []SweepResult{sweepFailure(1), sweepPoint(2, 100), sweepPoint(4, 105)},
			wantValue: 4,
			wantPrev:  2,
			wantOK:    true,
		},
		{
			name:      "unsorted input is walked in ascending order",
			results:   []SweepResult{sweepPoint(4, 400), sweepPoint(1, 100), sweepPoint(2, 105)},
			wantValue: 2,
			wantPrev:  1,
			wantOK:    true,
		},
		{
			name:    "one successful point is no step",
			results: []SweepResult{sweepPoint(1, 100), sweepFailure(2)},
		},
		{name: "a lone point is no step", results: sweepCurve(100)},
		{name: "all failed is no step", results: []SweepResult{sweepFailure(1), sweepFailure(2)}},
		{name: "no throughput anywhere is no step", results: sweepCurve(0, 0, 0)},
		{name: "no input is no step"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			value, previous, share, ok := saturationPoint(tc.results)

			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}

			if value != tc.wantValue || previous != tc.wantPrev {
				t.Errorf("saturation at %d over %d, want %d over %d",
					value, previous, tc.wantValue, tc.wantPrev)
			}

			if math.Abs(share-tc.wantShare) > 1e-9 {
				t.Errorf("share = %v, want %v", share, tc.wantShare)
			}
		})
	}
}

// TestPrintSweep_COLUMNS: the sweep table carries Thrput, Speedup and OnCPU
// columns, and one Saturation line says where scaling stopped.
func TestPrintSweep_COLUMNS(t *testing.T) {
	t.Parallel()

	// Linear curve: every step at least doubles, so scaling never stops.
	linear := sweepCurve(100, 200, 400)
	linear[0].Result.PeakRSSBytes = 4096
	linear[0].Result.CPUShare = 0.98

	lines := sweepLines(t, linear)
	header := lines[3] // blank line, title, "=" rule, header

	for _, column := range []string{"Thrput", "Speedup", "OnCPU"} {
		if !strings.Contains(header, column) {
			t.Errorf("header lacks the %s column: %q", column, header)
		}
	}

	if lines[2] != strings.Repeat("=", len(header)) || lines[4] != strings.Repeat("-", len(header)) {
		t.Errorf("rules do not follow the header width %d:\n%s\n%s", len(header), lines[2], lines[4])
	}

	// The first successful point is the baseline: no speedup over itself, and
	// its on-CPU share shows because it has a usage snapshot.
	assertRowEnds(t, sweepCells(t, lines, 1), "100", "-", "98%")

	// Later points show a larger speedup, and "-" without a usage snapshot.
	assertRowEnds(t, sweepCells(t, lines, 2), "200", "2.0x", "-")
	assertRowEnds(t, sweepCells(t, lines, 3), "400", "4.0x", "-")

	if got, want := saturationLine(lines), "Saturation: not reached, every step gained 10% or more"; got != want {
		t.Errorf("saturation line = %q, want %q", got, want)
	}

	// Flat curve: the second point gained 3%, so scaling stopped there.
	flat := sweepCurve(100, 103, 105)
	flat[1].Result.PeakRSSBytes = 4096
	flat[1].Result.CPUShare = 0.37

	lines = sweepLines(t, flat)
	assertRowEnds(t, sweepCells(t, lines, 1), "100", "-", "-")
	assertRowEnds(t, sweepCells(t, lines, 2), "103", "1.0x", "37%")

	want := "Saturation: at 2 workers throughput gained under 10% over 1 " +
		"(37% on-CPU there; a low share says the points past it wait, " +
		"a high share says the work itself stopped scaling)"
	if got := saturationLine(lines); got != want {
		t.Errorf("saturation line =\n%s\nwant\n%s", got, want)
	}

	// Without a usage snapshot the line shows no share, like the OnCPU column.
	lines = sweepLines(t, sweepCurve(100, 103, 105))
	if got := saturationLine(lines); !strings.Contains(got, "(- on-CPU there;") {
		t.Errorf("saturation line lacks the no-snapshot dash: %q", got)
	}

	// With repeats, OnCPU comes before the optional CoV column.
	repeated := sweepCurve(100, 200, 400)
	repeated[1].Result.RepeatCount = 3
	repeated[1].Result.RepeatCoV = 0.012
	repeated[1].Result.PeakRSSBytes = 4096
	repeated[1].Result.CPUShare = 0.5

	lines = sweepLines(t, repeated)
	header = lines[3]
	if strings.Index(header, "OnCPU") > strings.Index(header, "CoV") {
		t.Errorf("OnCPU must precede CoV: %q", header)
	}

	assertRowEnds(t, sweepCells(t, lines, 2), "200", "2.0x", "50%", "1.2%")

	// Fewer than two comparable points: no verdict, so no line.
	lines = sweepLines(t, []SweepResult{sweepPoint(1, 100), sweepFailure(2)})
	if got := saturationLine(lines); got != "" {
		t.Errorf("saturation line printed without a step to judge: %q", got)
	}
}

func TestZZPrintSample(t *testing.T) {
	pts := []SweepResult{
		{Parameter: "workers", Value: 1, Result: &Result{WriteThroughput: 123456.0, PeakRSSBytes: 4096, CPUShare: 0.98, GCMaxPause: 300 * time.Microsecond, Memory: ResourceStats{After: 1 << 20}, AllocsPerOp: 12.4, Disk: DiskStats{WriteAmplification: 2.5}}},
		{Parameter: "workers", Value: 2, Result: &Result{Error: "boom boom boom boom boom boom boom boom boom boom boom boom boom boom boom boom boom"}},
		{Parameter: "workers", Value: 4, Result: &Result{WriteThroughput: 128000.0, PeakRSSBytes: 4096, CPUShare: 0.37}},
		{Parameter: "workers", Value: 8, Result: &Result{WriteThroughput: 0}},
	}
	var buf bytes.Buffer
	PrintSweep(&buf, pts)
	fmt.Print(buf.String())
	buf.Reset()
	PrintSweep(&buf, pts[:1])
	fmt.Print(buf.String())
	buf.Reset()
	PrintSweep(&buf, nil)
	fmt.Print(buf.String(), "<end>")
}
