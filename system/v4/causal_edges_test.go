package system_test

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// causalNoopHandler is a minimal command handler: it never runs in these
// tests (nothing is dispatched), it only satisfies RegisterCommand's
// handler shape with the decider-backed stream "Task".
func causalNoopHandler(ctx context.Context, cmd *command.BasicCommand) system.Op[TaskState] {
	return system.Execute(ctx, cmd.StreamID(), "Task",
		func(_ TaskState, _ event.Version) ([]event.Event, error) { return nil, nil })
}

// causalSystem builds the cheapest System on which RegisterCommand works:
// the shared TaskDecider is registered first, then the test's own
// registrations run through the DomainConfig.Commands callback.
func causalSystem(t *testing.T, register func(sys *system.System)) *system.System {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	domain := system.DomainConfig{
		Commands: func(sys *system.System) {
			system.RegisterDecider(sys, "Task", TaskDecider)
			register(sys)
		},
	}

	sys, err := system.New(ctx, domain, system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{"primary": {Driver: "memory"}},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "primary"},
		},
	})
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	t.Cleanup(func() { sys.Close() })

	return sys
}

// TestSystem_CausalEdges pins the causal-edge inventory: the declared
// Emits/OnStream options of registered commands surface as a sorted,
// deduplicated, defensive copy of emits edges, and CommandRegistrations
// reports the declarations alongside.
func TestSystem_CausalEdges(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		register func(sys *system.System)
		want     []system.CausalEdge
	}{
		{
			name: "emits option yields one edge per event type",
			register: func(sys *system.System) {
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
					causalNoopHandler, system.Emits("task.created", "task.completed"))
			},
			want: []system.CausalEdge{
				{Kind: system.CausalEmits, From: "task.create", To: "task.completed"},
				{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
			},
		},
		{
			name: "two emits options merge into one edge set",
			register: func(sys *system.System) {
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
					causalNoopHandler,
					system.Emits("task.created"), system.Emits("task.completed"))
			},
			want: []system.CausalEdge{
				{Kind: system.CausalEmits, From: "task.create", To: "task.completed"},
				{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
			},
		},
		{
			name: "duplicate event types collapse to one edge",
			register: func(sys *system.System) {
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
					causalNoopHandler, system.Emits("task.created", "task.created"))
			},
			want: []system.CausalEdge{
				{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
			},
		},
		{
			name: "two commands with overlapping emits sort by from then to",
			register: func(sys *system.System) {
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
					causalNoopHandler, system.Emits("task.created"))
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.complete",
					causalNoopHandler, system.Emits("task.completed", "task.created"))
			},
			// From dominates To: "task.complete" sorts before "task.create"
			// even though its edges' Tos would sort the other way.
			want: []system.CausalEdge{
				{Kind: system.CausalEmits, From: "task.complete", To: "task.completed"},
				{Kind: system.CausalEmits, From: "task.complete", To: "task.created"},
				{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
			},
		},
		{
			name: "command registered with zero options yields no edge",
			register: func(sys *system.System) {
				system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
					causalNoopHandler)
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sys := causalSystem(t, tt.register)

			got := sys.CausalEdges()
			if !slices.Equal(got, tt.want) {
				t.Fatalf("CausalEdges() = %+v, want %+v", got, tt.want)
			}
		})
	}

	t.Run("mutating the returned slice does not change a second call", func(t *testing.T) {
		t.Parallel()

		sys := causalSystem(t, func(sys *system.System) {
			system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
				causalNoopHandler, system.Emits("task.created"))
		})

		first := sys.CausalEdges()
		if len(first) == 0 {
			t.Fatal("expected at least one edge to mutate")
		}

		first[0] = system.CausalEdge{Kind: system.CausalEmits, From: "mutated", To: "mutated"}

		want := []system.CausalEdge{
			{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
		}

		got := sys.CausalEdges()
		if !slices.Equal(got, want) {
			t.Fatalf("second CausalEdges() = %+v after mutating the first result, want %+v",
				got, want)
		}
	})

	t.Run("mutating the slice passed to Emits does not change the edges", func(t *testing.T) {
		t.Parallel()

		types := []event.Type{"task.created", "task.completed"}

		sys := causalSystem(t, func(sys *system.System) {
			system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
				causalNoopHandler, system.Emits(types...))
		})

		types[0] = event.Type("mutated.after.registration")
		types[1] = event.Type("also.mutated")

		want := []system.CausalEdge{
			{Kind: system.CausalEmits, From: "task.create", To: "task.completed"},
			{Kind: system.CausalEmits, From: "task.create", To: "task.created"},
		}

		got := sys.CausalEdges()
		if !slices.Equal(got, want) {
			t.Fatalf("CausalEdges() = %+v after mutating the caller's slice, want %+v",
				got, want)
		}
	})

	t.Run("CommandRegistrations reports stream type and emits", func(t *testing.T) {
		t.Parallel()

		sys := causalSystem(t, func(sys *system.System) {
			system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
				causalNoopHandler,
				system.OnStream("Task"), system.Emits("task.completed", "task.created"))
			system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.audit",
				causalNoopHandler)
		})

		find := func(regs []system.CommandRegistration, name string) *system.CommandRegistration {
			for i := range regs {
				if regs[i].Type == command.Type(name) {
					return &regs[i]
				}
			}

			return nil
		}

		wantEmits := []event.Type{"task.completed", "task.created"}

		declared := find(sys.CommandRegistrations(), "task.create")
		if declared == nil {
			t.Fatalf("missing task.create registration: %+v", sys.CommandRegistrations())
		}

		if declared.StreamType != "Task" {
			t.Fatalf("declared StreamType = %q, want %q", declared.StreamType, "Task")
		}

		if !slices.Equal(declared.Emits, wantEmits) {
			t.Fatalf("declared Emits = %v, want sorted %v", declared.Emits, wantEmits)
		}

		// The reported Emits must be a copy: mutating it must not leak into
		// a second CommandRegistrations call.
		declared.Emits[0] = event.Type("mutated")

		fresh := find(sys.CommandRegistrations(), "task.create")
		if fresh == nil {
			t.Fatal("missing task.create registration on second call")
		}

		if !slices.Equal(fresh.Emits, wantEmits) {
			t.Fatalf("Emits after mutating the first report = %v, want unchanged %v",
				fresh.Emits, wantEmits)
		}

		undeclared := find(sys.CommandRegistrations(), "task.audit")
		if undeclared == nil {
			t.Fatalf("missing task.audit registration: %+v", sys.CommandRegistrations())
		}

		if undeclared.StreamType != "" {
			t.Fatalf("undeclared StreamType = %q, want empty", undeclared.StreamType)
		}

		if undeclared.Emits != nil {
			t.Fatalf("undeclared Emits = %v, want nil", undeclared.Emits)
		}
	})
}

