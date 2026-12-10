package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"slices"
)

// profileTargets names the optional profile files a profiling command
// writes. An empty path means "do not write that profile".
type profileTargets struct {
	cpu, mem, block, mutex, trace string
}

// startProfiling wires the profile flags onto a command: the execution trace
// and the CPU profile start now, and the returned stop func (meant for
// `defer stop()`) writes the heap, block and mutex profiles and stops what
// is running when the command returns. The trace starts first and stops
// last, so it covers every other profile. An error means profiling could
// not start and nothing is left running.
func startProfiling(target profileTargets) (func(), error) {
	var (
		teardown []func()
		err      error
	)

	if target.trace != "" {
		teardown, err = startTrace(target.trace, teardown)
		if err != nil {
			return nil, err
		}
	}

	if target.cpu != "" {
		teardown, err = startCPUProfile(target.cpu, teardown)
		if err != nil {
			stopAll(teardown)

			return nil, err
		}
	}

	if target.mem != "" {
		teardown = append(teardown, func() { writeHeapProfile(target.mem) })
	}

	if target.mutex != "" {
		runtime.SetMutexProfileFraction(1)

		teardown = append(teardown,
			func() { writeProfile("mutex", target.mutex) },
			func() { runtime.SetMutexProfileFraction(0) },
		)
	}

	if target.block != "" {
		runtime.SetBlockProfileRate(1)

		teardown = append(teardown,
			func() { writeProfile("block", target.block) },
			func() { runtime.SetBlockProfileRate(0) },
		)
	}

	return func() { stopAll(teardown) }, nil
}

// stopAll runs the teardown funcs in reverse registration order: the LIFO a
// defer stack would give. The heap profile is written first, then the CPU
// profile is stopped, then its file is closed (a close before the stop
// leaves an EMPTY CPU profile), then the trace is stopped and closed.
func stopAll(teardown []func()) {
	for _, fn := range slices.Backward(teardown) {
		fn()
	}
}

// startTrace starts the execution trace into path and registers the
// matching teardown on teardown.
func startTrace(path string, teardown []func()) ([]func(), error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("%w: --trace %s: %w", errFlagValue, path, err)
	}

	if err := trace.Start(file); err != nil {
		_ = file.Close()

		return nil, fmt.Errorf("start execution trace: %w", err)
	}

	return append(teardown,
		func() { _ = file.Close() },
		trace.Stop,
	), nil
}

// writeProfile writes the named profile (block, mutex) to path. It runs
// during teardown, when nothing can act on the failure, so it is reported as
// a warning, like writeHeapProfile.
func writeProfile(name, path string) {
	profile := pprof.Lookup(name)
	if profile == nil {
		warnf("--%sprofile %s: this binary has no %q profile", name, path, name)

		return
	}

	file, err := os.Create(path)
	if err != nil {
		warnf("--%sprofile %s: %v", name, path, err)

		return
	}

	defer func() { _ = file.Close() }()

	if err := profile.WriteTo(file, 0); err != nil {
		warnf("--%sprofile %s: %v", name, path, err)
	}
}

// startCPUProfile starts CPU profiling into cpuProfile and registers the
// matching teardown on teardown.
func startCPUProfile(cpuProfile string, teardown []func()) ([]func(), error) {
	file, err := os.Create(cpuProfile)
	if err != nil {
		return nil, fmt.Errorf("%w: --cpuprofile %s: %w", errFlagValue, cpuProfile, err)
	}

	if err := pprof.StartCPUProfile(file); err != nil {
		_ = file.Close()

		return nil, fmt.Errorf("start CPU profile: %w", err)
	}

	return append(teardown,
		func() { _ = file.Close() },
		pprof.StopCPUProfile,
	), nil
}

// writeHeapProfile writes the heap profile to path. It runs during teardown,
// when nothing can act on the failure, so it is reported as a warning.
func writeHeapProfile(path string) {
	file, err := os.Create(path)
	if err != nil {
		warnf("--memprofile %s: %v", path, err)

		return
	}

	defer func() { _ = file.Close() }()

	if err := pprof.WriteHeapProfile(file); err != nil {
		warnf("--memprofile %s: %v", path, err)
	}
}
