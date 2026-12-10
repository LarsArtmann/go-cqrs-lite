package benchkit

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-codec"
	errorfamily "github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"

	"github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/pebble/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/postgres/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// parallelTimeoutCtx marks the test as parallel and returns a context that
// auto-cancels after timeout. Consolidates the t.Parallel + WithTimeout
// boilerplate repeated across every integration test in this file.
func parallelTimeoutCtx(t *testing.T, timeout time.Duration) (context.Context, context.CancelFunc) {
	t.Helper()
	t.Parallel()

	return context.WithTimeout(context.Background(), timeout)
}

func mustRun(t *testing.T, config Config, factory Factory) *Result {
	t.Helper()

	// The verify gate runs 42+ test packages in parallel. SQLite I/O becomes
	// extremely slow under that contention, so the timeout must be generous.
	// ProfileDev is 500 events — trivially fast in isolation (<1s) but can
	// take 20s+ under full monorepo parallel load. soakTestScale widens for
	// the race detector; loadScaledCeiling additionally widens for ambient
	// host load (the checkpoint-phase deadline flakes under load 18+ came
	// from racing only the race factor).
	ctx, cancel := context.WithTimeout(context.Background(),
		loadScaledCeiling(soakTestScale(90*time.Second)))
	defer cancel()

	result, err := Run(ctx, config, factory)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	return result
}

func TestRun_Memory(t *testing.T) {
	t.Parallel()

	var factoryCalls atomic.Int32

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Warmup:      2,
	}, func() (*stack.Bundle, error) {
		factoryCalls.Add(1)

		return memory.New()
	})

	if result.Backend != "unknown" {
		t.Errorf("Backend = %q, want %q", result.Backend, "unknown")
	}

	if result.TotalEvents != ProfileDev.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d",
			result.TotalEvents, ProfileDev.TotalEvents())
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0, expected nonzero")
	}

	if result.WriteThroughput <= 0 {
		t.Error("WriteThroughput is 0, expected positive")
	}

	if result.LoadLatency.Count == 0 {
		t.Error("LoadLatency.Count is 0, expected nonzero")
	}

	if result.ReadModelSet.Count == 0 {
		t.Error("ReadModelSet.Count is 0, expected nonzero")
	}

	if result.Memory.Delta > 1<<30 { // > 1GB is suspicious for a dev profile
		t.Errorf("Memory.Delta = %d, expected < 1GB", result.Memory.Delta)
	}

	// Warmup uses a separate Bundle, so factory is called twice:
	// once for measurement, once for warmup.
	if got := factoryCalls.Load(); got != 2 {
		t.Errorf("factory called %d times, want 2 (measurement + separate warmup bundle)", got)
	}
}

func TestRun_Memory_WithDiskPath(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "memory",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return memory.New()
	})

	// Memory backend doesn't write to disk, so disk size should be 0
	if result.Disk.DatabaseBytes != 0 {
		t.Errorf("Disk.DatabaseBytes = %d, expected 0 for memory backend",
			result.Disk.DatabaseBytes)
	}

	// But event bytes should be tracked
	if result.Disk.EventBytes <= 0 {
		t.Error("Disk.EventBytes is 0, expected positive")
	}
}

func TestRun_SQLite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})

	if result.Backend != "sqlite" {
		t.Errorf("Backend = %q, want %q", result.Backend, "sqlite")
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0")
	}

	if result.LoadLatency.Count == 0 {
		t.Error("LoadLatency.Count is 0")
	}

	// SQLite should have journal scanning support
	if result.ReadAllTime == 0 {
		t.Error("ReadAllTime is 0, expected journal support")
	}
}

func TestRun_SQLite_ReadModelAndJournal(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})

	if result.ReadModelGet.Count == 0 {
		t.Error("ReadModelGet.Count is 0")
	}

	if result.ReadModelSet.Count == 0 {
		t.Error("ReadModelSet.Count is 0")
	}

	if result.ReadAllTime <= 0 {
		t.Error("ReadAllTime should be positive")
	}
}

func TestCompare(t *testing.T) {
	// ~36s under -race standalone; the previous fixed 150s blew past itself on
	// 2026-10-27 with no code change, because the suite runs four PACKAGES in
	// parallel and duckdbengine's 231s of CGo work held the CPU. Scale with the
	// ambient load like the other timing ceilings here — a fixed number is a
	// flake waiting for a busy host.
	ctx, cancel := parallelTimeoutCtx(t, compareCeiling(150*time.Second))
	defer cancel()

	results, err := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"memory": func() (*stack.Bundle, error) { return memory.New() },
		"sqlite": func() (*stack.Bundle, error) {
			return sqlite.New(filepath.Join(t.TempDir(), "cmp.db"))
		},
	})
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}

	if results["memory"] == nil || results["memory"].Error != "" {
		t.Error("memory result is missing or errored")
	}

	if results["sqlite"] == nil || results["sqlite"].Error != "" {
		t.Error("sqlite result is missing or errored")
	}
}

func TestCompare_WithFailure(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, compareCeiling(10*time.Second))
	defer cancel()

	results, err := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"good": func() (*stack.Bundle, error) { return memory.New() },
		"bad": func() (*stack.Bundle, error) {
			return nil, errTestFactory
		},
	})
	if err != nil {
		t.Fatalf("Compare should not fail entirely: %v", err)
	}

	if results["good"].Error != "" {
		t.Errorf("good result has error: %s", results["good"].Error)
	}

	if results["bad"].Error == "" {
		t.Error("bad result should have an error message")
	}
}

func TestPrintReport(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "memory",
	}, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	PrintReport(&buf, result)

	output := buf.String()
	if !strings.Contains(output, "Benchmark:") {
		t.Error("PrintReport output missing 'Benchmark:' header")
	}

	if !strings.Contains(output, "Write Performance") {
		t.Error("PrintReport output missing 'Write Performance' section")
	}
}

func TestPrintComparison(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, compareCeiling(30*time.Second))
	defer cancel()

	results, _ := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"memory": func() (*stack.Bundle, error) { return memory.New() },
	})

	var buf bytes.Buffer
	PrintComparison(&buf, results)

	output := buf.String()
	if !strings.Contains(output, "Backend Comparison") {
		t.Error("PrintComparison output missing header")
	}

	if !strings.Contains(output, "memory") {
		t.Error("PrintComparison output missing 'memory' row")
	}
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "memory",
	}, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	if err := WriteJSON(&buf, result); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	if !strings.Contains(buf.String(), `"backend": "memory"`) {
		t.Error("WriteJSON output missing backend field")
	}
}

func TestPrintMarkdown(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, compareCeiling(30*time.Second))
	defer cancel()

	results, _ := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"memory": func() (*stack.Bundle, error) { return memory.New() },
	})

	var buf bytes.Buffer
	PrintMarkdown(&buf, results)

	output := buf.String()
	if !strings.Contains(output, "| Backend |") {
		t.Error("PrintMarkdown output missing table header")
	}

	if !strings.Contains(output, "| memory |") {
		t.Error("PrintMarkdown output missing memory row")
	}

	var header string

	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "| Backend ") {
			header = line

			break
		}
	}

	if header == "" {
		t.Fatal("PrintMarkdown output missing header line")
	}

	if !strings.Contains(header, "| On-CPU |") {
		t.Error("PrintMarkdown header missing On-CPU column")
	}

	if !strings.Contains(header, "| Bound |") {
		t.Error("PrintMarkdown header missing Bound column")
	}

	var memoryRow string

	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "| memory ") {
			memoryRow = line

			break
		}
	}

	if memoryRow == "" {
		t.Fatal("PrintMarkdown output missing memory data row")
	}

	verdicts := []string{"cpu", "offCpu", "memoryPressure", "io", "inconclusive"}
	foundVerdict := false

	for _, v := range verdicts {
		// Whole-cell match: the | borders rule out a verdict embedded
		// inside another word.
		if strings.Contains(memoryRow, "| "+v+" |") {
			foundVerdict = true

			break
		}
	}

	if !foundVerdict {
		t.Errorf("memory row has no whole Bound verdict cell, got: %s", memoryRow)
	}
}

