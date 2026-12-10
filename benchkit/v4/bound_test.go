package benchkit

import (
	"slices"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/v4"
)

// boundResult is a Result with the usage numbers of a CPU-bound run on a
// quiet host; a test case changes what it needs.
func boundResult() Result {
	return Result{
		Duration:     time.Second,
		Workers:      1,
		TotalEvents:  1000,
		CPU:          ResourceStats{Before: 1, After: 900_000_001, Delta: 900_000_000},
		CPUShare:     0.9,
		PeakRSSBytes: 4096,
	}
}

func TestClassify_Table(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		share      float64
		faults     uint64
		writes     uint64
		calls      uint64
		events     int
		zeroEvents bool
		load       float64
		numCPU     int
		noUsage    bool
		zeroDur    bool
		want       string
	}{
		{name: "high share is cpu", share: 0.9, numCPU: 8, want: "cpu"},
		{name: "low share without evidence is offCpu", share: 0.3, numCPU: 8, want: "offCpu"},
		{name: "major faults outrank a high share", share: 0.9, faults: 20, numCPU: 8, want: "memoryPressure"},
		{name: "a few major faults are not pressure", share: 0.9, faults: 9, numCPU: 8, want: "cpu"},
		{name: "the cpu threshold itself is cpu", share: cpuBoundShare, numCPU: 8, want: "cpu"},
		{name: "just under the cpu threshold is offCpu", share: cpuBoundShare - 0.01, numCPU: 8, want: "offCpu"},
		{name: "the io threshold itself is io", share: 0.5, writes: 10240, events: 10, numCPU: 8, want: "io"},
		{
			name:   "just under the io threshold is offCpu",
			share:  0.5,
			writes: 10239,
			events: 10,
			numCPU: 8,
			want:   "offCpu",
		},
		{name: "writing nothing is offCpu", share: 0.5, writes: 0, numCPU: 8, want: "offCpu"},
		{name: "write calls alone are not io", share: 0.5, calls: 100000, writes: 0, numCPU: 8, want: "offCpu"},
		{
			name:   "major faults outrank io",
			share:  0.5,
			faults: 1,
			writes: 10 << 20,
			events: 10,
			numCPU: 8,
			want:   "memoryPressure",
		},
		{name: "a high share outranks io", share: 0.9, writes: 10 << 20, events: 10, numCPU: 8, want: "cpu"},
		{
			name:       "huge writes without events is offCpu",
			share:      0.5,
			writes:     1 << 40,
			zeroEvents: true,
			numCPU:     8,
			want:       "offCpu",
		},
		{name: "no usage snapshot is inconclusive", noUsage: true, numCPU: 8, want: "inconclusive"},
		{name: "zero duration is inconclusive", share: 0.9, zeroDur: true, numCPU: 8, want: "inconclusive"},
		{name: "busy host is inconclusive", share: 0.9, load: 9, numCPU: 8, want: "inconclusive"},
		{name: "host exactly at the line keeps the verdict", share: 0.9, load: 8, numCPU: 8, want: "cpu"},
		{name: "unknown cpu count counts as one cpu", share: 0.9, load: 0.5, want: "cpu"},
		{name: "unknown cpu count still sees a heavy load", share: 0.9, load: 1.5, want: "inconclusive"},
		{name: "no load reported keeps the verdict", share: 0.3, want: "offCpu"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := boundResult()
			result.CPUShare = tc.share
			result.MajorFaults = tc.faults
			result.WriteBytes = tc.writes
			result.WriteSyscalls = tc.calls
			result.Environment.NumCPU = tc.numCPU
			result.Environment.LoadAvg1 = tc.load

			if tc.events > 0 {
				result.TotalEvents = tc.events
			}

			if tc.zeroEvents {
				result.TotalEvents = 0
			}

			if tc.noUsage {
				result = Result{Duration: time.Second, Workers: 1, TotalEvents: 1000}
			}

			if tc.zeroDur {
				result.Duration = 0
			}

			if got := classify(&result, 1.0); got != tc.want {
				t.Errorf("classify = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClassify_BusyHostAtEndIsInconclusive(t *testing.T) {
	t.Parallel()

	result := boundResult()
	result.Environment.NumCPU = 8
	result.Environment.LoadAvg1End = 9

	if got := classify(&result, 1.0); got != boundInconclusive {
		t.Errorf("classify = %q, want %q", got, boundInconclusive)
	}
}

func TestClassify_ConfiguredLoadLineDecides(t *testing.T) {
	t.Parallel()

	result := boundResult()
	result.Environment.NumCPU = 8
	result.Environment.LoadAvg1 = 6

	if got := classify(&result, 0.5); got != boundInconclusive {
		t.Errorf("classify(line 0.5) = %q, want %q", got, boundInconclusive)
	}

	if got := classify(&result, 1.0); got != boundCPU {
		t.Errorf("classify(line 1.0) = %q, want %q", got, boundCPU)
	}
}

func TestClassify_ZeroGOMAXPROCSKeepsVerdict(t *testing.T) {
	t.Parallel()

	result := boundResult()
	result.Environment.GOMAXPROCS = 0
	result.Environment.NumCPU = 8

	if got := classify(&result, 1.0); got != boundCPU {
		t.Errorf("classify = %q, want %q", got, boundCPU)
	}
}

// TestBoundValues_AreTheDocumentedFive pins the values the Bound doc comment
// promises; consumers key on them in JSON.
func TestBoundValues_AreTheDocumentedFive(t *testing.T) {
	t.Parallel()

	got := []string{boundCPU, boundOffCPU, boundMemoryPressure, boundIO, boundInconclusive}
	want := []string{"cpu", "offCpu", "memoryPressure", "io", "inconclusive"}

	if !slices.Equal(got, want) {
		t.Errorf("bound values = %v, want %v", got, want)
	}
}

// TestRun_SetsBound pins the wiring: a real run ends with one of the five.
func TestRun_SetsBound(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{Profile: ProfileDev, PayloadSize: 64}, func() (*stack.Bundle, error) {
		return memory.New()
	})

	allowed := []string{boundCPU, boundOffCPU, boundMemoryPressure, boundIO, boundInconclusive}
	if !slices.Contains(allowed, result.Bound) {
		t.Errorf("Bound = %q, want one of %v", result.Bound, allowed)
	}

	if result.PeakRSSBytes == 0 || result.CPU.Delta == 0 {
		t.Errorf("usage not derived: PeakRSSBytes %d, CPU.Delta %d", result.PeakRSSBytes, result.CPU.Delta)
	}
}
