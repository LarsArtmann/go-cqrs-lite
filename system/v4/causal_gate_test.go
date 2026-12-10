package system_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

const causalGateRule = "causal.undeclared_command"

// causalGateDomain builds the smallest domain that declares an event
// universe and registers one command with the given options.
func causalGateDomain(events []event.Type, disable bool, opts ...system.RegisterCommandOption) system.DomainConfig {
	return system.DomainConfig{
		Events: events,
		Commands: func(sys *system.System) {
			_ = system.RegisterDecider(sys, "Task", TaskDecider)
			_ = system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create", causalNoopHandler, opts...)
		},
		DisableCoeffectValidation: disable,
	}
}

// causalGateSystem composes the domain, returning the System and its error.
func causalGateSystem(t *testing.T, domain system.DomainConfig) (*system.System, error) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	sys, err := system.New(ctx, domain, gateDeployment())
	if sys != nil {
		t.Cleanup(func() { sys.Close() })
	}

	return sys, err
}

// TestSystem_CausalGate_DanglingEmitsErrors pins the hard side: an emits
// declaration naming a type outside DomainConfig.Events fails composition,
// naming both the command and the unknown event type.
func TestSystem_CausalGate_DanglingEmitsErrors(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain(
		[]event.Type{"task.created"}, false, system.Emits("task.created", "task.craeted"),
	))

	if !errors.Is(err, system.ErrDanglingCausalEdge) {
		t.Fatalf("expected ErrDanglingCausalEdge, got %v", err)
	}

	if sys != nil {
		t.Fatal("system should be nil on gate failure")
	}

	for _, want := range []string{"task.create", "task.craeted", "DomainConfig.Events"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should name %q: %v", want, err)
		}
	}
}

// TestSystem_CausalGate_CorrectDeclarationIsSilent pins that a correct
// declaration constructs and adds no causal diagnostic.
func TestSystem_CausalGate_CorrectDeclarationIsSilent(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain(
		[]event.Type{"task.created"}, false, system.Emits("task.created"),
	))
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	if hasCausalAdvisory(sys) {
		t.Fatalf("a declared command must not be advised: %+v", sys.ScreamReport().Diagnostics)
	}
}

// TestSystem_CausalGate_UndeclaredCommandAdvises pins the soft side: a
// command registered without an Emits declaration constructs and surfaces
// the causal.undeclared_command advisory naming the command.
func TestSystem_CausalGate_UndeclaredCommandAdvises(t *testing.T) {
	t.Parallel()

	for name, opts := range map[string][]system.RegisterCommandOption{
		"no option":      nil,
		"on stream only": {system.OnStream("Task")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sys, err := causalGateSystem(t, causalGateDomain([]event.Type{"task.created"}, false, opts...))
			if err != nil {
				t.Fatalf("system.New: %v", err)
			}

			var found bool

			for _, d := range sys.ScreamReport().Diagnostics {
				if d.Rule == causalGateRule && d.Tier == system.TierAdvisory &&
					strings.Contains(d.Detail, "task.create") {
					found = true
				}
			}

			if !found {
				t.Fatalf(
					"expected one %s advisory naming task.create, got %+v",
					causalGateRule,
					sys.ScreamReport().Diagnostics,
				)
			}
		})
	}
}

// TestSystem_CausalGate_EmptyEmitsCountsAsDeclared pins that Emits() with
// no argument is an explicit "emits nothing" declaration, not an omission.
func TestSystem_CausalGate_EmptyEmitsCountsAsDeclared(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain([]event.Type{"task.created"}, false, system.Emits()))
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	if hasCausalAdvisory(sys) || len(sys.CausalEdges()) != 0 {
		t.Fatalf("Emits() must be declared and edge-free: %+v, %v", sys.ScreamReport().Diagnostics, sys.CausalEdges())
	}
}

// TestSystem_CausalGate_DisableSilencesBoth pins that
// DisableCoeffectValidation turns off the hard error and the advisory.
func TestSystem_CausalGate_DisableSilencesBoth(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain([]event.Type{"task.created"}, true, system.Emits("task.craeted")))
	if err != nil {
		t.Fatalf("system.New with the gate disabled: %v", err)
	}

	if hasCausalAdvisory(sys) {
		t.Fatalf("the gate is disabled, no causal diagnostic expected: %+v", sys.ScreamReport().Diagnostics)
	}

	undeclared, err := causalGateSystem(t, causalGateDomain([]event.Type{"task.created"}, true))
	if err != nil {
		t.Fatalf("system.New with the gate disabled: %v", err)
	}

	if hasCausalAdvisory(undeclared) {
		t.Fatalf("the gate is disabled, no causal advisory expected: %+v", undeclared.ScreamReport().Diagnostics)
	}
}

// TestSystem_CausalGate_NoUniverseIsSilent pins that an app which declares
// no event universe is never checked (nothing to check against).
func TestSystem_CausalGate_NoUniverseIsSilent(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain(nil, false, system.Emits("task.craeted")))
	if err != nil {
		t.Fatalf("system.New without an event universe: %v", err)
	}

	if hasCausalAdvisory(sys) {
		t.Fatalf("no universe, no causal diagnostics expected: %+v", sys.ScreamReport().Diagnostics)
	}
}

// TestSystem_CausalGate_RegisterCommandReturnsError pins the direct path:
// RegisterCommand itself refuses a dangling declaration.
func TestSystem_CausalGate_RegisterCommandReturnsError(t *testing.T) {
	t.Parallel()

	sys, err := causalGateSystem(t, causalGateDomain([]event.Type{"task.created"}, false))
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	err = system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.other",
		causalNoopHandler, system.Emits("task.craeted"))

	if !errors.Is(err, system.ErrDanglingCausalEdge) {
		t.Fatalf("expected ErrDanglingCausalEdge from RegisterCommand, got %v", err)
	}
}

func hasCausalAdvisory(sys *system.System) bool {
	for _, d := range sys.ScreamReport().Diagnostics {
		if d.Rule == causalGateRule {
			return true
		}
	}

	return false
}