func TestRun_FactoryError(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	_, err := Run(ctx, Config{Profile: ProfileDev}, func() (*stack.Bundle, error) {
		return nil, errTestFactory
	})

	if err == nil {
		t.Fatal("expected error from factory failure, got nil")
	}

	if !strings.Contains(err.Error(), "factory") {
		t.Errorf("error should mention factory, got: %v", err)
	}
}

func TestRun_NilBundle(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	_, err := Run(ctx, Config{Profile: ProfileDev}, func() (*stack.Bundle, error) {
		return nil, nil
	})

	if err == nil {
		t.Fatal("expected error for nil bundle, got nil")
	}

	if !strings.Contains(err.Error(), "nil bundle") {
		t.Errorf("error should mention nil bundle, got: %v", err)
	}
}

func TestRun_NilEventSink(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	_, err := Run(ctx, Config{Profile: ProfileDev}, func() (*stack.Bundle, error) {
		b, _ := memory.New()
		b.EventSink = nil

		return b, nil
	})

	if err == nil {
		t.Fatal("expected error for nil EventSink, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete_bundle") {
		t.Errorf("error should mention incomplete_bundle, got: %v", err)
	}
}

func TestRun_NilEventSource(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	_, err := Run(ctx, Config{Profile: ProfileDev}, func() (*stack.Bundle, error) {
		b, _ := memory.New()
		b.EventSource = nil

		return b, nil
	})

	if err == nil {
		t.Fatal("expected error for nil EventSource, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete_bundle") {
		t.Errorf("error should mention incomplete_bundle, got: %v", err)
	}
}

func TestRun_ClosedStore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// Load-scaled: under parallel-suite load the ctx can expire during setup
	// before phase 1 touches the closed store; Run then fails fast with
	// "benchmark context expired before any phase ran" instead of silently
	// skipping every phase (the historical nil-error flake).
	ctx, cancel := context.WithTimeout(context.Background(), loadScaledCeiling(10*time.Second))
	defer cancel()

	_, err := Run(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) {
		b, bErr := sqlite.New(filepath.Join(dir, "closed.db"))
		if bErr != nil {
			return nil, bErr
		}

		_ = b.Close()

		return b, nil
	})

	if err == nil {
		t.Fatal("expected error from closed store, got nil")
	}
}

// TestRun_ExpiredContext_ReturnsError pins the not-started semantics: when
// the caller's deadline (not a Duration window) expires before any phase
// ran, Run must report an error — a fully context-skipped run must never
// look successful. Regression pin for the 2026-09-07/08 full-suite flake
// where a loaded host burned the whole test ctx in setup and every phase
// "gracefully" skipped, yielding (partial result, nil).
func TestRun_ExpiredContext_ReturnsError(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond) // guarantee expiry before Run starts

	result, err := Run(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if err == nil {
		t.Fatal("expected error from expired context, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result on not-started run, got %+v", result)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Transient {
		t.Errorf("error family = %s, want Transient: %v", family, err)
	}
}

func TestRun_DurationAborts(t *testing.T) {
	t.Parallel()

	// Use a profile large enough that it cannot finish within the duration.
	// 10K streams is plenty — setup is fast even under -race.
	bigProfile := Profile{
		Name: "test-duration", Streams: 10_000, EventsPerStream: 10,
		Concurrency: 1, ReadRatio: 0.5, BatchSize: 1,
	}

	start := time.Now()

	result := mustRun(t, Config{
		Profile:     bigProfile,
		PayloadSize: 64,
		Duration:    5 * time.Millisecond,
	}, func() (*stack.Bundle, error) { return memory.New() })

	elapsed := time.Since(start)

	// Hang detection only: parallel verify load inflates setup + teardown
	// wall-clock well past 10x regardless of the race detector, so the ceiling
	// must be generous. A true hang is still caught by the go test timeout.
	hangThreshold := loadScaledCeiling(30 * time.Second)

	// The run should finish quickly.
	if elapsed > hangThreshold {
		t.Errorf("run took %v with Duration=5ms; expected < %v", elapsed, hangThreshold)
	}

	// The duration cap should prevent all events from being written.
	if result.TotalEvents >= bigProfile.TotalEvents() {
		t.Errorf("TotalEvents = %d, expected < %d (duration should have limited writes)",
			result.TotalEvents, bigProfile.TotalEvents())
	}
}

func TestRun_CancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled before the run starts

	start := time.Now()

	result, err := Run(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	elapsed := time.Since(start)

	// Hang detection only: parallel verify load inflates wall-clock well past
	// 10x regardless of the race detector, so the ceiling must be generous.
	// A true hang is still caught by the go test timeout.
	hangThreshold := loadScaledCeiling(30 * time.Second)

	// Must not hang.
	if elapsed > hangThreshold {
		t.Errorf("run with cancelled context took %v, expected < %v", elapsed, hangThreshold)
	}

	// With pre-cancelled context, either an error occurs or only a partial
	// result is returned. Both are acceptable; a hang or full completion
	// would indicate the context deadline is not respected.
	if err == nil && result.TotalEvents >= ProfileDev.TotalEvents() {
		t.Errorf(
			"TotalEvents = %d (full completion) with pre-cancelled context; deadline not respected",
			result.TotalEvents,
		)
	}
}

func TestReadRatio(t *testing.T) {
	t.Parallel()

	// Use the same profile base but vary ReadRatio to verify the number of
	// read passes changes the LoadLatency sample count.
	base := Profile{
		Name: "test-ratio", Streams: 50, EventsPerStream: 5,
		Concurrency: 1, ReadRatio: 0.1, BatchSize: 1,
	}

	writeHeavy := base
	writeHeavy.ReadRatio = 0.1 // readPassesFor → 1 pass

	readHeavy := base
	readHeavy.ReadRatio = 0.8 // readPassesFor → 8 passes

	whResult := mustRun(t, Config{Profile: writeHeavy, PayloadSize: 64},
		func() (*stack.Bundle, error) { return memory.New() })

	rhResult := mustRun(t, Config{Profile: readHeavy, PayloadSize: 64},
		func() (*stack.Bundle, error) { return memory.New() })

	// WriteHeavy (1 pass) → 50 reads; ReadHeavy (8 passes) → 400 reads.
	whExpected := int64(writeHeavy.Streams * 1)
	rhExpected := int64(readHeavy.Streams * 8)

	if whResult.LoadLatency.Count != whExpected {
		t.Errorf("WriteHeavy LoadLatency.Count = %d, want %d (1 pass × %d streams)",
			whResult.LoadLatency.Count, whExpected, writeHeavy.Streams)
	}

	if rhResult.LoadLatency.Count != rhExpected {
		t.Errorf("ReadHeavy LoadLatency.Count = %d, want %d (8 passes × %d streams)",
			rhResult.LoadLatency.Count, rhExpected, readHeavy.Streams)
	}

	if rhResult.LoadLatency.Count <= whResult.LoadLatency.Count {
		t.Errorf("ReadHeavy reads (%d) should exceed WriteHeavy reads (%d)",
			rhResult.LoadLatency.Count, whResult.LoadLatency.Count)
	}
}

func TestReadPassesFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		ratio float64
		want  int
	}{
		{0.0, 1},
		{0.1, 1},
		{0.2, 2},
		{0.3, 3},
		{0.5, 5},
		{0.8, 8},
		{1.0, 10},
	}

	for _, tt := range tests {
		got := readPassesFor(tt.ratio)
		if got != tt.want {
			t.Errorf("readPassesFor(%.1f) = %d, want %d", tt.ratio, got, tt.want)
		}
	}
}

