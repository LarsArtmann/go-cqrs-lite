package benchkit

import (
	"os"
	"strconv"
	"strings"
)

// rusageSnapshot is one reading of the process counters that say what a run
// was bound by: getrusage, /proc/self/io and the garbage collector's CPU
// time. ok is false on a platform that cannot report them and ioOK is false
// when /proc/self/io is missing (non-Linux); the fields are then zero.
type rusageSnapshot struct {
	userNS              uint64
	sysNS               uint64
	maxRSSBytes         uint64
	majorFaults         uint64
	voluntarySwitches   uint64
	involuntarySwitches uint64
	writeSyscalls       uint64
	writeBytes          uint64
	gcCPUNS             float64
	ok                  bool
	ioOK                bool
}

// deriveUsage fills the usage fields of r from the snapshots taken at the
// start and the end of the timed region: CPU time, the on-CPU share, the
// system share, the GC share, the resident peak, and the counters that say
// the run waited. Nothing is filled when either snapshot is unavailable.
func deriveUsage(r *Result, start, end rusageSnapshot) {
	if !start.ok || !end.ok {
		return
	}

	startTotal := start.userNS + start.sysNS
	endTotal := end.userNS + end.sysNS

	r.CPU = ResourceStats{Before: startTotal, After: endTotal}
	r.CPU.Delta = countUp(startTotal, endTotal)

	if r.CPU.Delta > 0 {
		r.SysShare = clamp01(float64(countUp(start.sysNS, end.sysNS)) / float64(r.CPU.Delta))

		if wallNS := r.Duration.Nanoseconds(); wallNS > 0 {
			r.CPUShare = clamp01(float64(r.CPU.Delta) / (float64(wallNS) * float64(max(r.Workers, 1))))
		}

		if end.gcCPUNS > start.gcCPUNS {
			r.GCCPUShare = clamp01((end.gcCPUNS - start.gcCPUNS) / float64(r.CPU.Delta))
		}
	}

	r.PeakRSSBytes = end.maxRSSBytes

	deriveWaitSignals(r, start, end)
}

// deriveWaitSignals fills the counters that say a run waited: major page
// faults, context switches, and the writes that reached the storage layer.
func deriveWaitSignals(r *Result, start, end rusageSnapshot) {
	r.MajorFaults = countUp(start.majorFaults, end.majorFaults)
	r.VoluntarySwitches = countUp(start.voluntarySwitches, end.voluntarySwitches)
	r.InvoluntarySwitches = countUp(start.involuntarySwitches, end.involuntarySwitches)

	if start.ioOK && end.ioOK {
		r.WriteSyscalls = countUp(start.writeSyscalls, end.writeSyscalls)
		r.WriteBytes = countUp(start.writeBytes, end.writeBytes)
	}
}

// countUp is end minus start, or zero when a counter went down.
func countUp(start, end uint64) uint64 {
	if end > start {
		return end - start
	}

	return 0
}

// clamp01 keeps a share between zero and one.
func clamp01(share float64) float64 {
	return min(max(share, 0), 1)
}

// perOp is a run total as a rate per written event, or zero when no event
// was written.
func perOp(total uint64, events int) float64 {
	if events <= 0 {
		return 0
	}

	return float64(total) / float64(events)
}

// procIO is the write side of /proc/self/io (proc_pid_io(5)).
type procIO struct {
	writeSyscalls uint64
	writeBytes    uint64
}

// readProcIO reads the write counters of /proc/self/io. ok is false when the
// file is missing (non-Linux, a restricted container) or lacks one of the two
// counters.
func readProcIO() (procIO, bool) {
	return readProcIOFrom("/proc/self/io")
}

// readProcIOFrom reads the write counters out of a /proc/<pid>/io file. ok is
// false when the file is missing (non-Linux, a restricted container) or lacks
// one of the two counters.
func readProcIOFrom(path string) (procIO, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return procIO{}, false
	}

	return parseProcIO(string(raw))
}

