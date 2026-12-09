package systemscenario

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// AssertDeclaredEmits fails when the journal contradicts an emits
// declaration (ADR-0171, declared means enforced): an event caused by a
// command that declares system.Emits must be of a declared event type.
// Events caused by undeclared commands and events without causation are
// ignored, so a scenario stays valid while declarations are rolled out.
//
//	systemscenario.AssertDeclaredEmits(t, ctx, sc.System())
func AssertDeclaredEmits(t *testing.T, ctx context.Context, sys *system.System) {
	t.Helper()

	violations, err := declaredEmitsViolations(ctx, sys)
	if err != nil {
		t.Fatalf("AssertDeclaredEmits: %v", err)
	}

	if len(violations) > 0 {
		t.Fatalf("AssertDeclaredEmits: %d declaration(s) contradicted by the journal:\n%s",
			len(violations), strings.Join(violations, "\n"))
	}
}

// declaredEmitsViolations reads the journal and returns one line per
// journal event that a declared command emitted without declaring it.
func declaredEmitsViolations(ctx context.Context, sys *system.System) ([]string, error) {
	events, err := readJournalEvents(ctx, sys, "systemscenario.causal.no_journal", "AssertDeclaredEmits")
	if err != nil {
		return nil, err
	}

	return undeclaredEmits(events, declaredEmitsByCommand(sys.CommandRegistrations())), nil
}

// readJournalEvents reads the whole journal of a booted system. code names
// the caller's error family code for a store without a Journal; caller
// prefixes the read error.
func readJournalEvents(
	ctx context.Context, sys *system.System, code, caller string,
) ([]event.Event, error) {
	journal, ok := sys.EventStore().(event.Journal)
	if !ok {
		return nil, errorfamily.NewRejection(
			code,
			fmt.Sprintf("event store of %T does not implement event.Journal", sys.EventStore()),
		)
	}

	events, err := journal.ReadAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: read journal: %w", caller, err)
	}

	return events, nil
}

// declaredEmitsByCommand keeps only the commands that carry an Emits
// declaration: an undeclared command enforces nothing.
func declaredEmitsByCommand(regs []system.CommandRegistration) map[string]map[event.Type]struct{} {
	declared := make(map[string]map[event.Type]struct{})

	for _, reg := range regs {
		if len(reg.Emits) == 0 {
			continue
		}

		types := make(map[event.Type]struct{}, len(reg.Emits))
		for _, evtType := range reg.Emits {
			types[evtType] = struct{}{}
		}

		declared[string(reg.Type)] = types
	}

	return declared
}

// undeclaredEmits pairs every caused journal event with its command's
// declaration. Returns the sorted violation lines.
func undeclaredEmits(events []event.Event, declared map[string]map[event.Type]struct{}) []string {
	var violations []string

	for _, evt := range events {
		cmdType := causingCommand(evt)
		if cmdType == "" {
			continue
		}

		emits, isDeclared := declared[cmdType]
		if !isDeclared {
			continue
		}

		if _, ok := emits[evt.Type()]; ok {
			continue
		}

		violations = append(violations, fmt.Sprintf(
			"command %s emitted %s without declaring it (declare it with system.Emits, or stop emitting it)",
			cmdType, evt.Type(),
		))
	}

	slices.Sort(violations)

	return slices.Compact(violations)
}

// causingCommand returns the command type that caused the event: the typed
// causation first, the custom command.type key second, "" when neither.
func causingCommand(evt event.Event) string {
	md := evt.Metadata()
	if md.Causation != nil && md.Causation.CommandType != "" {
		return md.Causation.CommandType
	}

	if cmdType, ok := md.Custom[event.MetadataKeyCommandType]; ok {
		return cmdType
	}

	return ""
}
