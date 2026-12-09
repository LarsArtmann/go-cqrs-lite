package systemscenario_test

import (
	"context"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

// causalScenario boots the task fixture with a declared event universe and
// one extra command, task.declared, that declares emits but emits
// task.updated. Commands from the fixture stay undeclared.
func causalScenario(t *testing.T, emits ...event.Type) (*systemscenario.Scenario, id.StreamRef, context.Context) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)

	domain := taskDomain()
	domain.Events = []event.Type{"task.created", "task.updated"}
	fixtureCommands := domain.Commands
	domain.Commands = func(sys *system.System) {
		fixtureCommands(sys)
		system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.declared",
			func(ctx context.Context, cmd *command.BasicCommand) system.Op[TaskState] {
				return system.Execute(ctx, cmd.StreamID(), "Task",
					func(state TaskState, version event.Version) ([]event.Event, error) {
						return []event.Event{taskEvent("task.updated", cmd.StreamID(), 1, TaskUpdated{
							ID: cmd.StreamID().String(), Title: "causal", Status: "completed",
						})}, nil
					})
			}, system.Emits(emits...))
	}

	ref := id.NewStreamRef("Task", id.NewStreamID())

	return systemscenario.System(t, ctx, domain, memoryDeployment()), ref, ctx
}

// TestSystem_AssertDeclaredEmits_Pass pins the public check on a journal
// whose caused events all match their command's declaration, and on
// undeclared fixture commands, which enforce nothing.
func TestSystem_AssertDeclaredEmits_Pass(t *testing.T) {
	t.Parallel()

	sc, ref, ctx := causalScenario(t, "task.updated")

	sc.Given().Command(newTaskCmd("task.create", ref.ID)).
		When(newTaskCmd("task.declared", ref.ID)).
		Then("task.updated").
		Then()

	systemscenario.AssertDeclaredEmits(t, ctx, sc.System())
}
