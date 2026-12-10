package benchkit

// rusageSnapshot is one getrusage(RUSAGE_SELF) reading: the process counters
// that say what a run was bound by. ok is false on a platform that cannot
// report them; every other field is then zero.
type rusageSnapshot struct {
	userNS              uint64
	sysNS               uint64
	maxRSSBytes         uint64
	majorFaults         uint64
	voluntarySwitches   uint64
	involuntarySwitches uint64
	ok                  bool
}

// deriveUsage fills the usage fields of r from the snapshots taken at the
// start and the end of the timed region: CPU time, the on-CPU share, the
// system share, the resident peak, major faults and context switches.
// Nothing is filled when either snapshot is unavailable.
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
	}

	r.PeakRSSBytes = end.maxRSSBytes
	r.MajorFaults = countUp(start.majorFaults, end.majorFaults)
	r.VoluntarySwitches = countUp(start.voluntarySwitches, end.voluntarySwitches)
	r.InvoluntarySwitches = countUp(start.involuntarySwitches, end.involuntarySwitches)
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
	// ioWriteSyscallsPerOp is the write-call rate per written event that
	// marks a waiting run as I/O-bound.
	ioWriteSyscallsPerOp = 1.0
)

// classify says what a run was bound by, from the numbers the Result
// carries. A verdict is not trusted when the host was oversubscribed at the
// start or at the end of the run: loadWarnRatio is the load-per-CPU line the
// run already warns on, and a descheduled process looks like a waiting one
// in the on-CPU share. The Result field WriteSyscalls does not exist yet, so
// the I/O branch is NOT part of this item; leave it out.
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