// ── Config validation tests ──

func TestConfig_Validation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name   string
		config Config
		errMsg string
	}{
		{
			name: "zero streams",
			config: Config{
				Profile: Profile{Name: "test", Streams: 0, EventsPerStream: 5, BatchSize: 1},
			},
			errMsg: "Streams",
		},
		{
			name: "zero events per stream",
			config: Config{
				Profile: Profile{Name: "test", Streams: 10, EventsPerStream: 0, BatchSize: 1},
			},
			errMsg: "EventsPerStream",
		},
		{
			name: "zero batch size",
			config: Config{
				Profile: Profile{Name: "test", Streams: 10, EventsPerStream: 5, BatchSize: 0},
			},
			errMsg: "BatchSize",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := Run(ctx, tt.config, func() (*stack.Bundle, error) { return memory.New() })
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tt.name)
			}

			if !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("error should mention %s, got: %v", tt.errMsg, err)
			}

			errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
		})
	}
}

// ── Warmup tests ──

func TestRun_WarmupFactoryError(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	callCount := atomic.Int32{}

	_, err := Run(ctx, Config{
		Profile: ProfileDev,
		Warmup:  3,
	}, func() (*stack.Bundle, error) {
		n := callCount.Add(1)
		if n == 1 {
			return memory.New() // measurement bundle OK
		}

		return nil, errTest("warmup factory boom")
	})

	if err == nil {
		t.Fatal("expected error from warmup factory failure")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
}

func TestRun_WarmupEventsInResult(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Warmup:      5,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.WarmupEvents != 5 {
		t.Errorf("WarmupEvents = %d, want 5", result.WarmupEvents)
	}
}

func TestRun_NoWarmupFactoryOnce(t *testing.T) {
	t.Parallel()

	callCount := atomic.Int32{}

	mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Warmup:      0,
	}, func() (*stack.Bundle, error) {
		callCount.Add(1)

		return memory.New()
	})

	if got := callCount.Load(); got != 1 {
		t.Errorf("factory called %d times with Warmup=0, want 1", got)
	}
}

// ── Codec tests ──

func TestRun_CBOR(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Codec:       codec.CBORCodec{},
		Backend:     "memory-cbor",
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.Codec != "cbor" {
		t.Errorf("Codec = %q, want %q", result.Codec, "cbor")
	}

	if result.TotalEvents != ProfileDev.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d", result.TotalEvents, ProfileDev.TotalEvents())
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0 for CBOR run")
	}
}

func TestRun_CBOREncoding(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 256,
		Codec:       codec.CBORCodec{},
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.Codec != "cbor" {
		t.Errorf("Codec = %q, want 'cbor'", result.Codec)
	}
}

// ── Pebble backend tests ──

func TestRun_Pebble(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "pebble",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		b, err := pebble.New(dir)
		if err != nil {
			return nil, err
		}

		return b.Bundle, nil
	})

	if result.Backend != "pebble" {
		t.Errorf("Backend = %q, want 'pebble'", result.Backend)
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0 for pebble")
	}

	if result.LoadLatency.Count == 0 {
		t.Error("LoadLatency.Count is 0 for pebble")
	}
}

func TestRun_Pebble_DiskMeasurement(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "pebble",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		b, err := pebble.New(dir)
		if err != nil {
			return nil, err
		}

		return b.Bundle, nil
	})

	if result.Disk.DatabaseBytes <= 0 {
		t.Errorf("Disk.DatabaseBytes = %d, expected > 0 for pebble with disk path",
			result.Disk.DatabaseBytes)
	}

	if result.Disk.EventBytes <= 0 {
		t.Error("Disk.EventBytes should be positive")
	}
}

// ── SQLite Duration test ──

func TestRun_SQLite_DurationAborts(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	bigProfile := Profile{
		Name: "test-duration-sqlite", Streams: 50_000, EventsPerStream: 10,
		Concurrency: 1, ReadRatio: 0.5, BatchSize: 1,
	}

	start := time.Now()

	result, err := Run(context.Background(), Config{
		Profile:     bigProfile,
		PayloadSize: 64,
		Duration:    10 * time.Millisecond,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})
	elapsed := time.Since(start)

	// Hang detection only: parallel verify load inflates setup + teardown
	// wall-clock well past 10x regardless of the race detector (SQLite CGo
	// setup included), so the ceiling must be generous. A true hang is still
	// caught by the go test timeout.
	hangThreshold := loadScaledCeiling(30 * time.Second)

	// SQLite respects context deadlines via SQL query cancellation.
	// This can return either a partial result or an error — both are correct.
	if err != nil {
		// Error path: verify it's classified and not a hang
		if elapsed > hangThreshold {
			t.Errorf("SQLite run took %v with Duration=10ms; expected < %v", elapsed, hangThreshold)
		}

		return
	}

	if elapsed > hangThreshold {
		t.Errorf("SQLite run took %v with Duration=10ms; expected < %v", elapsed, hangThreshold)
	}

	if result.TotalEvents >= bigProfile.TotalEvents() {
		t.Errorf("TotalEvents = %d, expected < %d (duration should have limited writes)",
			result.TotalEvents, bigProfile.TotalEvents())
	}
}

// ── ClosedStore error message ──

func TestRun_ClosedStore_ErrorMessage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), loadScaledCeiling(10*time.Second))
	defer cancel()

	_, err := Run(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) {
		b, bErr := sqlite.New(filepath.Join(dir, "closed.db"))
		if bErr != nil {
			return nil, bErr
		}
		_ = b.Close()

		return b, nil
	})

	if err == nil {
		t.Fatal("expected error from closed store")
	}

	// The error should be classified as a known family
	family := errorfamily.Classify(err)
	switch family {
	case errorfamily.Rejection, errorfamily.Conflict,
		errorfamily.Transient, errorfamily.Infrastructure, errorfamily.Corruption,
		errorfamily.Orchestration:
		// OK
	default:
		t.Errorf("error should be classified, got %s: %v", family, err)
	}
}

// ── Compare with 3+ backends ──

func TestCompare_ThreeBackends(t *testing.T) {
	// 150s matches the heavy-suite precedent above: three full bundles
	// (memory+sqlite CGO+pebble) blew the old 60s deadline under CI runner
	// contention (observed 60.36s deadline-exceeded on 2026-10-14) while
	// taking ~30s locally under host load.
	ctx, cancel := parallelTimeoutCtx(t, compareCeiling(150*time.Second))
	defer cancel()

	dir := t.TempDir()

	results, err := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"memory": func() (*stack.Bundle, error) { return memory.New() },
		"sqlite": func() (*stack.Bundle, error) {
			return sqlite.New(filepath.Join(t.TempDir(), "cmp.db"))
		},
		"pebble": func() (*stack.Bundle, error) {
			b, pErr := pebble.New(filepath.Join(t.TempDir(), "cmp-pebble"))
			if pErr != nil {
				return nil, pErr
			}

			return b.Bundle, nil
		},
	})
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("len(results) = %d, want 3", len(results))
	}

	for _, name := range []string{"memory", "sqlite", "pebble"} {
		if results[name] == nil {
			t.Errorf("results[%q] is nil", name)

			continue
		}
		if results[name].Error != "" {
			t.Errorf("results[%q].Error = %q", name, results[name].Error)
		}
	}

	_ = dir
}

