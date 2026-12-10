//go:build unix

package benchkit

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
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

// burnCPU keeps the calling goroutine busy for d.
func burnCPU(d time.Duration) {
	deadline := time.Now().Add(d)

	for time.Now().Before(deadline) {
	}
}

// parseVmHWM returns the VmHWM value of a /proc/self/status body, in KiB.
func parseVmHWM(t *testing.T, status string) int64 {
	t.Helper()

	for _, line := range strings.Split(status, "\n") {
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
