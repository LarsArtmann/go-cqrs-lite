package projectionhost

import (
	"log/slog"
	"time"

	flightrecorder "github.com/larsartmann/go-flightrecorder"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

// HostOption configures a Host.
type HostOption func(*hostOptions)

// Defaults for [hostOptions]. Named constants exist so the defaults can be
// referenced from tests and external documentation.
const (
	defaultMaxRestarts     = 5
	defaultBackoffInitial  = 1 * time.Second
	defaultBackoffMax      = 30 * time.Second
	defaultBatchSize       = 100
	defaultDLQThreshold    = 3
	defaultShutdownTimeout = 30 * time.Second
)

type hostOptions struct {
	maxRestarts           int
	backoffInitial        time.Duration
	backoffMax            time.Duration
	batchSize             int
	dlq                   DeadLetterStore
	dlqThreshold          int
	logger                *slog.Logger
	metrics               MetricsRecorder
	subscriber            event.Subscriber
	liveAfterCatchUp      bool
	shutdownTimeout       time.Duration
	onFailed              func(projectionName, lastError string)
	flightRecorder        *flightrecorder.Recorder
	flightRecorderTrigger flightrecorder.TriggerFunc

	// cpEvery/cpInterval batch LIVE-phase checkpoint saves (s Zero values keep the
	// default save-after-every-event behavior.
	cpEvery    int
	cpInterval time.Duration

	// now overrides the wall clock for checkpoint-cadence decisions (nil:
	// time.Now). Test seam only — production hosts run on the real clock.
	now func() time.Time
}

func defaultOptions() hostOptions {
	return hostOptions{ //nolint:exhaustruct_v5 // option fields default to zero
		maxRestarts:     defaultMaxRestarts,
		backoffInitial:  defaultBackoffInitial,
		backoffMax:      defaultBackoffMax,
		batchSize:       defaultBatchSize,
		dlqThreshold:    defaultDLQThreshold,
		logger:          slog.Default(),
		shutdownTimeout: defaultShutdownTimeout,
	}
}

// tracer returns the OTel tracer for projectionhost. Lazily fetched from the
// global provider so consumers can set up their provider after calling New.
// Returns a no-op tracer when no provider is configured.
func tracer() cqrsotel.Tracer {
	return cqrsotel.NewTracer("projectionhost")
}

// WithMaxRestarts sets the maximum number of restarts per worker before it
// transitions to WorkerFailed. Default: [defaultMaxRestarts]. Set to -1 for unlimited.
func WithMaxRestarts(n int) HostOption {
	return func(o *hostOptions) { o.maxRestarts = n }
}

// WithBackoff sets the initial and maximum exponential backoff duration
// between restarts. Default: 1s initial, 30s max.
func WithBackoff(initial, maxDur time.Duration) HostOption {
	return func(o *hostOptions) {
		o.backoffInitial = initial
		o.backoffMax = maxDur
	}
}

// WithBatchSize sets the number of events read per journal batch. Default:
// [defaultBatchSize]. Non-positive values fall back to the default — a zero
// batch would make the drain loop exit "caught up" without reading anything.
func WithBatchSize(n int) HostOption {
	return func(o *hostOptions) {
		if n <= 0 {
			o.batchSize = defaultBatchSize

			return
		}

		o.batchSize = n
	}
}

// WithDeadLetterStore enables poison-message capture. Events that fail more
// than threshold times are stored in the DLQ and the checkpoint advances.
func WithDeadLetterStore(store DeadLetterStore, threshold int) HostOption {
	return func(o *hostOptions) {
		o.dlq = store
		if threshold > 0 {
			o.dlqThreshold = threshold
		}
	}
}

// WithLogger sets the structured logger for worker lifecycle events (crashes,
// restarts, dead-letter captures). Default: slog.Default().
func WithLogger(l *slog.Logger) HostOption {
	return func(o *hostOptions) {
		if l != nil {
			o.logger = l
		}
	}
}

// WithSubscriber enables live event processing after journal drain. When set,
// each worker drains the journal (replay), then transitions to live subscription
// via subscriber.SubscribeAll. Events seen during replay are deduped in the live
// phase to prevent double-processing at the replay→live boundary. With a
// non-blocking subscriber the registered handler keeps applying events after
// the worker goroutine exits, until the host stops it; a live phase that
// ends in an error (restart or terminal failure) retires its handler, and a
// restart registers exactly one fresh handler.
//
// This option alone does not ORDER the two paths: handleMu only serializes
// the live handler against the catch-up drain, so a newer live event can be
// applied before an older journaled one. Add WithLiveDeliveryAfterCatchUp
// when the subscriber is non-blocking. Without this option, the host is a
// batch-drainer: workers exit after catching up.
func WithSubscriber(subscriber event.Subscriber) HostOption {
	return func(o *hostOptions) {
		o.subscriber = subscriber
	}
}

// WithLiveDeliveryAfterCatchUp orders live delivery behind the catch-up
// drain: a live event reaching the registered handler while that phase's
// catch-up drain is still running waits until the drain completed. handleMu
// alone only serializes the two paths, so a newer live event could be applied
// before an older journaled one, and an overwrite-style fold then lost the
// newer state.
//
// An event the drain applied while it was waiting is not applied again,
// however long the drain is. If the worker's context is cancelled or the
// worker stops while an event waits, the event stays unapplied: the journal
// keeps it for the next catch-up. Two live events published concurrently are
// not ordered against each other; per-stream order is the publisher's job.
//
// Only for NON-BLOCKING subscribers (in-process buses): a blocking
// SubscribeAll never returns, so the catch-up drain never runs and every live
// event would wait forever.
func WithLiveDeliveryAfterCatchUp() HostOption {
	return func(o *hostOptions) {
		o.liveAfterCatchUp = true
	}
}

// WithShutdownTimeout sets the maximum duration Stop waits for in-flight events
// to complete before returning a timeout error. Default: [defaultShutdownTimeout].
// Increase for projections with slow handlers; decrease for fast-fail shutdown
// requirements.
func WithShutdownTimeout(d time.Duration) HostOption {
	return func(o *hostOptions) { o.shutdownTimeout = d }
}

// WithOnFailed registers a callback invoked when a worker exhausts its restart
// budget and transitions to WorkerFailed. The callback receives the projection
// name and the last error message. Use this for alerting (e.g. send a Slack
// notification, increment an external error counter, trigger a page).
//
// The callback is invoked synchronously from the worker goroutine — keep it
// fast and non-blocking. For expensive operations, dispatch to a separate
// goroutine from within the callback.
func WithOnFailed(fn func(projectionName, lastError string)) HostOption {
	return func(o *hostOptions) { o.onFailed = fn }
}

// WithFlightRecorder captures a trace snapshot when a projection worker
// exhausts its restart budget and transitions to WorkerFailed. The trigger
// is evaluated with a [flightrecorder.TriggerContext] describing the failure
// (Kind: "projection", Type: projection name, Err: terminal error).
//
// If trigger is nil, [flightrecorder.OnAlways] is used (capture on every
// terminal failure). Terminal failures are rare and high-signal — the right
// default for diagnosing poison-message crashes.
//
// The recorder must be started separately (typically at application startup).
// The snapshot is captured synchronously from the worker goroutine.
func WithFlightRecorder(
	recorder *flightrecorder.Recorder,
	trigger flightrecorder.TriggerFunc,
) HostOption {
	return func(o *hostOptions) {
		o.flightRecorder = recorder
		o.flightRecorderTrigger = trigger
	}
}

// WithCheckpointEvery batches live-phase checkpoint saves: the checkpoint is
// persisted after every n processed live events instead of after each one,
// reducing checkpoint-store round-trips (e.g. fsync-per-event on SQL stores).
// Default: 1 (every event, durable after each one).
//
// Trade-off: a crash reprocesses at most n-1 live events — delivery stays
// at-least-once, the same contract the replay→live overlap already requires,
// so projections must be idempotent. Any pending checkpoint is flushed at
// worker shutdown. The catch-up/replay drain always saves once per batch and
// is unaffected. n < 2 keeps the default behavior.
func WithCheckpointEvery(n int) HostOption {
	return func(o *hostOptions) {
		if n > 1 {
			o.cpEvery = n
		}
	}
}

// WithCheckpointInterval batches live-phase checkpoint saves by time: a
// pending checkpoint is persisted once at least d has elapsed since the last
// save (checked when the next live event arrives). Default: 0 (disabled).
// Combine with [WithCheckpointEvery] — whichever threshold hits first wins.
// Same at-least-once trade-off and shutdown flush as [WithCheckpointEvery].
func WithCheckpointInterval(d time.Duration) HostOption {
	return func(o *hostOptions) {
		if d > 0 {
			o.cpInterval = d
		}
	}
}

// WithClock sets the Host's time source for checkpoint-cadence decisions;
// default time.Now. Inject a controllable clock to make
// [WithCheckpointInterval] tests deterministic without wall-clock sleeps
// (the ADR-0153 D4 additive-seam pattern, same as scheduling.WithClock).
func WithClock(now func() time.Time) HostOption {
	return func(o *hostOptions) {
		if now != nil {
			o.now = now
		}
	}
}