// ── BatchSize > 1 test ──

func TestRun_BatchSize(t *testing.T) {
	t.Parallel()

	batchProfile := Profile{
		Name: "test-batch", Streams: 100, EventsPerStream: 10,
		Concurrency: 1, ReadRatio: 0.2, BatchSize: 5,
	}

	result := mustRun(t, Config{
		Profile:     batchProfile,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.TotalEvents != batchProfile.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d", result.TotalEvents, batchProfile.TotalEvents())
	}

	// With BatchSize=5 and 10 events/stream, there should be 2 Save calls per stream
	// (100 streams × 2 calls = 200 latency samples)
	expectedSamples := int64(
		batchProfile.Streams * (batchProfile.EventsPerStream / batchProfile.BatchSize),
	)
	if result.WriteLatency.Count != expectedSamples {
		t.Errorf("WriteLatency.Count = %d, want %d (streams × (events/batch))",
			result.WriteLatency.Count, expectedSamples)
	}
}

// ── High concurrency test ──

func TestRun_HighConcurrency(t *testing.T) {
	t.Parallel()

	concurrentProfile := Profile{
		Name: "test-concurrent", Streams: 200, EventsPerStream: 3,
		Concurrency: 16, ReadRatio: 0.5, BatchSize: 1,
	}

	result := mustRun(t, Config{
		Profile:     concurrentProfile,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.TotalEvents != concurrentProfile.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d", result.TotalEvents, concurrentProfile.TotalEvents())
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0")
	}

	// ReadHeavy (0.5 → 5 passes) → 200 × 5 = 1000 reads
	expectedReads := int64(concurrentProfile.Streams * 5)
	if result.LoadLatency.Count != expectedReads {
		t.Errorf("LoadLatency.Count = %d, want %d", result.LoadLatency.Count, expectedReads)
	}
}

// ── SkipPhases tests ──

func TestRun_SkipReads(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		SkipReads:   true,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.LoadLatency.Count != 0 {
		t.Errorf("LoadLatency.Count = %d, want 0 (reads skipped)",
			result.LoadLatency.Count)
	}

	if result.ReadAllTime != 0 {
		t.Errorf("ReadAllTime = %v, want 0 (reads skipped)", result.ReadAllTime)
	}
}

func TestRun_SkipReadModels(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:        ProfileDev,
		PayloadSize:    64,
		SkipReadModels: true,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.ReadModelSet.Count != 0 {
		t.Errorf("ReadModelSet.Count = %d, want 0 (read models skipped)",
			result.ReadModelSet.Count)
	}

	if result.ReadModelGet.Count != 0 {
		t.Errorf("ReadModelGet.Count = %d, want 0 (read models skipped)",
			result.ReadModelGet.Count)
	}
}

func TestRun_SkipProjections(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:         ProfileDev,
		PayloadSize:     64,
		SkipProjections: true,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.ProjectionEvents != 0 {
		t.Errorf("ProjectionEvents = %d, want 0 (projections skipped)",
			result.ProjectionEvents)
	}
}

// ── Error classification test ──

func TestErrorClassification(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want errorfamily.Family
	}{
		{"ErrInvalidConfig", ErrInvalidConfig, errorfamily.Rejection},
		{"ErrFactoryFailed", ErrFactoryFailed, errorfamily.Infrastructure},
		{"ErrNilBundle", ErrNilBundle, errorfamily.Infrastructure},
		{"ErrIncompleteBundle", ErrIncompleteBundle, errorfamily.Infrastructure},
		{"ErrWarmupFailed", ErrWarmupFailed, errorfamily.Transient},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := errorfamily.Classify(tc.err); got != tc.want {
				t.Fatalf("Classify(%s) = %s, want %s", tc.name, got, tc.want)
			}
		})
	}
}

var errTestFactory error = errTest("factory failed")

type errTest string

func (e errTest) Error() string { return string(e) }

// ── Concurrency override test ──

func TestConfig_ConcurrencyOverride(t *testing.T) {
	t.Parallel()

	// Profile says 1 goroutine, Config overrides to 8.
	profile := Profile{
		Name: "test-override", Streams: 100, EventsPerStream: 5,
		Concurrency: 1, ReadRatio: 0.2, BatchSize: 1,
	}

	result := mustRun(t, Config{
		Profile:     profile,
		PayloadSize: 64,
		Concurrency: 8, // override profile's 1
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.TotalEvents != profile.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d", result.TotalEvents, profile.TotalEvents())
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0")
	}
}

// ── SQLite ReadFromTime test ──

func TestRun_SQLite_ReadFromTime(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})

	if result.ReadAllTime <= 0 {
		t.Error("ReadAllTime should be positive for SQLite (Journal supported)")
	}

	if result.ReadFromTime <= 0 {
		t.Error("ReadFromTime should be positive for SQLite (SeekableJournal supported)")
	}
}

// ── Pebble DiskSizer interface test ──

func TestRun_Pebble_DiskSizerInterface(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// When Pebble registers WithDiskSize, DiskSize() returns the precise
	// on-disk size from Pebble's internal metrics. Since we don't set
	// DiskPath, the only way to get non-zero disk bytes is via DiskSizer.
	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "pebble",
		// Deliberately NOT setting DiskPath — DiskSizer must provide the value.
	}, func() (*stack.Bundle, error) {
		b, err := pebble.New(dir)
		if err != nil {
			return nil, err
		}

		return b.Bundle, nil
	})

	if result.Disk.DatabaseBytes <= 0 {
		t.Errorf("Disk.DatabaseBytes = %d, expected > 0 via DiskSizer (no DiskPath set)",
			result.Disk.DatabaseBytes)
	}
}

// ── Repeat (multi-sample averaging) tests ──

func TestRun_Repeat(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile: ProfileDev,
		Repeat:  3,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.RepeatCount != 3 {
		t.Errorf("RepeatCount = %d, expected 3", result.RepeatCount)
	}

	if len(result.RepeatSamples) != 3 {
		t.Fatalf("RepeatSamples len = %d, expected 3", len(result.RepeatSamples))
	}

	if result.RepeatMin <= 0 || result.RepeatMax <= 0 {
		t.Errorf("RepeatMin=%v, RepeatMax=%v, expected both > 0",
			result.RepeatMin, result.RepeatMax)
	}

	if result.RepeatMin > result.RepeatMax {
		t.Errorf("RepeatMin (%v) > RepeatMax (%v)", result.RepeatMin, result.RepeatMax)
	}

	for i := 1; i < len(result.RepeatSamples); i++ {
		if result.RepeatSamples[i] < result.RepeatSamples[i-1] {
			t.Errorf("RepeatSamples not sorted ascending at index %d", i)

			break
		}
	}

	if result.WriteThroughput <= 0 {
		t.Error("median result should have positive throughput")
	}
}

func TestRun_RepeatSingleRun(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile: ProfileDev,
		Repeat:  1, // same as no repeat
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.RepeatCount != 0 {
		t.Errorf("RepeatCount = %d, expected 0 for Repeat=1", result.RepeatCount)
	}
}

// ── CPU measurement consistency test ──

