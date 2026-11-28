package otel

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// StartSpan starts a new span with the given name and kind, returning the
// updated context and the span. The caller must call span.End().
func StartSpan(
	ctx context.Context,
	tracer trace.Tracer,
	name string,
	kind trace.SpanKind,
	opts ...trace.SpanStartOption,
) (context.Context, trace.Span) {
	allOpts := make([]trace.SpanStartOption, 0, len(opts)+1)
	allOpts = append(allOpts, trace.WithSpanKind(kind))
	allOpts = append(allOpts, opts...)

	return tracer.Start( //nolint:spancheck // span is returned to caller who owns End()
		ctx,
		name,
		allOpts...,
	)
}

// RecordError records an error on the span and sets the span status to Error.
// Caller cancellation is not a failure: when errors.Is(err, context.Canceled)
// matches through the wrap chain, the span keeps its Unset status and instead
// gains the AttrCanceled attribute plus a "canceled" event carrying the error
// message. context.DeadlineExceeded is NOT exempt — a timeout is a real
// failure and still records Error.
func RecordError(span trace.Span, err error) {
	if errors.Is(err, context.Canceled) {
		recordCancellation(span, err)

		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

const eventCanceled = "canceled"

func recordCancellation(span trace.Span, err error) {
	span.SetAttributes(AttrBool(AttrCanceled, true))
	span.AddEvent(eventCanceled, trace.WithAttributes(AttrString("message", err.Error())))
}

// EndWithError ends the span, recording the error if non-nil.
func EndWithError(span trace.Span, err error) {
	if err != nil {
		RecordError(span, err)
	}

	span.End()
}

// ComponentTracer returns a tracer name for a go-cqrs-lite component.
// Example: ComponentTracer("storage") → "github.com/larsartmann/go-cqrs-lite/storage/v4".
func ComponentTracer(component string) string {
	return fmt.Sprintf("%s/%s/v4", Name, component)
}

// AddSpanEvent records a structured event on the span with optional attributes.
// Use for meaningful operational milestones like "retry_attempt", "checkpoint_committed".
func AddSpanEvent(span trace.Span, name string, attrs ...KeyValue) {
	span.AddEvent(name, trace.WithAttributes(attrs...))
}
