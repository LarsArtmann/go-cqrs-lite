package correctness

import (
	"context"
	"fmt"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// C040: Dead fold case detection (reverse direction of C038).
//
// C038 checks "emitted type not handled by any fold" (emit → fold direction).
// C040 checks "fold handles a type that nobody ever emits" (fold → emit
// direction). A dead fold case is either leftover from a removed/renamed
// event, or the fold case string itself has a typo.
//
// Provider parity with E018 and the runtime coeffect gate: a type declared
// via catalog.Event counts as provided (events imported from another
// service), so an imported fold case is NOT dead code.
//
// Safety: C040 only defers to C038 when a near-miss emitter exists AND that
// near-miss type is not itself handled by a fold case. When the near-miss IS
// handled (the fold carries both "user.created" and its typo "user.creted"),
// C038 sees the emission as handled and stays silent — C040 fires there
// instead, so a typo'd case cannot hide behind its corrected twin. C040 also
// suppresses entirely when no emissions are detected (cross-module safety:
// the linter may only see the fold side).
//
// The fold arms of a metaengine.Query declaration (the metaengine.On /
// OnTyped / OnRecord / OnRecordTyped arguments, published as
// Registry.MetaengineProjections) are fold cases too. An arm is dead when
// its event type is neither emitted nor catalog-declared and it is not a
// struct-sample name that event.New uses as a payload
// (Registry.EventPayloadTypes: a sample names a Go type, not an
// event-type string). Arms are reported at their Query declaration, the
// position the registry carries; the near-miss deferral above stays a
// switch-case rule.
//
//nolint:ireturn // factory returns public interface
func NewC040Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"C040-dead-fold-case",
		func(_ context.Context) ([]finding.Finding, error) {
			emitted := ctx.Registry.EventTypesEmitted
			if len(emitted) == 0 {
				return nil, nil
			}

			findings := c040SwitchFoldFindings(ctx, emitted)
			findings = append(findings, c040MetaengineArmFindings(ctx)...)

			return findings, nil
		},
	)
}

// c040SwitchFoldFindings reports the dead cases among the switch-statement
// fold cases.
func c040SwitchFoldFindings(
	ctx *analyzer.AnalysisContext,
	emitted map[string]analyzer.EventEmission,
) []finding.Finding {
	foldCases := ctx.CollectFoldCasesWithPos()
	if len(foldCases) == 0 {
		return nil
	}

	emittedList, emittedSet := c040EmittedIndex(emitted)
	handledSet := c040HandledSet(foldCases)

	var findings []finding.Finding

	for _, fc := range foldCases {
		if emittedSet[fc.Value] || ctx.Registry.IsEventInCatalog(fc.Value) {
			continue
		}

		if closest, dist := nearestMatch(
			fc.Value,
			emittedList,
		); dist <= 2 &&
			!handledSet[closest] {
			// A near-miss emitter exists and nothing folds it — C038
			// reports the mismatch from the emit side.
			continue
		}

		f, err := c040FoldCaseFinding(ctx, fc)
		lintutil.AppendBuild(&findings, f, err)
	}

	return findings
}

// c040EmittedIndex splits the emitted event types into the list nearestMatch
// ranks and the exact-match set.
func c040EmittedIndex(emitted map[string]analyzer.EventEmission) ([]string, map[string]bool) {
	emittedList := make([]string, 0, len(emitted))
	for t := range emitted {
		emittedList = append(emittedList, t)
	}

	emittedSet := make(map[string]bool, len(emitted))
	for t := range emitted {
		emittedSet[t] = true
	}

	return emittedList, emittedSet
}

// c040HandledSet returns the values of every switch fold case.
func c040HandledSet(foldCases []analyzer.FoldCaseInfo) map[string]bool {
	handledSet := make(map[string]bool, len(foldCases))
	for _, fc := range foldCases {
		handledSet[fc.Value] = true
	}

	return handledSet
}

// c040MetaengineArmFindings reports each metaengine fold arm whose event
// type nothing provides (see c040ArmProvided).
func c040MetaengineArmFindings(ctx *analyzer.AnalysisContext) []finding.Finding {
	var findings []finding.Finding

	for _, proj := range ctx.Registry.MetaengineProjections {
		for _, evtType := range proj.EventTypes {
			if c040ArmProvided(ctx, evtType) {
				continue
			}

			f, err := c040ArmFinding(ctx, proj, evtType)
			lintutil.AppendBuild(&findings, f, err)
		}
	}

	return findings
}

// c040ArmProvided reports whether anything provides a metaengine arm's event
// type: an emission, a catalog declaration, or a struct-sample name that
// event.New uses as a payload.
func c040ArmProvided(ctx *analyzer.AnalysisContext, evtType string) bool {
	if _, ok := ctx.Registry.EventTypesEmitted[evtType]; ok {
		return true
	}

	return ctx.Registry.IsEventInCatalog(evtType) || ctx.Registry.EventPayloadTypes[evtType]
}

// c040Suggestion is the remediation both C040 findings share; the event type
// is formatted in.
const c040Suggestion = "Remove the case for %q, fix the typo, or catalog.Event it when imported from another service; " +
	"system.New's coeffect gate (DomainConfig.Events) enforces the same contract at runtime"

// c040FoldCaseFinding builds the finding for one dead switch fold case,
// anchored at its case label.
func c040FoldCaseFinding(ctx *analyzer.AnalysisContext, fc analyzer.FoldCaseInfo) (finding.Finding, error) {
	return findingTemplate.Builder(
		"C040",
		fmt.Sprintf(
			"Fold case %q in %s is never emitted via event.New and the catalog does not declare it — "+
				"dead code or a typo in the fold case string",
			fc.Value,
			fc.FoldName,
		),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(fc.File), fc.Pos.Line, fc.Pos.Column),
	).
		WithConfidence(finding.ConfidenceMedium).
		WithFixStrategy(finding.FixStrategySuggest).
		WithSuggestion(fmt.Sprintf(c040Suggestion, fc.Value)).
		WithSnippet(ctx.SourceLine(fc.File, fc.Pos.Line)).
		Build()
}

// c040ArmFinding builds the finding for one dead metaengine fold arm,
// anchored at its metaengine.Query declaration.
func c040ArmFinding(
	ctx *analyzer.AnalysisContext,
	proj analyzer.ProjectionInfo,
	evtType string,
) (finding.Finding, error) {
	return findingTemplate.Builder(
		"C040",
		fmt.Sprintf("Dead metaengine fold arm in %q: event type %q is never emitted", proj.Name, evtType),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(proj.File), proj.Pos.Line, proj.Pos.Column),
	).
		WithConfidence(finding.ConfidenceMedium).
		WithFixStrategy(finding.FixStrategySuggest).
		WithSuggestion(fmt.Sprintf(c040Suggestion, evtType)).
		WithSnippet(ctx.SourceLine(proj.File, proj.Pos.Line)).
		Build()
}

// C040's switch fold cases come from the shared analyzer collector
// ([analyzer.AnalysisContext.CollectFoldCasesWithPos]), which also powers
// C038 and resolves const-identifier case labels to their string values.
