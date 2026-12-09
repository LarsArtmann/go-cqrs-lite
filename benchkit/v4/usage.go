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