// TestSystem_CausalEdgeKind pins the kind vocabulary: emits is the one edge
// kind of the v4 train (ADR-0171).
func TestSystem_CausalEdgeKind(t *testing.T) {
	t.Parallel()

	if system.CausalEmits != system.CausalEdgeKind("emits") {
		t.Fatalf("CausalEmits = %q, want the wire value %q", system.CausalEmits, "emits")
	}

	kind := system.CausalEdge{Kind: system.CausalEmits}.Kind
	if kind != system.CausalEmits {
		t.Fatalf("edge kind = %q, want %q", kind, system.CausalEmits)
	}
}

// TestSystem_QueryRegistration_ResultType pins that RegisterQuery records
// the result type R beside the payload type Q.
func TestSystem_QueryRegistration_ResultType(t *testing.T) {
	t.Parallel()

	sys := causalSystem(t, func(sys *system.System) {})

	if err := system.RegisterQuery[TaskView, string](sys, "task.title",
		func(ctx context.Context, _ TaskView) (string, error) { return "", nil }); err != nil {
		t.Fatalf("RegisterQuery: %v", err)
	}

	var found *system.QueryRegistration

	for _, reg := range sys.QueryRegistrations() {
		if reg.Type == "task.title" {
			found = &reg
		}
	}

	if found == nil {
		t.Fatal("task.title not registered")
	}

	if found.ResultType != reflect.TypeFor[string]() || found.PayloadType != reflect.TypeFor[TaskView]() {
		t.Fatalf("result = %v, payload = %v; want string, TaskView", found.ResultType, found.PayloadType)
	}
}
