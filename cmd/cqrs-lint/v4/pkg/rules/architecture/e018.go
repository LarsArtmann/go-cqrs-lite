package architecture

import (
	"context"
	"fmt"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// E018: Projection handles an event type that nothing emits.
// The mirror of E006 — E006 flags emitted-but-unhandled types, E018 flags
// handled-but-never-emitted ones: the typo class where a projection
// subscribes to "user.creted" and silently receives nothing forever. A type
// declared in the catalog counts as provided (external/imported events), and
// so does a type the domain schema-declares through the system helpers.
// With zero detected emissions the rule stays silent: the emission scanner
// only sees string-literal calls, so an empty producer set cannot
// distinguish a typo from an emission site it failed to parse.
//
// Fold cases are the C040 twin of this rule (same provider contract:
// emitted OR catalog-declared), keeping the three coeffect tiers in
// lockstep — runtime gate (system.DomainConfig.Events), static rules
// (E018 projections / C040 folds), docs side (catalog.ValidateCoeffects).
//
// The fold arms of a metaengine.Query declaration (the metaengine.On /
// OnTyped / OnRecord / OnRecordTyped arguments, published as
// Registry.MetaengineProjections) are read like classic subscriptions, each
// reported at its Query declaration, and they are this rule's alone: C040
// reports switch cases only, so a ghost arm is one finding. A struct-sample
// arm (metaengine.OnRecord(TaskDone{}, ...)) is unknown to this rule: a
// sample names a Go type, and the mapping from that type to the event-type
// string is not visible to the scanner, which records the sample apart
// (QueryDeclInfo.SampleTypes) instead of as an event type.
//
//nolint:ireturn // factory returns public interface
func NewE018Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E018-projection-without-emitter",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			if len(ctx.Registry.EventTypesEmitted) == 0 {
				return findings, nil
			}

			for _, proj := range ctx.Registry.Projections {
				for _, evtType := range proj.EventTypes {
					if e018Provided(ctx, evtType) {
						continue
					}

					f, err := e018Finding(ctx, proj, evtType)
					if err == nil {
						findings = append(findings, f)
					}
				}
			}

			findings = append(findings, e018MetaengineFindings(ctx)...)

			return findings, nil
		},
	)
}

// e018Provided reports whether any decider emits evtType, the catalog
// declares it, or the domain schema-declares it through the system helpers
// (Registry.SchemaEventTypes — a declared universe needs no local emitter).
func e018Provided(ctx *analyzer.AnalysisContext, evtType string) bool {
	if _, ok := ctx.Registry.EventTypesEmitted[evtType]; ok {
		return true
	}

	if ctx.Registry.SchemaEventTypes[evtType] {
		return true
	}

	return ctx.Registry.IsEventInCatalog(evtType)
}

// e018MetaengineFindings reports each metaengine fold arm whose event type
// nothing provides, under the same contract as a classic subscription (see
// e018Provided). A struct-sample arm never reaches this loop as an event
// type (see the rule's doc comment).
func e018MetaengineFindings(ctx *analyzer.AnalysisContext) []finding.Finding {
	var findings []finding.Finding

	for _, proj := range ctx.Registry.MetaengineProjections {
		for _, evtType := range proj.EventTypes {
			if e018Provided(ctx, evtType) {
				continue
			}

			f, err := e018MetaengineFinding(ctx, proj, evtType)
			if err == nil {
				findings = append(findings, f)
			}
		}
	}

	return findings
}

// e018Suggestion is the remediation both E018 findings share.
const e018Suggestion = "Fix the typo, emit it via event.New, or catalog.Event it when imported from another service; " +
	"system.New's coeffect gate (DomainConfig.Events) enforces the same contract at runtime"

// e018Finding builds the finding for one ghost subscription, anchored at the
// projection registration site.
func e018Finding(
	ctx *analyzer.AnalysisContext,
	proj analyzer.ProjectionInfo,
	evtType string,
) (finding.Finding, error) {
	name := proj.Name
	if name == "" {
		name = "subscription"
	}

	return e018Build(
		ctx,
		proj,
		fmt.Sprintf(
			"Projection %q handles event type %q that no decider emits and the catalog does not declare — possible typo",
			name,
			evtType,
		),
	)
}

// e018MetaengineFinding builds the finding for one ghost fold arm, anchored
// at its metaengine.Query declaration (the arm itself carries no position).
func e018MetaengineFinding(
	ctx *analyzer.AnalysisContext,
	proj analyzer.ProjectionInfo,
	evtType string,
) (finding.Finding, error) {
	return e018Build(
		ctx,
		proj,
		fmt.Sprintf("Metaengine fold arm in %q handles event type %q that nothing emits", proj.Name, evtType),
	)
}

// e018Build stamps the fields both E018 findings share.
func e018Build(
	ctx *analyzer.AnalysisContext,
	proj analyzer.ProjectionInfo,
	message string,
) (finding.Finding, error) {
	pos := finding.Pos(finding.FilePath(proj.File), proj.Pos.Line, proj.Pos.Column)
	if proj.File == "" {
		pos = finding.Pos(finding.FilePath(ctx.ProjectRoot+"/go.mod"), 1, 1)
	}

	return findingTemplate.Builder(
		"E018",
		message,
		finding.SeverityWarning,
		pos,
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(finding.ConfidenceMedium).
		WithSuggestion(e018Suggestion).
		WithSnippet(ctx.SourceLine(proj.File, proj.Pos.Line)).
		Build()
}
