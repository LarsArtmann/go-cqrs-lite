package otel_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/samber/lo"

	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

func newSpanRecorderProvider() (*sdktrace.TracerProvider, *tracetest.SpanRecorder) {
	recorder := tracetest.NewSpanRecorder()

	return sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)), recorder
}

func TestRecordError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		err                 error
		wantStatus          codes.Code
		wantStatusMessage   string
		wantExceptionEvents int
		wantCanceledAttr    bool
		wantCanceledMessage string
	}{
		{
			name:                "plain error sets Error status and exception event",
			err:                 errors.New("boom"),
			wantStatus:          codes.Error,
			wantStatusMessage:   "boom",
			wantExceptionEvents: 1,
		},
		{
			name:                "context canceled leaves status Unset",
			err:                 context.Canceled,
			wantStatus:          codes.Unset,
			wantCanceledAttr:    true,
			wantCanceledMessage: "context canceled",
		},
		{
			name:                "wrapped context canceled leaves status Unset",
			err:                 fmt.Errorf("query failed: %w", context.Canceled),
			wantStatus:          codes.Unset,
			wantCanceledAttr:    true,
			wantCanceledMessage: "query failed: context canceled",
		},
		{
			name:                "deadline exceeded is still an error",
			err:                 context.DeadlineExceeded,
			wantStatus:          codes.Error,
			wantStatusMessage:   "context deadline exceeded",
			wantExceptionEvents: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider, recorder := newSpanRecorderProvider()
			_, span := provider.Tracer("test").Start(context.Background(), "test")
			cqrsotel.RecordError(span, tt.err)
			span.End()

			spans := recorder.Ended()
			if len(spans) != 1 {
				t.Fatalf("expected 1 ended span, got %d", len(spans))
			}

			assertRecordedSpan(
				t,
				spans[0],
				tt.wantStatus,
				tt.wantStatusMessage,
				tt.wantExceptionEvents,
				tt.wantCanceledAttr,
				tt.wantCanceledMessage,
			)
		})
	}
}

func assertRecordedSpan(
	t *testing.T,
	ended sdktrace.ReadOnlySpan,
	wantStatus codes.Code,
	wantStatusMessage string,
	wantExceptionEvents int,
	wantCanceledAttr bool,
	wantCanceledMessage string,
) {
	t.Helper()

	assertSpanStatus(t, ended, wantStatus, wantStatusMessage)

	if got := countEvents(ended.Events(), "exception"); got != wantExceptionEvents {
		t.Errorf("expected %d exception events, got %d", wantExceptionEvents, got)
	}

	assertCanceledAttr(t, ended, wantCanceledAttr)
	assertCanceledEvent(t, ended, wantCanceledMessage)
}

func assertSpanStatus(t *testing.T, ended sdktrace.ReadOnlySpan, wantStatus codes.Code, wantStatusMessage string) {
	t.Helper()

	if got := ended.Status().Code; got != wantStatus {
		t.Errorf("expected status %v, got %v", wantStatus, got)
	}

	if wantStatusMessage == "" {
		return
	}

	if got := ended.Status().Description; got != wantStatusMessage {
		t.Errorf("expected status message %q, got %q", wantStatusMessage, got)
	}
}

func countEvents(events []sdktrace.Event, name string) int {
	count := 0
	for _, evt := range events {
		if evt.Name == name {
			count++
		}
	}

	return count
}

func assertCanceledAttr(t *testing.T, ended sdktrace.ReadOnlySpan, want bool) {
	t.Helper()

	got, present := spanAttributeMap(ended.Attributes())[cqrsotel.AttrCanceled]
	if !want {
		if present {
			t.Errorf("expected no %s attribute, got %v", cqrsotel.AttrCanceled, got)
		}

		return
	}

	canceled, ok := got.(bool)
	if !ok || !canceled {
		t.Errorf("expected %s=true, got %v (ok=%v)", cqrsotel.AttrCanceled, got, ok)
	}
}

func assertCanceledEvent(t *testing.T, ended sdktrace.ReadOnlySpan, wantMessage string) {
	t.Helper()

	got := countEvents(ended.Events(), "canceled")
	if wantMessage == "" {
		if got != 0 {
			t.Errorf("expected no canceled events, got %d", got)
		}

		return
	}

	if got != 1 {
		t.Fatalf("expected exactly 1 canceled event, got %d", got)
	}

	message, ok := eventAttribute(ended.Events(), "canceled", "message")
	if !ok || message != wantMessage {
		t.Errorf("expected canceled event message %q, got %q (ok=%v)", wantMessage, message, ok)
	}
}

func TestEndWithError_NilError_LeavesSpanClean(t *testing.T) {
	t.Parallel()

	provider, recorder := newSpanRecorderProvider()
	_, span := provider.Tracer("test").Start(context.Background(), "test")
	cqrsotel.EndWithError(span, nil)

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(spans))
	}

	ended := spans[0]
	if got := ended.Status().Code; got != codes.Unset {
		t.Errorf("expected status to stay %v, got %v", codes.Unset, got)
	}

	if events := ended.Events(); len(events) != 0 {
		t.Errorf("expected no events, got %d", len(events))
	}
}

func spanAttributeMap(attrs []attribute.KeyValue) map[string]any {
	return lo.SliceToMap(
		attrs,
		func(attr attribute.KeyValue) (string, any) { return string(attr.Key), attr.Value.AsInterface() },
	)
}

func eventAttribute(events []sdktrace.Event, name, key string) (string, bool) {
	for _, evt := range events {
		if evt.Name != name {
			continue
		}

		for _, attr := range evt.Attributes {
			if string(attr.Key) == key {
				return attr.Value.AsString(), true
			}
		}
	}

	return "", false
}
