package systemscenario

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// causalEvt mints a journal-like event caused by cmdType; "-" stamps no
// causation at all.
func causalEvt(tb testing.TB, eventType string, cmdType string) event.Event {
	tb.Helper()

	var opts []event.Option

	switch cmdType {
	case "-":
	default:
		opts = append(opts, event.WithCausation(cmdType, id.NewCommandID()))
	}

	evt, err := event.New(event.Type(eventType), id.NewStreamID(), "Task", 1, map[string]string{"a": "b"}, opts...)
	if err != nil {
		tb.Fatalf("event.New: %v", err)
	}

	return evt
}

// TestUndeclaredEmits pins the causal rule on synthetic journal events:
// only events caused by a DECLARED command are enforced.
func TestUndeclaredEmits(t *testing.T) {
	t.Parallel()

	declared := declaredEmitsByCommand([]system.CommandRegistration{
		{Type: command.Type("task.create"), Emits: []event.Type{"task.created"}},
		{Type: command.Type("task.audit")},
	})

	tests := []struct {
		name  string
		event event.Event
		want  int
	}{
		{name: "declared and observed passes", event: causalEvt(t, "task.created", "task.create"), want: 0},
		{name: "undeclared event type fails", event: causalEvt(t, "task.completed", "task.create"), want: 1},
		{name: "undeclared command is ignored", event: causalEvt(t, "task.completed", "task.audit"), want: 0},
		{name: "unknown command is ignored", event: causalEvt(t, "task.completed", "task.unknown"), want: 0},
		{name: "event without causation is ignored", event: causalEvt(t, "task.completed", "-"), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := undeclaredEmits([]event.Event{tt.event}, declared)
			if len(got) != tt.want {
				t.Fatalf("violations = %v, want %d", got, tt.want)
			}

			for _, line := range got {
				for _, want := range []string{"task.create", "task.completed", "system.Emits"} {
					if !strings.Contains(line, want) {
						t.Errorf("violation %q should name %q", line, want)
					}
				}
			}
		})
	}
}
