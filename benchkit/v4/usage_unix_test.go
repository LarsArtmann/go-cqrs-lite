//go:build unix

package benchkit

import (
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/v4"
)

// TestUsageSnapshot_CountsCPUBurned pins the live reader: CPU burned after
// the first snapshot must show in the next one.
func TestUsageSnapshot_CountsCPUBurned(t *testing.T) {
	t.Parallel()

	before := usageSnapshot()
	if !before.ok {
		t.Fatal("usageSnapshot().ok = false, want true on unix")
	}

	deadline := time.Now().Add(5 * time.Second)
	end := before

	for end.userNS <= before.userNS && time.Now().Before(deadline) {
		burnCPU(20 * time.Millisecond)

		end = usageSnapshot()
	}

	if end.userNS <= before.userNS {
		t.Fatalf("userNS did not grow: before %d, after %d", before.userNS, end.userNS)
	}

	if end.maxRSSBytes == 0 {
		t.Error("maxRSSBytes = 0, want the resident peak in bytes")
	}
}

// TestUsageSnapshot_MaxRSSMatchesProcStatus_OnLinux pins the unit: Linux
// reports ru_maxrss in KiB, the snapshot holds bytes, and both must agree
// with the VmHWM line of /proc/self/status.
func TestUsageSnapshot_MaxRSSMatchesProcStatus_OnLinux(t *testing.T) {
	t.Parallel()

	if runtime.GOOS != "linux" {
		return
	}

	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatalf("read /proc/self/status: %v", err)
	}

	wantKB := parseVmHWM(t, string(status))
	gotKB := int64(usageSnapshot().maxRSSBytes / 1024)

	const toleranceKB = 128 * 1024

	if diff := gotKB - wantKB; diff > toleranceKB || diff < -toleranceKB {
		t.Errorf("maxRSSBytes = %d KiB, /proc/self/status VmHWM = %d KiB", gotKB, wantKB)
	}
}

// TestRun_FillsGCCPUShare pins the unit on a live run: GCCPUShare is the GC's
// slice of the process CPU time, the total GC cost, of which the
// stop-the-world pauses are only a fraction. Forcing a low GOGC makes GC
// during the run certain.
func TestRun_FillsGCCPUShare(t *testing.T) {
	t.Parallel()

	previous := debug.SetGCPercent(5)
	t.Cleanup(func() { debug.SetGCPercent(previous) })

	result := mustRun(
		t,
		Config{Profile: ProfileDev, PayloadSize: 64, Backend: "memory"},
		func() (*stack.Bundle, error) {
			return memory.New()
		},
	)

	if result.CPU.Delta <= 0 {
		t.Fatalf("CPU.Delta = %d, want cpu time in the timed region", result.CPU.Delta)
	}

	if result.GCCPUShare <= 0 || result.GCCPUShare > 1 {
		t.Errorf("GCCPUShare = %v, want a share in (0, 1]", result.GCCPUShare)
	}

	// The total GC CPU time must cover the stop-the-world pause total: the
	// pauses are part of the GC cost. The pause total also counts two forced
	// collections after the timed region, so the windows are not identical.
	gcNS := result.GCCPUShare * float64(result.CPU.Delta)
	pauseNS := float64(result.GCTotalPause.Nanoseconds())

	if gcNS < pauseNS {
		t.Logf("GC CPU ns = %.0f, stop-the-world pause ns = %.0f", gcNS, pauseNS)
		t.Errorf("GC CPU time %.0f ns is below the stop-the-world total %.0f ns", gcNS, pauseNS)
	}
}

// burnCPU keeps the calling goroutine busy for d.
func burnCPU(d time.Duration) {
	deadline := time.Now().Add(d)

	for time.Now().Before(deadline) {
	}
}

// parseVmHWM returns the VmHWM value of a /proc/self/status body, in KiB.
func parseVmHWM(t *testing.T, status string) int64 {
	t.Helper()

	for line := range strings.SplitSeq(status, "\n") {
		if !strings.HasPrefix(line, "VmHWM:") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Fatalf("VmHWM line %q has no value", line)
		}

		kb, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			t.Fatalf("VmHWM line %q: %v", line, err)
		}

		return kb
	}

	t.Fatal("/proc/self/status has no VmHWM line")

	return 0
}