func TestRun_CPUConsistency(t *testing.T) {
	t.Parallel()

	// Use a profile large enough to produce measurable CPU time.
	result := mustRun(t, Config{
		Profile:     ProfileSmall,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.CPU.Before > result.CPU.After {
		t.Errorf("CPU.Before (%d) > CPU.After (%d)", result.CPU.Before, result.CPU.After)
	}

	// CPU delta should be non-zero for a workload of this size.
	// (On very fast machines the delta might be tiny but should still be > 0.)
	if result.CPU.Delta == 0 {
		t.Log("CPU.Delta = 0; possible on extremely fast machines or non-Unix platforms")
	}
}

// ── DiskSizer fallback test (no DiskSizer, uses DiskPath walk) ──

func TestRun_DiskSizerFallback(t *testing.T) {
	t.Parallel()

	// Memory backend has no DiskSizer. With DiskPath set but no files,
	// disk bytes should be 0 (or very small). This verifies the fallback
	// path (filesystem walk) is used when DiskSizer is not implemented.
	result := mustRun(t, Config{
		Profile:  ProfileDev,
		DiskPath: t.TempDir(),
	}, func() (*stack.Bundle, error) { return memory.New() })

	// Memory backend writes nothing to disk, so DatabaseBytes should be 0.
	if result.Disk.DatabaseBytes > 0 {
		t.Errorf("Disk.DatabaseBytes = %d for memory backend with empty DiskPath,"+
			" expected 0", result.Disk.DatabaseBytes)
	}
}

// ── Postgres backend test (testcontainers when POSTGRES_TEST_DSN unset) ──

func TestRun_Postgres(t *testing.T) {
	t.Parallel()

	dsn := benchPostgresDSN(t)

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Backend:     "postgres",
	}, func() (*stack.Bundle, error) {
		return postgres.New(dsn)
	})

	if result.Backend != "postgres" {
		t.Errorf("Backend = %q, want 'postgres'", result.Backend)
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0 for postgres")
	}

	if result.LoadLatency.Count == 0 {
		t.Error("LoadLatency.Count is 0 for postgres")
	}

	if result.ReadAllTime <= 0 {
		t.Error("ReadAllTime should be positive for postgres (Journal supported)")
	}

	if result.ReadFromTime <= 0 {
		t.Error("ReadFromTime should be positive for postgres (SeekableJournal supported)")
	}
}

func TestRun_Postgres_Recovery(t *testing.T) {
	t.Parallel()

	dsn := benchPostgresDSN(t)

	result := mustRun(t, Config{
		Profile:        ProfileDev,
		PayloadSize:    64,
		Backend:        "postgres",
		Recovery:       true,
		SkipSnapshot:   true, // snapshot populate writes extra events to existing streams
		SkipBatchWrite: true, // batch-write phase inflates journal event count
	}, func() (*stack.Bundle, error) {
		return postgres.New(dsn)
	})

	if result.RecoveryTime <= 0 {
		t.Error("RecoveryTime should be positive for postgres")
	}

	// Postgres is persistent — all written events should be recovered. SkipSnapshot
	// keeps the recovered count exactly at the write-phase total.
	if result.RecoveredEvents != ProfileDev.TotalEvents() {
		t.Errorf("RecoveredEvents = %d, want %d (postgres is persistent)",
			result.RecoveredEvents, ProfileDev.TotalEvents())
	}
}

// ── Analytical profile test ──

func TestProfileAnalytical(t *testing.T) {
	t.Parallel()

	profile, ok := ProfileByName("analytical")
	if !ok {
		t.Fatal("ProfileByName(\"analytical\") not found")
	}

	if profile.JournalScans != 5 {
		t.Errorf("JournalScans = %d, want 5", profile.JournalScans)
	}

	if profile.ReadRatio != 0.9 {
		t.Errorf("ReadRatio = %.1f, want 0.9", profile.ReadRatio)
	}

	// readPassesFor(0.9) = 9 passes
	if readPassesFor(profile.ReadRatio) != 9 {
		t.Errorf("readPassesFor(%.1f) = %d, want 9",
			profile.ReadRatio, readPassesFor(profile.ReadRatio))
	}
}

func TestRun_AnalyticalJournalScans(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// Use a small custom profile with JournalScans=5 to test the scan
	// loop without the full analytical profile's 100K events.
	analyticalSmall := Profile{
		Name: "analytical-small", Streams: 100, EventsPerStream: 5,
		Concurrency: 4, ReadRatio: 0.9, BatchSize: 1,
		JournalScans: 5,
	}

	result := mustRun(t, Config{
		Profile:     analyticalSmall,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})

	// SQLite supports both Journal and SeekableJournal
	if result.ReadAllTime <= 0 {
		t.Error("ReadAllTime should be positive (5 journal scans)")
	}

	if result.ReadFromTime <= 0 {
		t.Error("ReadFromTime should be positive (5 journal scans)")
	}

	// Compare against a single-scan run to verify JournalScans increases time.
	singleScan := analyticalSmall
	singleScan.JournalScans = 1

	singleResult := mustRun(t, Config{
		Profile:     singleScan,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "dev.db"))
	})

	// 5 scans should take longer than 1 scan on the same data.
	// This timing comparison is inherently unreliable under parallel test
	// execution (OS disk cache, CPU contention, SQLite page cache warming).
	// Always treat as a soft check — the hard assertion (ReadAllTime > 0,
	// ReadFromTime > 0) above already proves the scan loop ran.
	if result.ReadAllTime <= singleResult.ReadAllTime {
		t.Logf("note: 5-scan ReadAllTime (%v) <= 1-scan (%v), timing noise",
			result.ReadAllTime, singleResult.ReadAllTime)
	}
}

// ── Real kv.Store projection handler test ──

func TestRun_ProjectionWithKVStore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(filepath.Join(dir, "bench.db"))
	})

	if result.ProjectionEvents == 0 {
		t.Error("ProjectionEvents is 0, expected nonzero for kv.Store-backed projection")
	}
}

// ── Recovery (durability) tests ──

func TestRun_Recovery_SQLite(t *testing.T) {
	t.Parallel() //art-dupl:accept standard test setup

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "bench.db")

	result := mustRun(t, Config{
		Profile:        ProfileDev,
		PayloadSize:    64,
		Backend:        "sqlite",
		DiskPath:       dir,
		Recovery:       true,
		SkipSnapshot:   true, // snapshot populate writes extra events to existing streams
		SkipBatchWrite: true, // batch-write phase inflates journal event count
	}, func() (*stack.Bundle, error) {
		return sqlite.New(dbPath)
	})

	if result.RecoveryTime <= 0 {
		t.Error("RecoveryTime should be positive for SQLite")
	}

	// SQLite is persistent — all written events should be recovered.
	if result.RecoveredEvents != ProfileDev.TotalEvents() {
		t.Errorf("RecoveredEvents = %d, want %d (all events should survive close+reopen)",
			result.RecoveredEvents, ProfileDev.TotalEvents())
	}
}

func TestRun_Recovery_Memory(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:  ProfileDev,
		Recovery: true,
	}, func() (*stack.Bundle, error) { return memory.New() })

	// Memory backend: reopening creates an empty store, so no events recovered.
	if result.RecoveredEvents != 0 {
		t.Errorf("RecoveredEvents = %d, want 0 for memory backend (no persistence)",
			result.RecoveredEvents)
	}
}

func TestRun_Recovery_Pebble(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	result := mustRun(t, Config{
		Profile:        ProfileDev,
		PayloadSize:    64,
		Backend:        "pebble",
		DiskPath:       dir,
		Recovery:       true,
		SkipSnapshot:   true, // snapshot populate writes extra events to existing streams
		SkipBatchWrite: true, // batch-write phase inflates journal event count
	}, func() (*stack.Bundle, error) {
		b, err := pebble.New(dir)
		if err != nil {
			return nil, err
		}

		return b.Bundle, nil
	})

	if result.RecoveryTime <= 0 {
		t.Error("RecoveryTime should be positive for Pebble")
	}

	if result.RecoveredEvents != ProfileDev.TotalEvents() {
		t.Errorf("RecoveredEvents = %d, want %d (Pebble is persistent)",
			result.RecoveredEvents, ProfileDev.TotalEvents())
	}
}

