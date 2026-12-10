package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-output"

	"github.com/larsartmann/go-cqrs-lite/benchkit/v4"
)

// saturatingSweep is a repeated three-point workers sweep whose step from 1
// to 2 workers gained 3%: the shape that yields a Saturation verdict. The
// last point has no usage snapshot.
func saturatingSweep() []benchkit.SweepResult {
	return []benchkit.SweepResult{
		{Parameter: "workers", Value: 1, Result: &benchkit.Result{
			WriteThroughput: 100, PeakRSSBytes: 1 << 20, CPUShare: 0.9, RepeatCount: 3, RepeatCoV: 0.021,
		}},
		{Parameter: "workers", Value: 2, Result: &benchkit.Result{
			WriteThroughput: 103, PeakRSSBytes: 1 << 20, CPUShare: 0.37, RepeatCount: 3, RepeatCoV: 0.021,
		}},
		{Parameter: "workers", Value: 4, Result: &benchkit.Result{
			WriteThroughput: 105, RepeatCount: 3, RepeatCoV: 0.021,
		}},
	}
}

// renderSweepOutput renders a sweep in format without color and returns
// the output.
func renderSweepOutput(t *testing.T, format string, results []benchkit.SweepResult) string {
	t.Helper()

	var buf bytes.Buffer

	out := reportWriter{w: &buf, color: output.ColorModeNever}
	if err := renderSweep(out, format, results); err != nil {
		t.Fatalf("renderSweep in %s format failed: %v", format, err)
	}

	return buf.String()
}

// findSaturationLine returns the Saturation line of a rendered sweep, ""
// when there is none.
func findSaturationLine(rendered string) string {
	for line := range strings.SplitSeq(rendered, "\n") {
		if strings.HasPrefix(line, "Saturation:") {
			return line
		}
	}

	return ""
}

// TestBuildSweepTable_ScalingColumns: Throughput, Speedup and On-CPU % sit
// between Heap and CoV %, and carry the cells of the text layout's Thrput,
// Speedup and OnCPU columns.
func TestBuildSweepTable_ScalingColumns(t *testing.T) {
	t.Parallel()

	table := buildSweepTable(saturatingSweep())

	wantHeaders := []string{"Throughput", "Speedup", "On-CPU %", "CoV %"}
	if got := table.Headers[len(table.Headers)-len(wantHeaders):]; !slices.Equal(got, wantHeaders) {
		t.Fatalf("last headers = %v, want %v (all headers: %v)", got, wantHeaders, table.Headers)
	}

	// Throughput, Speedup, On-CPU % and CoV % cells of each row, in worker order.
	// 105 over 100 rounds to 1.1x, as it does in the text layout.
	wantCells := [][]string{
		{"100", "-", "90%", "2.1%"},
		{"103", "1.0x", "37%", "2.1%"},
		{"105", "1.1x", "-", "2.1%"},
	}

	if len(table.Rows) != len(wantCells) {
		t.Fatalf("rows = %d, want %d", len(table.Rows), len(wantCells))
	}

	for i, row := range table.Rows {
		if len(row) != len(table.Headers) {
			t.Fatalf("row %d has %d cells, want %d", i, len(row), len(table.Headers))
		}

		if got := row[len(row)-len(wantHeaders):]; !slices.Equal(got, wantCells[i]) {
			t.Errorf("row %d evidence cells = %v, want %v", i, got, wantCells[i])
		}
	}
}

// TestBuildSweepTable_SpeedupBaseline: the speedup baseline is the first
// successful point in the order the results are passed in, and a FAILED row
// keeps one dash per column.
func TestBuildSweepTable_SpeedupBaseline(t *testing.T) {
	t.Parallel()

	results := []benchkit.SweepResult{
		{Parameter: "workers", Value: 1, Result: nil},
		{Parameter: "workers", Value: 4, Result: &benchkit.Result{WriteThroughput: 150}},
		{Parameter: "workers", Value: 2, Result: &benchkit.Result{WriteThroughput: 100}},
		{Parameter: "workers", Value: 8, Result: &benchkit.Result{Error: "crashed"}},
		{Parameter: "workers", Value: 16, Result: &benchkit.Result{}},
	}

	table := buildSweepTable(results)

	speedup := slices.Index(table.Headers, "Speedup")
	if speedup < 0 {
		t.Fatalf("headers %v lack a Speedup column", table.Headers)
	}

	want := []string{"-", "-", "0.7x", "-", "-"}

	if len(table.Rows) != len(want) {
		t.Fatalf("rows = %d, want %d", len(table.Rows), len(want))
	}

	for i, row := range table.Rows {
		if len(row) != len(table.Headers) {
			t.Fatalf("row %d has %d cells, want %d", i, len(row), len(table.Headers))
		}

		if got := row[speedup]; got != want[i] {
			t.Errorf("row %d speedup = %q, want %q", i, got, want[i])
		}
	}

	for _, i := range []int{0, 3} {
		for _, cell := range table.Rows[i][2:] {
			if cell != "-" {
				t.Errorf("FAILED row %d has cell %q after the error, want \"-\"", i, cell)
			}
		}
	}
}

// TestRenderSweep_SaturationLine: the table and markdown layouts end with
// the Saturation verdict of the text layout, a blank line under the table;
// the row-only formats never print it.
func TestRenderSweep_SaturationLine(t *testing.T) {
	t.Parallel()

	results := saturatingSweep()

	teaches := "Saturation: at 2 workers throughput gained under 10% over 1"

	// The text layout is where the sentence comes from: the table layouts print the same line.
	want := findSaturationLine(renderSweepOutput(t, formatText, results))
	if !strings.Contains(want, teaches) {
		t.Fatalf("text layout saturation line = %q, want it to contain %q", want, teaches)
	}

	for _, format := range []string{formatTable, formatMarkdown} {
		got := renderSweepOutput(t, format, results)

		if line := findSaturationLine(got); line != want {
			t.Errorf("%s layout saturation line = %q, want the text layout's %q", format, line, want)
		}

		if !strings.HasSuffix(got, "\n\n"+want+"\n") {
			t.Errorf("%s layout must end with a blank line and the verdict:\n%s", format, got)
		}
	}

	for _, format := range []string{formatCSV, formatTSV, formatJSON} {
		if got := renderSweepOutput(t, format, results); strings.Contains(got, "Saturation") {
			t.Errorf("%s layout is row-only but prints a saturation line:\n%s", format, got)
		}
	}
}

// TestRenderSweep_NoVerdictAddsNothing: a sweep with fewer than two
// comparable points has no verdict, and the table layouts print the bare table.
func TestRenderSweep_NoVerdictAddsNothing(t *testing.T) {
	t.Parallel()

	single := []benchkit.SweepResult{
		{Parameter: "workers", Value: 1, Result: &benchkit.Result{WriteThroughput: 100}},
	}

	for _, format := range []string{formatTable, formatMarkdown} {
		var bare bytes.Buffer

		out := reportWriter{w: &bare, color: output.ColorModeNever}
		if err := writeSweepTable(out, format, buildSweepTable(single)); err != nil {
			t.Fatalf("bare %s table failed: %v", format, err)
		}

		if got := renderSweepOutput(t, format, single); got != bare.String() {
			t.Errorf("%s layout without a verdict must print the bare table, got:\n%s", format, got)
		}
	}
}
