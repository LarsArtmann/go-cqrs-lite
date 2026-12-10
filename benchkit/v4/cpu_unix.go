//go:build unix

package benchkit

import (
	"runtime"
	"syscall"
)

// usageSnapshot reads the process usage counters: getrusage for the CPU
// time, maxrss, faults and switches; /proc/self/io for the write counters,
// which stay unavailable with ioOK false when the file is missing; and
// /cpu/classes/gc/total:cpu-seconds for the GC CPU total in nanoseconds.
// Linux reports ru_maxrss in KiB and darwin in bytes; the snapshot holds bytes.
// Where /proc/self/status exists the resident peak is its VmHWM line instead
// of ru_maxrss: on Linux a process also carries the high-water mark of its
// launcher across fork and exec in ru_maxrss, so a run started from a fat
// shell, IDE, CI runner or agent would report the launcher's peak as its own.
// VmHWM is the process's own mark, counted from exec.
func usageSnapshot() rusageSnapshot {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return rusageSnapshot{}
	}

	maxRSS := uint64(usage.Maxrss)
	if runtime.GOOS != "darwin" {
		maxRSS *= 1024
	}

	if hwm, ok := readVmHWMBytes(); ok {
		maxRSS = hwm
	}

	snapshot := rusageSnapshot{
		userNS:              uint64(usage.Utime.Sec)*1e9 + uint64(usage.Utime.Usec)*1e3,
		sysNS:               uint64(usage.Stime.Sec)*1e9 + uint64(usage.Stime.Usec)*1e3,
		maxRSSBytes:         maxRSS,
		majorFaults:         uint64(usage.Majflt),
		voluntarySwitches:   uint64(usage.Nvcsw),
		involuntarySwitches: uint64(usage.Nivcsw),
		ok:                  true,
	}
	if writes, ok := readProcIO(); ok {
		snapshot.writeSyscalls = writes.writeSyscalls
		snapshot.writeBytes = writes.writeBytes
		snapshot.ioOK = true
	}

	snapshot.gcCPUNS = gcCPUSeconds() * 1e9

	return snapshot
}