// ── Production replay (ReplayOnly) tests ──

func TestRun_ReplayOnly_SQLite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "bench.db")

	// Phase 1: write events to a SQLite store.
	// SkipRawSink, SkipJourney, SkipMixed, and SkipSnapshot because these phases write
	// events to the same database, which would inflate the journal event
	// count discovered during replay.
	writeResult := mustRun(t, Config{
		Profile:        ProfileDev,
		PayloadSize:    64,
		Backend:        "sqlite",
		DiskPath:       dir,
		SkipRawSink:    true,
		SkipJourney:    true,
		SkipMixed:      true,
		SkipSnapshot:   true,
		SkipBatchWrite: true,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(dbPath)
	})

	if writeResult.TotalEvents != ProfileDev.TotalEvents() {
		t.Fatalf("write phase: TotalEvents = %d, want %d",
			writeResult.TotalEvents, ProfileDev.TotalEvents())
	}

	// Phase 2: replay the same store without writing.
	replayResult := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "sqlite",
		DiskPath:    dir,
		ReplayOnly:  true,
	}, func() (*stack.Bundle, error) {
		return sqlite.New(dbPath)
	})

	// Replay should discover the same number of events from the journal.
	if replayResult.TotalEvents != ProfileDev.TotalEvents() {
		t.Errorf("replay TotalEvents = %d, want %d (should match written events)",
			replayResult.TotalEvents, ProfileDev.TotalEvents())
	}

	// No write latency (write phase skipped).
	if replayResult.WriteLatency.Count != 0 {
		t.Errorf("replay WriteLatency.Count = %d, want 0 (write phase skipped)",
			replayResult.WriteLatency.Count)
	}

	// Read latency should be populated (loading existing streams).
	if replayResult.LoadLatency.Count == 0 {
		t.Error("replay LoadLatency.Count is 0, expected nonzero (loading existing streams)")
	}

	// Journal scans should work.
	if replayResult.ReadAllTime <= 0 {
		t.Error("replay ReadAllTime should be positive")
	}
}

func TestRun_ReplayOnly_NoJournal(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 5*time.Second)
	defer cancel()

	// Memory backend has no Journal — should return ErrIncompleteBundle.
	_, err := Run(ctx, Config{
		Profile:    ProfileDev,
		ReplayOnly: true,
	}, func() (*stack.Bundle, error) {
		b, _ := memory.New()
		b.Journal = nil
		b.SeekableJournal = nil

		return b, nil
	})

	if err == nil {
		t.Fatal("expected error for ReplayOnly without Journal/SeekableJournal")
	}

	if !strings.Contains(err.Error(), "incomplete_bundle") {
		t.Errorf("error should mention incomplete_bundle, got: %v", err)
	}
}

func TestRun_RawSinkPhase(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.RawSinkThroughput <= 0 {
		t.Error("RawSinkThroughput should be positive")
	}

	if result.RawSinkLatency.Count == 0 {
		t.Error("RawSinkLatency.Count should be nonzero")
	}

	if result.RawSinkLatency.P50 <= 0 {
		t.Error("RawSinkLatency.P50 should be positive")
	}
}

func TestRun_SkipRawSink(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		SkipRawSink: true,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.RawSinkThroughput != 0 {
		t.Error("RawSinkThroughput should be zero when SkipRawSink is true")
	}

	if result.RawSinkLatency.Count != 0 {
		t.Error("RawSinkLatency.Count should be zero when SkipRawSink is true")
	}
}

func TestRun_EnvironmentMetadata(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.SchemaVersion != SchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", result.SchemaVersion, SchemaVersion)
	}

	if result.Environment.GoVersion == "" {
		t.Error("Environment.GoVersion should be populated")
	}

	if result.Environment.NumCPU <= 0 {
		t.Error("Environment.NumCPU should be positive")
	}

	if result.Environment.GOMAXPROCS <= 0 {
		t.Error("Environment.GOMAXPROCS should be positive")
	}

	if result.Environment.GOOS == "" {
		t.Error("Environment.GOOS should be populated")
	}

	if result.Environment.GOARCH == "" {
		t.Error("Environment.GOARCH should be populated")
	}

	if result.Workers <= 0 {
		t.Error("Workers should be positive")
	}
}

func TestRun_RepeatedMedianSelection(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Repeat:      5,
	}, func() (*stack.Bundle, error) { return memory.New() })

	if result.RepeatCount != 5 {
		t.Errorf("RepeatCount = %d, want 5", result.RepeatCount)
	}

	if len(result.RepeatSamples) != 5 {
		t.Errorf("RepeatSamples length = %d, want 5", len(result.RepeatSamples))
	}

	// Samples should be sorted ascending (median selection fix).
	for i := 1; i < len(result.RepeatSamples); i++ {
		if result.RepeatSamples[i] < result.RepeatSamples[i-1] {
			t.Errorf("RepeatSamples not sorted: [%d]=%v < [%d]=%v",
				i, result.RepeatSamples[i], i-1, result.RepeatSamples[i-1])
		}
	}

	// The median result's throughput should equal the median sample.
	medianIdx := len(result.RepeatSamples) / 2
	expectedMedian := result.RepeatSamples[medianIdx]

	if result.WriteThroughput != expectedMedian {
		t.Errorf("WriteThroughput = %v, want median %v", result.WriteThroughput, expectedMedian)
	}
}

func TestRun_RawSinkIsolation(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	expected := result.Streams * result.EventsPerStream
	if result.TotalEvents != expected {
		t.Errorf("TotalEvents = %d, want %d (Streams * EventsPerStream)",
			result.TotalEvents, expected)
	}

	if int(result.WriteLatency.Count) != result.TotalEvents {
		t.Errorf("WriteLatency.Count = %d, want %d (should match write-phase events only)",
			result.WriteLatency.Count, result.TotalEvents)
	}

	if result.RawSinkLatency.Count == 0 {
		t.Error("RawSinkLatency.Count should be nonzero — raw sink phase ran")
	}
}

func TestWriteJSON_EnvironmentRoundTrip(t *testing.T) {
	t.Parallel()

	original := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	if err := WriteJSON(&buf, original); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var decoded Result
	if err := json.Unmarshal(buf.Bytes(), &decoded, jsonOpts); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if decoded.SchemaVersion != original.SchemaVersion {
		t.Errorf("SchemaVersion: got %q, want %q", decoded.SchemaVersion, original.SchemaVersion)
	}

	if decoded.Environment.GoVersion != original.Environment.GoVersion {
		t.Errorf("Environment.GoVersion: got %q, want %q",
			decoded.Environment.GoVersion, original.Environment.GoVersion)
	}

	if decoded.Environment.NumCPU != original.Environment.NumCPU {
		t.Errorf("Environment.NumCPU: got %d, want %d",
			decoded.Environment.NumCPU, original.Environment.NumCPU)
	}

	if decoded.Environment.GOMAXPROCS != original.Environment.GOMAXPROCS {
		t.Errorf("Environment.GOMAXPROCS: got %d, want %d",
			decoded.Environment.GOMAXPROCS, original.Environment.GOMAXPROCS)
	}

	if decoded.Environment.GOOS != original.Environment.GOOS {
		t.Errorf("Environment.GOOS: got %q, want %q",
			decoded.Environment.GOOS, original.Environment.GOOS)
	}

	if decoded.Environment.GOARCH != original.Environment.GOARCH {
		t.Errorf("Environment.GOARCH: got %q, want %q",
			decoded.Environment.GOARCH, original.Environment.GOARCH)
	}

	if decoded.Workers != original.Workers {
		t.Errorf("Workers: got %d, want %d", decoded.Workers, original.Workers)
	}

	if decoded.RawSinkLatency.Count != original.RawSinkLatency.Count {
		t.Errorf("RawSinkLatency.Count: got %d, want %d",
			decoded.RawSinkLatency.Count, original.RawSinkLatency.Count)
	}
}

