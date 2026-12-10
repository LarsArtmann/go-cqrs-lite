package benchkit

import (
	"bytes"
	"strings"
	"testing"
)

func TestBenchstatValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value float64
		want  string
	}{
		{0.981, "0.981"},
		{0.542, "0.542"},
		{2.35, "2.350"},
		{12.34, "12.3"},
		{17888.4, "17888"},
		{0, "0.000"},
		{64.5, "64.5"},
	}

	for _, tt := range tests {
		if got := benchstatValue(tt.value); got != tt.want {
			t.Errorf("benchstatValue(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestWriteBenchstat_SharesKeepTheirDecimals(t *testing.T) {
	t.Parallel()

	// Hand-built so the benchstat rows can be checked without running a
	// backend. TailRatio 2.3502 renders as 2.350 at three decimals.
	result := &Result{
		Backend:           "test-bench",
		CPUShare:          0.981,
		SysShare:          0.0898,
		GCCPUShare:        0.2703,
		TailRatio:         2.3502,
		PeakRSSBytes:      50_000_000,
		TotalEvents:       100,
		VoluntarySwitches: 30,
		WriteThroughput:   17888.4,
	}

	var buf bytes.Buffer
	WriteBenchstat(&buf, result)

	output := buf.String()
	fragments := []string{
		"cpu_share\t1\t0.981 ratio",
		"sys_share\t1\t0.090 ratio",
		"gc_cpu_share\t1\t0.270 ratio",
		"tail_ratio\t1\t2.350 ratio",
		"voluntary_switches_per_op\t1\t0.300 switches/op",
		"peak_rss_bytes\t1\t50000000 B",
		"write_throughput\t1\t17888 ops/s",
	}
	for _, fragment := range fragments {
		if !strings.Contains(output, fragment) {
			t.Errorf("WriteBenchstat output missing %q; output:\n%s", fragment, output)
		}
	}
}
