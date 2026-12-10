package benchkit

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// defaultLoadWarnRatio is the load-average-per-CPU ratio above which a
// machine counts as oversubscribed when Config.LoadWarnThreshold is unset.
const defaultLoadWarnRatio = 1.0

// captureEnvironment records the machine and runtime context a result was
// produced in, so comparisons across machines, Go versions, or CPU limits can
// be judged honestly rather than by assuming the numbers are comparable.
func captureEnvironment() Environment {
	return Environment{
		GoVersion:     runtime.Version(),
		NumCPU:        runtime.NumCPU(),
		GOMAXPROCS:    runtime.GOMAXPROCS(0),
		GOOS:          runtime.GOOS,
		GOARCH:        runtime.GOARCH,
		CPUModel:      detectCPUModel(),
		TotalRAMBytes: detectTotalRAM(),
		LoadAvg1:      detectLoadAvg1(),
	}
}

// loadWarnRatio returns the configured oversubscription ratio, defaulting to
// [defaultLoadWarnRatio] for the zero value.
func (r *runner) loadWarnRatio() float64 {
	if r.config.LoadWarnThreshold > 0 {
		return r.config.LoadWarnThreshold
	}

	return defaultLoadWarnRatio
}

// oversubscribed reports whether a load average crosses the configured
// oversubscription line for this machine.
func (r *runner) oversubscribed(load float64) bool {
	cpus := r.result.Environment.NumCPU
	if cpus <= 0 {
		cpus = runtime.NumCPU()
	}

	return load > r.loadWarnRatio()*float64(cpus)
}

// warnIfOversubscribed flags a machine whose 1-minute load average already
// exceeded its CPU count when the run started: every latency in that run then
// carries scheduler wait on top of backend cost. The Environment.LoadAvg1 field
// records the number; this makes it impossible to miss.
func (r *runner) warnIfOversubscribed() {
	env := r.result.Environment
	if r.oversubscribed(env.LoadAvg1) {
		r.warn(fmt.Sprintf(
			"machine oversubscribed at run start: 1-min load average %.1f exceeds %d CPUs, so latencies include scheduler wait",
			env.LoadAvg1,
			env.NumCPU,
		))
	}
}

// recordLoadEnd samples the load average when the run finishes and warns when
// the machine BECAME oversubscribed mid-run. A quiet start with a loud end
// means the second half of the run measured a different machine than the
// first — exactly the pollution a first-sample-only check cannot see.
func (r *runner) recordLoadEnd() {
	r.result.Environment.LoadAvg1End = detectLoadAvg1()

	start := r.result.Environment.LoadAvg1
	end := r.result.Environment.LoadAvg1End

	if end > 0 && start > 0 &&
		r.oversubscribed(end) && !r.oversubscribed(start) {
		r.warn(fmt.Sprintf(
			"machine became oversubscribed during the run: 1-min load average drifted %.1f → %.1f (%d CPUs); later phases are polluted by scheduler wait",
			start,
			end,
			r.result.Environment.NumCPU,
		))
	}
}

// stallTotals is one reading of the kernel's pressure-stall counters under
// /proc/pressure (Documentation/accounting/psi.rst in the kernel tree): the
// time since boot during which all non-idle tasks were stalled on CPU, on
// memory and on I/O, in nanoseconds. The kernel counts microseconds;
// nanoseconds match the other durations kept on a Result. The counters are
// system-wide and never reset, so the difference between two readings
// brackets a run. ok is false when any of the three files is missing (a
// kernel without pressure-stall information, a non-Linux host) or has no
// full line; the fields are then zero.
type stallTotals struct {
	cpuNS    uint64
	memoryNS uint64
	ioNS     uint64
	ok       bool
}

// readStallTotals reads the system-wide pressure-stall totals from
// /proc/pressure. ok is false on a host that does not provide them, so a
// caller must test it before it differences two readings.
func readStallTotals() stallTotals {
	return readStallTotalsFrom("/proc/pressure")
}

// readStallTotalsFrom reads the pressure-stall totals out of the cpu, memory
// and io files below dir, a /proc/pressure directory. It returns the zero
// value when any one of the three is unavailable: the totals are compared
// against each other to name the resource a run waited on, and a missing one
// would read as zero stall time.
func readStallTotalsFrom(dir string) stallTotals {
	cpuNS, cpuOK := readPressureTotal(dir + "/cpu")
	memoryNS, memoryOK := readPressureTotal(dir + "/memory")
	ioNS, ioOK := readPressureTotal(dir + "/io")

	if !cpuOK || !memoryOK || !ioOK {
		return stallTotals{}
	}

	return stallTotals{cpuNS: cpuNS, memoryNS: memoryNS, ioNS: ioNS, ok: true}
}

// readPressureTotal reads the full-line stall total out of one file below
// /proc/pressure. ok is false when the file is missing (a kernel without
// pressure-stall information, a restricted container) or has no usable full
// line.
func readPressureTotal(path string) (uint64, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}

	return parsePressureTotal(string(raw))
}

// parsePressureTotal reads the total= value of the full line out of a
// /proc/pressure file body and converts it from microseconds to nanoseconds.
// The some line is skipped: it grows whenever any one task waits, which a
// busy machine always has, while full grows only while all tasks wait at
// once and nothing makes progress. Blank lines are ignored and the line is
// split on spaces, so a kernel that adds fields cannot move total= out of
// reach. ok is false, with zero, when the body has no full line, when that
// line has no total=, when the value is not an unsigned integer, or when the
// conversion to nanoseconds would overflow uint64.
func parsePressureTotal(body string) (uint64, bool) {
	for line := range strings.SplitSeq(body, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "full" {
			continue
		}

		for _, field := range fields[1:] {
			value, found := strings.CutPrefix(field, "total=")
			if !found {
				continue
			}

			micros, err := strconv.ParseUint(value, 10, 64)
			if err != nil || micros > math.MaxUint64/1000 {
				return 0, false
			}

			return micros * 1000, true
		}
	}

	return 0, false
}