func TestWriteJSON_NewPhasesRoundTrip(t *testing.T) {
	t.Parallel()

	original := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	// Verify the new phases actually ran (non-zero counts).
	if original.JourneyLatency.Count == 0 {
		t.Fatal("JourneyLatency.Count == 0 — journey phase did not run on memory backend")
	}

	if original.QueryHitLatency.Count == 0 {
		t.Fatal("QueryHitLatency.Count == 0 — query phase did not run on memory backend")
	}

	if original.SnapshotColdLatency.Count == 0 {
		t.Fatal("SnapshotColdLatency.Count == 0 — snapshot phase did not run on memory backend")
	}

	var buf bytes.Buffer
	if err := WriteJSON(&buf, original); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var decoded Result
	if err := json.Unmarshal(buf.Bytes(), &decoded, jsonOpts); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	// Verify journey metrics round-trip.
	checkLatencyRoundTrip(t, "JourneyLatency", original.JourneyLatency, decoded.JourneyLatency)
	checkLatencyRoundTrip(
		t,
		"JourneyProjectionLatency",
		original.JourneyProjectionLatency,
		decoded.JourneyProjectionLatency,
	)
	checkLatencyRoundTrip(
		t,
		"JourneyQueryLatency",
		original.JourneyQueryLatency,
		decoded.JourneyQueryLatency,
	)

	if decoded.JourneySamples != original.JourneySamples {
		t.Errorf("JourneySamples: got %d, want %d", decoded.JourneySamples, original.JourneySamples)
	}

	// Verify query dispatch metrics round-trip.
	checkLatencyRoundTrip(t, "QueryHitLatency", original.QueryHitLatency, decoded.QueryHitLatency)
	checkLatencyRoundTrip(
		t,
		"QueryMissLatency",
		original.QueryMissLatency,
		decoded.QueryMissLatency,
	)
	checkLatencyRoundTrip(
		t,
		"QueryPaginatedLatency",
		original.QueryPaginatedLatency,
		decoded.QueryPaginatedLatency,
	)

	// Verify snapshot/cache metrics round-trip.
	checkLatencyRoundTrip(
		t,
		"SnapshotColdLatency",
		original.SnapshotColdLatency,
		decoded.SnapshotColdLatency,
	)
	checkLatencyRoundTrip(
		t,
		"SnapshotLoadLatency",
		original.SnapshotLoadLatency,
		decoded.SnapshotLoadLatency,
	)
	checkLatencyRoundTrip(
		t,
		"CacheMissLatency",
		original.CacheMissLatency,
		decoded.CacheMissLatency,
	)
	checkLatencyRoundTrip(t, "CacheHitLatency", original.CacheHitLatency, decoded.CacheHitLatency)

	// Verify the ordering invariant: cache hit should be faster than cold replay.
	if original.CacheHitLatency.P50 > 0 && original.SnapshotColdLatency.P50 > 0 &&
		original.CacheHitLatency.P50 >= original.SnapshotColdLatency.P50 {
		t.Errorf("performance invariant violated: CacheHit P50 (%s) >= ColdReplay P50 (%s)",
			original.CacheHitLatency.P50, original.SnapshotColdLatency.P50)
	}
}

// checkLatencyRoundTrip verifies that a LatencyStats survives JSON round-trip.
func checkLatencyRoundTrip(t *testing.T, name string, want, got LatencyStats) {
	t.Helper()

	if got.Count != want.Count {
		t.Errorf("%s.Count: got %d, want %d", name, got.Count, want.Count)
	}

	if got.P50 != want.P50 {
		t.Errorf("%s.P50: got %s, want %s", name, got.P50, want.P50)
	}

	if got.P99 != want.P99 {
		t.Errorf("%s.P99: got %s, want %s", name, got.P99, want.P99)
	}

	if got.Mean != want.Mean {
		t.Errorf("%s.Mean: got %s, want %s", name, got.Mean, want.Mean)
	}
}

func TestPrintComparison_EvidenceColumns(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 30*time.Second)
	defer cancel()

	results, _ := Compare(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, map[string]Factory{
		"memory": func() (*stack.Bundle, error) { return memory.New() },
	})

	var buf bytes.Buffer
	PrintComparison(&buf, results)

	output := buf.String()

	// Verify the new evidence-grade column headers are present.
	requiredHeaders := []string{
		"WriteP50",
		"WriteP99",
		"LoadP50",
		"LoadP99",
		"ColdP50",
		"GCMaxPau",
		"TailR",
		"A/op",
		"WrtAmp",
		"CoV%",
		"Noisy",
		"OnCPU",
		"Bound",
	}

	for _, h := range requiredHeaders {
		if !strings.Contains(output, h) {
			t.Errorf("PrintComparison output missing %q column header", h)
		}
	}
}

// TestPrintComparison_FailedRowStaysOneLine feeds PrintComparison a failed
// result whose error message embeds a newline: the failed row must stay a
// single table line instead of smuggling in extra rows.
func TestPrintComparison_FailedRowStaysOneLine(t *testing.T) {
	failedErr := errors.New("phase x failed:\nsecond line")
	results := map[string]*Result{
		"okbackend":  {Bound: "cpu", CPUShare: 0.9},
		"badbackend": {Error: failedErr.Error()},
	}

	var buf bytes.Buffer
	PrintComparison(&buf, results)

	output := buf.String()

	if !strings.Contains(output, "okbackend") {
		t.Error("PrintComparison output missing successful backend")
	}

	if !strings.Contains(output, "badbackend") {
		t.Error("PrintComparison output missing failed backend")
	}

	// The text table carries no | cell borders, so a table line is the
	// column-header line, its dash rule, or a data line starting with a
	// backend name. The exact count is 2 header lines plus one line per
	// result; the newline in the error must not widen it.
	tableLines := 0

	for line := range strings.SplitSeq(strings.TrimRight(output, "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "Backend ") && strings.Contains(line, "WriteP50"):
			tableLines++ // column-header line
		case line != "" && strings.Trim(line, "-") == "":
			tableLines++ // dash rule under the header
		case strings.HasPrefix(line, "okbackend"), strings.HasPrefix(line, "badbackend"):
			tableLines++ // data line
		}
	}

	if want := 2 + len(results); tableLines != want {
		t.Errorf("table line count = %d, want %d: failed row must stay on one line",
			tableLines, want)
	}

	// The failed row must stay one line: the badbackend line itself carries
	// the FAILED: marker and the whole whitespace-collapsed message, and no
	// other line repeats the continuation text.
	for line := range strings.SplitSeq(output, "\n") {
		if !strings.Contains(line, "second line") {
			continue
		}

		if !strings.HasPrefix(line, "badbackend") || !strings.Contains(line, "FAILED:") {
			t.Errorf("error continuation text not confined to the failed row: %q", line)
		}
	}

	for line := range strings.SplitSeq(output, "\n") {
		if !strings.HasPrefix(line, "okbackend") {
			continue
		}

		fields := strings.Fields(line)
		if got := fields[len(fields)-1]; got != "cpu" {
			t.Errorf("successful row Bound column = %q, want %q", got, "cpu")
		}

		break
	}
}

