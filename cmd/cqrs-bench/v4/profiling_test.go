package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// profilingOrFail starts profiling for a test and fails when it cannot.
func profilingOrFail(t *testing.T, cpuProfile, memProfile string) func() {
	t.Helper()

	stop, err := startProfiling(profileTargets{cpu: cpuProfile, mem: memProfile})
	if err != nil {
		t.Fatalf("startProfiling(%q, %q): %v", cpuProfile, memProfile, err)
	}

	return stop
}

// TestStartProfiling_TeardownOrderFlushesBeforeClose pins the LIFO teardown
// contract: the stop func must run pprof.StopCPUProfile BEFORE closing the
// cpu-profile file (flush-then-close) and write the heap profile to disk. A
// reordered teardown closes the file first and leaves an EMPTY cpu profile on
// disk, exactly the regression this guard catches, since a valid gzip pprof
// stream is impossible unless the profiler flushed before the close.
func TestStartProfiling_TeardownOrderFlushesBeforeClose(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cpuPath := filepath.Join(dir, "cpu.pprof")
	memPath := filepath.Join(dir, "mem.pprof")

	stop := profilingOrFail(t, cpuPath, memPath)

	sink := 0

	for i := range 1000 {
		sink += i
	}

	stop()

	assertGzipFile(t, cpuPath, "cpu profile")
	assertGzipFile(t, memPath, "mem profile")
}

// assertGzipFile fails when path is missing, empty, or not a gzip stream.
func assertGzipFile(t *testing.T, path, what string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", what, err)
	}

	if !bytes.HasPrefix(content, []byte{0x1f, 0x8b}) {
		t.Fatalf("%s at %s is not a gzipped pprof stream (teardown closed before flush?): %d bytes",
			what, path, len(content))
	}
}

// TestStartProfiling_EmptyFlagsIsNoOp pins that absent flags produce a
// callable, panic-free stop func touching no files.
func TestStartProfiling_EmptyFlagsIsNoOp(t *testing.T) {
	t.Parallel()

	profilingOrFail(t, "", "")()
}

// TestStartProfiling_UnwritablePathIsAnError: a profile that cannot start is
// reported, not exited from, so the caller's cleanup still runs.
func TestStartProfiling_UnwritablePathIsAnError(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing", "cpu.pprof")

	stop, err := startProfiling(profileTargets{cpu: missing})
	if !errors.Is(err, errFlagValue) {
		t.Fatalf("startProfiling with an unwritable path: error = %v, want errFlagValue", err)
	}

	if stop != nil {
		t.Error("a profiling that did not start must not return a stop func")
	}
}

// TestProfiling_WritesBlockMutexAndTrace runs startProfiling with all five
// targets and pins what the three newer outputs look like on disk: block and
// mutex as gzip streams that decompress to a non-empty pprof body, the
// execution trace under its plain-text "go 1." header. It is not parallel
// because pprof keeps ONE process-wide CPU profile, so two parallel tests
// racing StartCPUProfile would make one of them fail to start.
func TestProfiling_WritesBlockMutexAndTrace(t *testing.T) {
	dir := t.TempDir()

	targets := profileTargets{
		cpu:   filepath.Join(dir, "cpu.pprof"),
		mem:   filepath.Join(dir, "heap.pprof"),
		block: filepath.Join(dir, "block.pprof"),
		mutex: filepath.Join(dir, "mutex.pprof"),
		trace: filepath.Join(dir, "trace.out"),
	}

	stop, err := startProfiling(targets)
	if err != nil {
		t.Fatalf("startProfiling(all five targets): %v", err)
	}

	// Work for the profilers to see: slices appended behind a contended
	// mutex (mutex and block samples), then a channel handoff between two
	// goroutines (a parked-goroutine block sample).
	kept := make([][]byte, 0, 64)

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for i := range 64 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			mu.Lock()
			defer mu.Unlock()

			kept = append(kept, make([]byte, 64))
		}()
	}

	wg.Wait()

	ping := make(chan struct{})
	pong := make(chan struct{})

	go func() {
		<-ping
		close(pong)
	}()

	ping <- struct{}{}
	<-pong

	stop()

	assertGzipFile(t, targets.cpu, "cpu profile")
	assertGzipFile(t, targets.mem, "mem profile")
	assertGzipPprofBody(t, targets.block, "block profile")
	assertGzipPprofBody(t, targets.mutex, "mutex profile")
	assertTraceFile(t, targets.trace)
}

// assertGzipPprofBody extends assertGzipFile: the file must also decompress
// cleanly to a NON-EMPTY body, which a corrupt or half-flushed stream fails.
func assertGzipPprofBody(t *testing.T, path, what string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", what, err)
	}

	if !bytes.HasPrefix(content, []byte{0x1f, 0x8b}) {
		t.Fatalf("%s at %s does not start with the gzip magic bytes: %d bytes",
			what, path, len(content))
	}

	reader, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		t.Fatalf("gzip.NewReader(%s at %s): %v", what, path, err)
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("decompress %s at %s: %v", what, path, err)
	}

	if len(body) == 0 {
		t.Fatalf("%s at %s decompresses to an empty body", what, path)
	}
}

// assertTraceFile fails when the execution trace is missing, empty, or lacks
// the plain-text "go 1." header every Go execution trace starts with.
func assertTraceFile(t *testing.T, path string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read execution trace: %v", err)
	}

	if len(content) == 0 {
		t.Fatalf("execution trace at %s is empty", path)
	}

	if !strings.HasPrefix(string(content), "go 1.") {
		prefix := content[:min(len(content), 16)]

		t.Fatalf("execution trace at %s does not start with the go 1. header: %q", path, prefix)
	}
}
