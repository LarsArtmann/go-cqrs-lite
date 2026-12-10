package benchkit

import (
	"math"
	"testing"
	"time"
)

func TestDeriveUsage_FillsSharesAndCounters(t *testing.T) {
	t.Parallel()

	start := rusageSnapshot{
		userNS:              1_000_000_000,
		sysNS:               500_000_000,
		majorFaults:         3,
		voluntarySwitches:   10,
		involuntarySwitches: 2,
		ok:                  true,
	}
	end := rusageSnapshot{
		userNS:              3_000_000_000,
		sysNS:               1_000_000_000,
		maxRSSBytes:         4096,
		majorFaults:         9,
		voluntarySwitches:   40,
		involuntarySwitches: 7,
		ok:                  true,
	}

	result := Result{Duration: 3 * time.Second, Workers: 1}

	deriveUsage(&result, start, end)

	if result.CPU.Before != 1_500_000_000 || result.CPU.After != 4_000_000_000 ||
		result.CPU.Delta != 2_500_000_000 {
		t.Errorf("CPU = %+v, want before 1.5e9, after 4e9, delta 2.5e9", result.CPU)
	}

	if want := 2.5 / 3.0; math.Abs(result.CPUShare-want) > 1e-9 {
		t.Errorf("CPUShare = %v, want %v", result.CPUShare, want)
	}

	if want := 0.2; math.Abs(result.SysShare-want) > 1e-9 {
		t.Errorf("SysShare = %v, want %v", result.SysShare, want)
	}

	if result.PeakRSSBytes != 4096 {
		t.Errorf("PeakRSSBytes = %d, want 4096", result.PeakRSSBytes)
	}

	if result.MajorFaults != 6 {
		t.Errorf("MajorFaults = %d, want 6", result.MajorFaults)
	}

	if result.VoluntarySwitches != 30 {
		t.Errorf("VoluntarySwitches = %d, want 30", result.VoluntarySwitches)
	}

	if result.InvoluntarySwitches != 5 {
		t.Errorf("InvoluntarySwitches = %d, want 5", result.InvoluntarySwitches)
	}
}

func TestDeriveUsage_ShareDividesByWorkersAndClamps(t *testing.T) {
	t.Parallel()

	start := rusageSnapshot{ok: true}
	end := rusageSnapshot{userNS: 2_500_000_000, ok: true}

	tests := []struct {
		name      string
		workers   int
		duration  time.Duration
		wantShare float64
	}{
		{name: "above one clamps to one", workers: 1, duration: time.Second, wantShare: 1},
		{name: "four workers", workers: 4, duration: time.Second, wantShare: 0.625},
		{name: "zero workers counts as one", workers: 0, duration: 5 * time.Second, wantShare: 0.5},
		{name: "zero duration stays zero", workers: 1, duration: 0, wantShare: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := Result{Duration: tc.duration, Workers: tc.workers}

			deriveUsage(&result, start, end)

			if math.Abs(result.CPUShare-tc.wantShare) > 1e-9 {
				t.Errorf("CPUShare = %v, want %v", result.CPUShare, tc.wantShare)
			}
		})
	}
}

func TestDeriveUsage_GCCPUShareIsGCTimeOverCPUTime(t *testing.T) {
	t.Parallel()

	// The CPU delta is 5s in every case: 2s of user+sys before, 7s after.
	start := rusageSnapshot{userNS: 1_000_000_000, sysNS: 1_000_000_000, ok: true}
	end := rusageSnapshot{userNS: 4_000_000_000, sysNS: 3_000_000_000, ok: true}

	tests := []struct {
		name      string
		startGCNS uint64
		endGCNS   uint64
		startOK   bool
		wantShare float64
	}{
		{
			name:      "half the cpu time is gc time",
			startGCNS: 1_000_000_000,
			endGCNS:   3_500_000_000,
			startOK:   true,
			wantShare: 0.5,
		},
		{
			name:      "gc not advancing leaves zero",
			startGCNS: 1_000_000_000,
			endGCNS:   1_000_000_000,
			startOK:   true,
			wantShare: 0,
		},
		{
			name:      "unavailable snapshot leaves zero",
			startGCNS: 1_000_000_000,
			endGCNS:   3_500_000_000,
			startOK:   false,
			wantShare: 0,
		},
		{
			name:      "gc above the cpu delta clamps to one",
			startGCNS: 0,
			endGCNS:   6_000_000_000,
			startOK:   true,
			wantShare: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			from := start
			from.gcCPUNS = float64(tc.startGCNS)
			from.ok = tc.startOK

			to := end
			to.gcCPUNS = float64(tc.endGCNS)

			result := Result{Duration: time.Second, Workers: 1}

			deriveUsage(&result, from, to)

			if math.Abs(result.GCCPUShare-tc.wantShare) > 1e-9 {
				t.Errorf("GCCPUShare = %v, want %v", result.GCCPUShare, tc.wantShare)
			}
		})
	}
}

func TestDeriveUsage_UnavailableSnapshotFillsNothing(t *testing.T) {
	t.Parallel()

	result := Result{Duration: time.Second, Workers: 1}

	deriveUsage(&result, rusageSnapshot{}, rusageSnapshot{userNS: 1, ok: true})

	if result.CPU != (ResourceStats{}) || result.CPUShare != 0 || result.SysShare != 0 ||
		result.PeakRSSBytes != 0 {
		t.Errorf("got %+v, want an untouched Result", result)
	}
}

func TestCountUp(t *testing.T) {
	t.Parallel()

	if got := countUp(3, 9); got != 6 {
		t.Errorf("countUp(3, 9) = %d, want 6", got)
	}

	if got := countUp(9, 3); got != 0 {
		t.Errorf("countUp(9, 3) = %d, want 0", got)
	}

	if got := countUp(5, 5); got != 0 {
		t.Errorf("countUp(5, 5) = %d, want 0", got)
	}
}
