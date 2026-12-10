package benchkit

import (
	"strings"
	"testing"
	"time"
)

// reportLine returns the first report line with the given prefix, or "".
func reportLine(report, prefix string) string {
	for line := range strings.SplitSeq(report, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}

	return ""
}

// TestPrintReport_StatesWhatTheRunWasBoundBy renders a fixed Result and
// asserts the four Resources lines that carry the verdict.
func TestPrintReport_StatesWhatTheRunWasBoundBy(t *testing.T) {
	t.Parallel()

	result := Result{
		Duration:            2 * time.Second,
		Workers:             1,
		TotalEvents:         1000,
		CPU:                 ResourceStats{Before: 1, After: 1_600_000_001, Delta: 1_600_000_000},
		CPUShare:            0.8,
		SysShare:            0.25,
		PeakRSSBytes:        512 * 1024 * 1024,
		MajorFaults:         6,
		VoluntarySwitches:   30,
		InvoluntarySwitches: 5,
		Bound:               boundOffCPU,
	}

	var buf strings.Builder

	PrintReport(&buf, &result)

	if got := reportLine(buf.String(), "  CPU:"); !strings.Contains(got, "80% on-CPU, 25% sys") {
		t.Errorf("CPU line = %q, want it to carry the on-CPU and sys shares", got)
	}

	if got := reportLine(buf.String(), "  RSS:"); !strings.Contains(got, "major page faults") {
		t.Errorf("RSS line = %q, want it to carry the major page faults", got)
	}

	if got := reportLine(buf.String(), "  Csw:"); !strings.Contains(got, "30 voluntary, 5 involuntary") {
		t.Errorf("Csw line = %q, want it to carry both switch counts", got)
	}

	if got, want := reportLine(buf.String(), "  Bound:"), "  Bound: offCpu"; got != want {
		t.Errorf("Bound line = %q, want %q", got, want)
	}
}

// TestPrintReport_NoUsagePrintsTheOldResources pins the fallback: without
// usage numbers the Resources section prints none of the new lines.
func TestPrintReport_NoUsagePrintsTheOldResources(t *testing.T) {
	t.Parallel()

	result := Result{Duration: time.Second, Workers: 1, TotalEvents: 1000}

	var buf strings.Builder

	PrintReport(&buf, &result)

	for _, prefix := range []string{"  RSS:", "  Csw:", "  Bound:"} {
		if got := reportLine(buf.String(), prefix); got != "" {
			t.Errorf("unexpected line %q without usage numbers", got)
		}
	}

	if got := reportLine(buf.String(), "  CPU:"); strings.Contains(got, "on-CPU") {
		t.Errorf("CPU line = %q, want no shares without usage numbers", got)
	}
}