func TestWorkerSweep(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 60*time.Second)
	defer cancel()

	results := WorkerSweep(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() }, []int{1, 2, 4})

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	for i, sr := range results {
		if sr.Parameter != "workers" {
			t.Errorf("result[%d].Parameter = %q, want %q", i, sr.Parameter, "workers")
		}

		if sr.Result.Error != "" {
			t.Errorf("result[%d].Result.Error = %q", i, sr.Result.Error)
		}

		if sr.Result.Workers != sr.Value {
			t.Errorf("result[%d].Workers = %d, want %d", i, sr.Result.Workers, sr.Value)
		}
	}
}

func TestBatchSizeSweep(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 60*time.Second)
	defer cancel()

	results := BatchSizeSweep(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() }, []int{1, 5, 10})

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	for i, sr := range results {
		if sr.Parameter != "batchSize" {
			t.Errorf("result[%d].Parameter = %q, want %q", i, sr.Parameter, "batchSize")
		}

		if sr.Result.Error != "" {
			t.Errorf("result[%d].Result.Error = %q", i, sr.Result.Error)
		}
	}
}

func TestStreamLengthSweep(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 60*time.Second)
	defer cancel()

	results := StreamLengthSweep(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() }, []int{5, 10, 20})

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	for i, sr := range results {
		if sr.Parameter != "streamLength" {
			t.Errorf("result[%d].Parameter = %q, want %q", i, sr.Parameter, "streamLength")
		}

		expected := sr.Value * ProfileDev.Streams
		if sr.Result.TotalEvents != expected {
			t.Errorf("result[%d].TotalEvents = %d, want %d (streams=%d * events=%d)",
				i, sr.Result.TotalEvents, expected, ProfileDev.Streams, sr.Value)
		}
	}
}

func TestPrintSweep(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 60*time.Second)
	defer cancel()

	results := WorkerSweep(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() }, []int{1, 2})

	var buf bytes.Buffer
	PrintSweep(&buf, results)

	output := buf.String()
	if !strings.Contains(output, "Workers Sweep") {
		t.Error("PrintSweep output missing 'Workers Sweep' header")
	}

	if !strings.Contains(output, "WriteP50") {
		t.Error("PrintSweep output missing 'WriteP50' column")
	}

	if !strings.Contains(output, "GCMaxPau") {
		t.Error("PrintSweep output missing 'GCMaxPau' column")
	}
}

func TestWriteSweepJSON(t *testing.T) {
	ctx, cancel := parallelTimeoutCtx(t, 60*time.Second)
	defer cancel()

	results := WorkerSweep(ctx, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() }, []int{1})

	var buf bytes.Buffer
	if err := WriteSweepJSON(&buf, results); err != nil {
		t.Fatalf("WriteSweepJSON: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"parameter": "workers"`) {
		t.Error("WriteSweepJSON output missing parameter field")
	}
}

func TestSortedSweepResults(t *testing.T) {
	t.Parallel()

	input := []SweepResult{
		{Parameter: "workers", Value: 4, Result: &Result{}},
		{Parameter: "workers", Value: 1, Result: &Result{}},
		{Parameter: "workers", Value: 2, Result: &Result{}},
	}

	sorted := SortedSweepResults(input)

	if sorted[0].Value != 1 || sorted[1].Value != 2 || sorted[2].Value != 4 {
		t.Errorf("not sorted ascending: %d, %d, %d",
			sorted[0].Value, sorted[1].Value, sorted[2].Value)
	}

	if input[0].Value != 4 {
		t.Error("SortedSweepResults mutated the input slice")
	}
}

func TestWriteBenchstat(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "test-bench",
	}, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	WriteBenchstat(&buf, result)

	output := buf.String()
	if !strings.Contains(output, "Benchmark") {
		t.Error("WriteBenchstat output missing 'Benchmark' prefix")
	}

	if !strings.Contains(output, "write_throughput") {
		t.Error("WriteBenchstat output missing write_throughput metric")
	}

	if !strings.Contains(output, "ops/s") {
		t.Error("WriteBenchstat output missing ops/s unit")
	}

	if !strings.Contains(output, "ns/op") {
		t.Error("WriteBenchstat output missing ns/op unit")
	}
}

func TestWriteManifest(t *testing.T) {
	t.Parallel()

	config := Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
		Backend:     "test-manifest",
	}

	result := mustRun(t, config, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	if err := WriteManifest(&buf, config, result); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"schemaVersion"`) {
		t.Error("WriteManifest output missing schemaVersion")
	}

	if !strings.Contains(output, `"config"`) {
		t.Error("WriteManifest output missing config section")
	}

	if !strings.Contains(output, `"environment"`) {
		t.Error("WriteManifest output missing environment section")
	}

	if !strings.Contains(output, `"result"`) {
		t.Error("WriteManifest output missing result section")
	}
}

func TestVerifyJSONFields(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 64,
	}, func() (*stack.Bundle, error) { return memory.New() })

	var buf bytes.Buffer
	if err := WriteJSON(&buf, result); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	// Extract top-level JSON keys from the marshaled output
	jsonStr := buf.String()
	keys := extractTopLevelKeys(t, jsonStr)

	missing := VerifyJSONFields(keys)
	if len(missing) > 0 {
		t.Errorf("VerifyJSONFields found missing fields: %v", missing)
	}
}

func extractTopLevelKeys(t *testing.T, jsonStr string) []string {
	t.Helper()

	var raw map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &raw, jsonOpts); err != nil {
		t.Fatalf("extractTopLevelKeys: %v", err)
	}

	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}

	return keys
}

// TestRun_SystemBacked pins the system adapter end-to-end: a system.New
// deployment (memory engine + source-of-truth/projections instances) runs the
// full benchkit suite through FactoryFromSystem. Read-model phases skip with
// recorded warnings (system read models live in metaengine, not bundle kv).
func TestRun_SystemBacked(t *testing.T) {
	t.Parallel()

	result := mustRun(t, Config{
		Profile:     ProfileDev,
		PayloadSize: 128,
		Warmup:      1,
	}, FactoryFromSystem(func(ctx context.Context) (*system.System, error) {
		deployment := system.DeploymentConfig{
			Engines: map[string]system.EngineConfig{
				"primary": {Driver: "memory"},
			},
			Instances: []system.InstanceConfig{
				{Role: system.RoleSourceOfTruth, Engine: "primary"},
				{Role: system.RoleProjections, Engine: "primary"},
			},
		}

		return system.New(ctx, system.DomainConfig{}, deployment)
	}))

	if result.TotalEvents != ProfileDev.TotalEvents() {
		t.Errorf("TotalEvents = %d, want %d", result.TotalEvents, ProfileDev.TotalEvents())
	}

	if result.WriteLatency.Count == 0 {
		t.Error("WriteLatency.Count is 0, expected nonzero")
	}

	// The adapter leaves bundle ReadModels nil: read-model phases must be
	// recorded as skips, proving the runner's capability honesty carries over.
	skipped := strings.Join(result.SkippedPhases, ",")
	if !strings.Contains(skipped, "read model") {
		t.Errorf("expected read-model phase skipped for system backend, skipped=%q", skipped)
	}
}

func TestAdaptSystem_NilSystem(t *testing.T) {
	t.Parallel()

	if _, err := AdaptSystem(nil); !errors.Is(err, ErrNilSystem) {
		t.Errorf("expected ErrNilSystem, got %v", err)
	}
}
