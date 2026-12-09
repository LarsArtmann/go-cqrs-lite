package system

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// ErrDanglingCausalEdge is returned by [New] or [RegisterCommand] when a
// command declares with [Emits] an event type that DomainConfig.Events does
// not declare. Nearly always a typo in the declaration.
var ErrDanglingCausalEdge = errors.New("system: dangling causal edge (causal gate)")

// causalRuleName is the ScreamReport rule id for the undeclared-command advisory.
const causalRuleName = "causal.undeclared_command"

// checkCausalDeclaration is the causal gate for one command. Declared means
// enforced: an emitted event type outside the declared event universe is a
// hard error. Undeclared means advisory: a command registered without
// [Emits] is reported, never refused. Both are silenced by
// DomainConfig.DisableCoeffectValidation, and both stay silent while no
// event universe is declared.
func (s *System) checkCausalDeclaration(name commandType, decl commandDeclaration) error {
	if s.coeffectDisabled || len(s.eventUniverse) == 0 {
		return nil
	}

	for _, evtType := range decl.emits {
		if slices.Contains(s.eventUniverse, evtType) {
			continue
		}

		return fmt.Errorf(
			"%w: command %s declares that it emits %s, which DomainConfig.Events does not "+
				"declare (add the event type to DomainConfig.Events, remove it from "+
				"system.Emits, or silence with DomainConfig.DisableCoeffectValidation)",
			ErrDanglingCausalEdge, name, evtType,
		)
	}

	return nil
}

// adviseUndeclaredCommand records the advisory for a command registered
// without an Emits declaration. It is called with s.mu held.
func (s *System) adviseUndeclaredCommand(name commandType) {
	if s.coeffectDisabled || s.safetyReport == nil {
		return
	}

	s.safetyReport.Diagnostics = append(s.safetyReport.Diagnostics, ScreamDiagnostic{
		Tier: TierAdvisory,
		Rule: causalRuleName,
		Detail: fmt.Sprintf(
			"command %s is registered without a system.Emits declaration, so its causal "+
				"edges are unknown (declare them with system.Emits)",
			name,
		),
	})

	slog.Warn("system: command registered without an emits declaration", "command_type", string(name))
}

// validateCausalDeclarations is the causal gate over every command registered
// so far. [New] runs it after the Commands closure, because the closure
// cannot return the error a swallowed [RegisterCommand] produced.
func (s *System) validateCausalDeclarations() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, name := range slices.Sorted(maps_Keys(s.cmdDecl)) {
		if err := s.checkCausalDeclaration(name, s.cmdDecl[name]); err != nil {
			return err
		}
	}

	return nil
}

var _ = event.Type("")