// parseProcIO reads syscw (write calls) and write_bytes (bytes sent to the
// storage layer) out of a /proc/self/io body. Any other line is ignored, as
// is a line whose value is not a number, so a future kernel line cannot
// silence the signal. ok is false, with the counts zero, when either key is
// absent.
func parseProcIO(body string) (procIO, bool) {
	var (
		counts   procIO
		gotCalls bool
		gotBytes bool
	)

	for line := range strings.SplitSeq(body, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		parsed, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
		if err != nil {
			continue
		}

		switch key {
		case "syscw":
			counts.writeSyscalls = parsed
			gotCalls = true
		case "write_bytes":
			counts.writeBytes = parsed
			gotBytes = true
		}
	}

	if !gotCalls || !gotBytes {
		return procIO{}, false
	}

	return counts, true
}

// The five values Result.Bound takes.
const (
	boundCPU            = "cpu"
	boundOffCPU         = "offCpu"
	boundMemoryPressure = "memoryPressure"
	boundIO             = "io"
	boundInconclusive   = "inconclusive"
)

// Provisional verdict thresholds, read off the 2026-12-09 capture and not yet
// calibrated; a calibration capture replaces them.
const (
	// cpuBoundShare is the on-CPU share from which a run counts as CPU-bound.
	cpuBoundShare = 0.80
	// memoryPressureFaultsPerOp is the major-fault rate per written event
	// from which a run counts as memory-bound.
	memoryPressureFaultsPerOp = 0.01
	// ioWriteBytesPerOp is the storage-write rate per written event that
	// marks a waiting run as I/O-bound. fsync is not a write call, so an
	// fsync-bound wait shows in these bytes, not in the write-call count.
	ioWriteBytesPerOp = 1024.0
)

// classify says what a run was bound by, from the numbers the Result
// carries. A verdict is not trusted when the host was oversubscribed at the
// start or at the end of the run: loadWarnRatio is the load-per-CPU line the
// run already warns on, and a descheduled process looks like a waiting one
// in the on-CPU share. A run below the CPU share that wrote enough to
// storage is I/O-bound; one that waited without writing is off-CPU.
func classify(r *Result, loadWarnRatio float64) string {
	switch {
	case r.PeakRSSBytes == 0 || r.CPU.Delta == 0 || r.Duration <= 0:
		return boundInconclusive
	case hostBusy(r, loadWarnRatio):
		return boundInconclusive
	case perOp(r.MajorFaults, r.TotalEvents) >= memoryPressureFaultsPerOp:
		return boundMemoryPressure
	case r.CPUShare >= cpuBoundShare:
		return boundCPU
	case perOp(r.WriteBytes, r.TotalEvents) >= ioWriteBytesPerOp:
		return boundIO
	default:
		return boundOffCPU
	}
}

// hostBusy reports whether the machine was oversubscribed at the start or at
// the end of the run, on the platforms that report a load average.
func hostBusy(r *Result, loadWarnRatio float64) bool {
	limit := loadWarnRatio * float64(max(r.Environment.NumCPU, 1))

	return (r.Environment.LoadAvg1 > 0 && r.Environment.LoadAvg1 > limit) ||
		(r.Environment.LoadAvg1End > 0 && r.Environment.LoadAvg1End > limit)
}

// readVmHWMBytes reads the resident-set high-water mark of this process out
// of /proc/self/status, in bytes. ok is false when the file is missing
// (non-Linux, a restricted container) or holds no readable VmHWM line.
func readVmHWMBytes() (uint64, bool) {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, false
	}

	return parseVmHWM(string(raw))
}

// parseVmHWM reads the VmHWM value out of a /proc/self/status body and
// returns it in bytes; the file reports KiB. Any other line is ignored. ok is
// false, with zero, when the body has no VmHWM line or the first token after
// the colon is not a whole number.
func parseVmHWM(status string) (uint64, bool) {
	for line := range strings.SplitSeq(status, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found || key != "VmHWM" {
			continue
		}

		fields := strings.Fields(value)
		if len(fields) == 0 {
			return 0, false
		}

		kib, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0, false
		}

		return kib * 1024, true
	}

	return 0, false
}
