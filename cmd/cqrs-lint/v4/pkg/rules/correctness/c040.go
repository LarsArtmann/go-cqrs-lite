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
// Registry.MetaengineProjections) are not this rule's findings: an arm is
// both a subscription and a fold case, and E018 owns it (one finding per
// ghost arm), so C040 reports switch cases only and never fires beside E018
// at the same position. Their handled types do feed C040's provided test,
// the same union C038 counts as handled: a switch case that an arm also
// handles, by its event type or a struct sample's type name, is a
// legitimate twin pair, not a dead label.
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

			return c040SwitchFoldFindings(ctx, emitted), nil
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
	armHandledSet := c040ArmHandledSet(ctx)

	var findings []finding.Finding

	for _, fc := range foldCases {
		if emittedSet[fc.Value] ||
			ctx.Registry.IsEventInCatalog(fc.Value) ||
			armHandledSet[fc.Value] {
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

// c040ArmHandledSet returns the event types the metaengine fold arms handle:
// every published projection arm's event type and every query declaration's
// struct-sample type name, the same union C038 counts as handled. A switch
// case that an arm also handles is a legitimate twin pair, not a dead label.
func c040ArmHandledSet(ctx *analyzer.AnalysisContext) map[string]bool {
	handled := make(map[string]bool)

	for _, proj := range ctx.Registry.MetaengineProjections {
		for _, eventType := range proj.EventTypes {
			handled[eventType] = true
		}
	}

	for _, query := range ctx.Registry.MetaengineQueries {
		for _, sampleType := range query.SampleTypes {
			handled[sampleType] = true
		}
	}

	return handled
}

// c040Suggestion is C040's remediation; the event type is formatted in.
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

// C040's switch fold cases come from the shared analyzer collector
// ([analyzer.AnalysisContext.CollectFoldCasesWithPos]), which also powers
// C038 and resolves const-identifier case labels to their string values.
