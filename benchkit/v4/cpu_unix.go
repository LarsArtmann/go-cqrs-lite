//go:build unix

package benchkit

import (
	"runtime"
	"syscall"
)

// cpuTimeProc reads process CPU time (user + sys) via getrusage, which has
// microsecond resolution on most Unix systems. This fixes the "n/a" CPU
// issue for fast benchmarks that completed within a single 10ms clock tick
// when the old /proc/self/stat approach was used.
func cpuTimeProc() uint64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}

	userNs := uint64(usage.Utime.Sec)*1e9 + uint64(usage.Utime.Usec)*1e3
	sysNs := uint64(usage.Stime.Sec)*1e9 + uint64(usage.Stime.Usec)*1e3

	return userNs + sysNs
}

// usageSnapshot reads the process usage counters through getrusage. Linux
// reports ru_maxrss in KiB and darwin in bytes; the snapshot holds bytes.
func usageSnapshot() rusageSnapshot {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return rusageSnapshot{}
	}

	maxRSS := uint64(usage.Maxrss)
	if runtime.GOOS != "darwin" {
		maxRSS *= 1024
	}

	return rusageSnapshot{
		userNS:              uint64(usage.Utime.Sec)*1e9 + uint64(usage.Utime.Usec)*1e3,
		sysNS:               uint64(usage.Stime.Sec)*1e9 + uint64(usage.Stime.Usec)*1e3,
		maxRSSBytes:         maxRSS,
		majorFaults:         uint64(usage.Majflt),
		voluntarySwitches:   uint64(usage.Nvcsw),
		involuntarySwitches: uint64(usage.Nivcsw),
		ok:                  true,
	}
}
