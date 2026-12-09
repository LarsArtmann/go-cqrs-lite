package systemcatalog

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

var archiveCmdID = id.NewCommandID()

type archiveTaskCmd struct {
	Title string `json:"title"`
}

func (c archiveTaskCmd) Type() command.Type    { return "task.archive" }
func (c archiveTaskCmd) StreamID() id.StreamID { return fixtureStream }
func (c archiveTaskCmd) ID() id.CommandID      { return archiveCmdID }

func causalDomain(emits ...event.Type) system.DomainConfig {
	return system.DomainConfig{
		Commands: func(sys *system.System) {
			system.RegisterDecider(sys, "Task", decider.Decider[string]{
				Initial: "",
				Apply: func(state string, evt event.Event) (string, error) {
					return state, nil
				},
			})

			system.RegisterCommand[archiveTaskCmd, string](sys, "task.archive",
				func(ctx context.Context, cmd archiveTaskCmd) system.Op[string] {
					return system.Execute(ctx, fixtureStream, "Task",
						func(_ string, _ event.Version) ([]event.Event, error) {
							return nil, nil
						})
				},
				system.Emits(emits...),
			)
		},
		Events: []event.Type{evtCreated, evtCompleted},
		Schema: []schema.EventSchema{
			schema.Event(evtCreated, 2),
		},
	}
}

// TestFromDomainConfig_DeclaredEmitsBecomeCommandTriggers locks the causal
// contract: a command registration's Emits become the derived command
// message's triggers, one ref per emitted event type, carrying the id and
// version the derived event message declares.
func TestFromDomainConfig_DeclaredEmitsBecomeCommandTriggers(t *testing.T) {
	cat, err := FromDomainConfig(context.Background(), causalDomain(evtCompleted, evtCreated),
		WithTitle("Task Service"),
	)
	if err != nil {
		t.Fatalf("FromDomainConfig: %v", err)
	}

	cmd := messageByID(t, cat.Services[0].Commands, "task.archive")

	want := []catalog.Ref{
		{ID: "task.completed"},
		{ID: "task.created", Version: "2"},
	}
	if !slices.Equal(cmd.Triggers, want) {
		t.Errorf("triggers = %+v, want %+v", cmd.Triggers, want)
	}

	if violations := cat.Validate(); len(violations) > 0 {
		t.Errorf("derived catalog invalid: %v", violations)
	}
}

// TestFromDomainConfig_NoEmitsDerivesWithoutTriggers pins the regression
// guard for unchanged derivation: a command registered without Emits derives
// without triggers, exactly as it did before causal derivation landed.
func TestFromDomainConfig_NoEmitsDerivesWithoutTriggers(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"))

	cmd := messageByID(t, cat.Services[0].Commands, "task.create")

	if len(cmd.Triggers) != 0 {
		t.Errorf("triggers = %+v, want none", cmd.Triggers)
	}
}

// TestFromDomainConfig_UnknownEmittedEventFailsValidation locks the honesty
// contract: an emitted event type outside the declared universe dangles and
// surfaces through [ErrCatalogValidation] with an error naming the service,
// the command and the unknown event type.
func TestFromDomainConfig_UnknownEmittedEventFailsValidation(t *testing.T) {
	_, err := FromDomainConfig(context.Background(), causalDomain("task.vanished"),
		WithTitle("Task Service"),
	)
	if err == nil {
		t.Fatal("unknown emitted event type must fail derivation, got nil error")
	}

	if !errors.Is(err, ErrCatalogValidation) {
		t.Fatalf("err = %v, want it to wrap ErrCatalogValidation", err)
	}

	for _, part := range []string{"task-service", "task.archive", "task.vanished"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not name %q", err.Error(), part)
		}
	}
}
