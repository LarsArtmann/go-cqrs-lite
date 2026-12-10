package main

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/larsartmann/go-output"
	"github.com/larsartmann/go-output/delimited"

	"github.com/larsartmann/go-cqrs-lite/benchkit/v4"
)

// covHeader is the sweep table column that appears when points carry repeat
// dispersion.
const covHeader = "CoV %"

// renderSweep writes the scaling-sweep results in format. The table and
// markdown layouts end with the Saturation verdict line that the text layout
// prints; csv, tsv and json stay row-only formats, because a verdict row
// would break every delimited consumer.
func renderSweep(out reportWriter, format string, results []benchkit.SweepResult) error {
	switch format {
	case formatJSON:
		if err := benchkit.WriteSweepJSON(out.w, results); err != nil {
			return writeError(err)
		}
	case formatTable, formatMarkdown:
		if err := writeSweepTable(out, format, buildSweepTable(results)); err != nil {
			return err
		}

		if verdict := sweepSaturationLine(results); verdict != "" {
			fmt.Fprintf(out.w, "\n%s\n", verdict)
		}
	case formatCSV:
		if err := delimited.WriteCSV(out.w, buildSweepTable(results)); err != nil {
			return writeError(err)
		}
	case formatTSV:
		if err := delimited.WriteTSV(out.w, buildSweepTable(results)); err != nil {
			return writeError(err)
		}
	default:
		benchkit.PrintSweep(out.w, results)
	}

	return nil
}

// writeSweepTable writes the sweep table in the table or the markdown layout.
func writeSweepTable(out reportWriter, format string, table *output.Table) error {
	if format == formatMarkdown {
		return out.markdownTable(table)
	}

	return out.table(table)
}

// sweepSaturationLine is the Saturation verdict benchkit.PrintSweep prints
// under its table, read back from a rendered copy so the sentence has one
// source of truth; empty when the sweep has no verdict.
func sweepSaturationLine(results []benchkit.SweepResult) string {
	var buf bytes.Buffer

	benchkit.PrintSweep(&buf, results)

	for line := range strings.SplitSeq(buf.String(), "\n") {
		if strings.HasPrefix(line, "Saturation:") {
			return line
		}
	}

	return ""
}

func buildSweepTable(results []benchkit.SweepResult) *output.Table {
	if len(results) == 0 {
		return output.NewTable(nil)
	}

	headers := sweepHeaders(results)
	table := output.NewTable(headers)

	// base is the write throughput of the first successful point, set once
	// that point's row is built so the point itself shows no speedup.
	var base float64

	for _, sweep := range results {
		table.AddRow(sweepRow(headers, sweep, base))

		if base == 0 && sweepPointSucceeded(sweep) {
			base = sweep.Result.WriteThroughput
		}
	}

	return table
}

// sweepPointSucceeded reports whether a sweep point produced a result
// without an error and with a write throughput: a point a sweep can compare.
func sweepPointSucceeded(sweep benchkit.SweepResult) bool {
	return sweep.Result != nil && sweep.Result.Error == "" && sweep.Result.WriteThroughput > 0
}

// sweepHeaders are the sweep table columns. Throughput, Speedup and On-CPU %
// are the scaling evidence the text layout prints as Thrput, Speedup and
// OnCPU. The CoV column appears exactly when the sweep ran with --repeat N:
// it is the cross-run dispersion of each point's own repeats, not a new
// metric.
func sweepHeaders(results []benchkit.SweepResult) []string {
	headers := []string{
		benchkit.TitleCase(results[0].Parameter), "Write P50", "Write P99", "Load P50",
		"GC Max Pause", "Allocs/Op", "Write Amp", "Heap",
		"Throughput", "Speedup", "On-CPU %",
	}

	if withCoV(results) {
		headers = append(headers, covHeader)
	}

	return headers
}

// sweepRow is one data point: its metrics, or a FAILED cell with the error.
// base is the write throughput of the first successful point, zero until
// that point has been rendered, so the point shows no speedup.
func sweepRow(headers []string, sweep benchkit.SweepResult, base float64) []string {
	value := strconv.Itoa(sweep.Value)
	result := sweep.Result

	switch {
	case result == nil:
		return dashRow(headers, value, "FAILED: no result")
	case result.Error != "":
		return dashRow(headers, value, "FAILED: "+benchkit.Truncate(result.Error, failureCellWidth))
	}

	row := []string{
		value,
		fmtDur(result.WriteLatency.P50),
		fmtDur(result.WriteLatency.P99),
		fmtDur(result.LoadLatency.P50),
		fmtGCDash(result.GCMaxPause),
		fmtAllocDash(result.AllocsPerOp),
		fmtRatioDash(result.Disk.WriteAmplification),
		fmtBytes(result.Memory.After),
		fmtThroughputDash(result.WriteThroughput),
		fmtSpeedupDash(result.WriteThroughput, base),
		fmtOnCPUDash(result),
	}

	if slices.Contains(headers, covHeader) {
		row = append(row, fmtCoVDash(result.RepeatCoV))
	}

	return row
}

// fmtThroughputDash renders the write throughput, "-" when there is none.
func fmtThroughputDash(throughput float64) string {
	if throughput <= 0 {
		return "-"
	}

	return fmtFloat(throughput)
}

// fmtSpeedupDash renders the write throughput over the base throughput,
// "-" for the base point itself and for a point without a throughput.
func fmtSpeedupDash(throughput, base float64) string {
	if throughput <= 0 || base <= 0 {
		return "-"
	}

	return fmt.Sprintf("%.1fx", throughput/base)
}

// fmtOnCPUDash renders the on-CPU share as a whole-number percent, "-"
// when the run has no usage snapshot (PeakRSSBytes is zero).
func fmtOnCPUDash(result *benchkit.Result) string {
	if result.PeakRSSBytes == 0 {
		return "-"
	}

	return fmt.Sprintf("%.0f%%", result.CPUShare*100)
}
