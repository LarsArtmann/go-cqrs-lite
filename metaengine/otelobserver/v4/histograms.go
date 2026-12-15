package otelobserver

import (
	"context"
	"time"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

// initHistograms creates the fold and execute latency histograms on the
// given meter. Unit is milliseconds, mirroring the bus tier's
// cqrs.operation.duration (middleware's NewOTelMetricsRecorder):
//
//	cqrs.metaengine.fold    {collection, event_type, kind, outcome}
//	cqrs.metaengine.execute {collection, pattern, outcome}
//
// Both are prefixed cqrs. so cqrsotel.NewCQRSViews' explicit buckets apply
// with no new views.
func (o *Observer) initHistograms(meter cqrsotel.Meter) error {
	instruments := []struct {
		dest *cqrsotel.Float64Histogram
		name string
		desc string
	}{
		{
			&o.folds, "cqrs.metaengine.fold",
			"Fold latency in ms by collection, event type, kind, and outcome (ok, fail)",
		},
		{
			&o.executes, "cqrs.metaengine.execute",
			"Execute latency in ms by collection, read pattern, and outcome (ok, fail)",
		},
	}

	for _, inst := range instruments {
		h, err := meter.Float64Histogram(
			inst.name,
			cqrsotel.MetricWithDescription(inst.desc),
			cqrsotel.MetricWithUnit("ms"),
		)
		if err != nil {
			return err //nolint:wrapcheck // otel SDK error, instrument-scoped
		}

		*inst.dest = h
	}

	return nil
}

// foldExecuteHooks returns the OnFold/OnExecute hooks recording the latency
// histograms. Durations are recorded in milliseconds; outcome is "ok" or
// "fail" depending on the hook's error.
func (o *Observer) foldExecuteHooks() metaengine.Hooks {
	ctx := context.Background()

	return metaengine.Hooks{
		OnFold: func(collection, eventType string, kind metaengine.FoldKind, d time.Duration, err error) {
			outcome := "ok"
			if err != nil {
				outcome = "fail"
			}

			o.folds.Record(ctx, float64(d.Milliseconds()), cqrsotel.MetricWithAttributes(
				cqrsotel.AttrString("collection", collection),
				cqrsotel.AttrString("event_type", eventType),
				cqrsotel.AttrString("kind", string(kind)),
				cqrsotel.AttrString("outcome", outcome),
			))
		},
		OnExecute: func(collection string, pattern metaengine.ReadPattern, d time.Duration, err error) {
			outcome := "ok"
			if err != nil {
				outcome = "fail"
			}

			o.executes.Record(ctx, float64(d.Milliseconds()), cqrsotel.MetricWithAttributes(
				cqrsotel.AttrString("collection", collection),
				cqrsotel.AttrString("pattern", string(pattern)),
				cqrsotel.AttrString("outcome", outcome),
			))
		},
	}
}
