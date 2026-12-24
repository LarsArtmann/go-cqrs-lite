package architecture

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// E001: Layer violation.
// Detects Tier 0 modules (id, kv, dedup, dispatcher) importing Tier 3+ modules (decider, middleware).
//
//nolint:ireturn // factory returns public interface
func NewE001Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E001-layer-violation",
		func(_ context.Context) ([]finding.Finding, error) {
			tier0Modules := map[string]bool{
				"go-cqrs-lite/id":         true,
				"go-cqrs-lite/kv":         true,
				"go-cqrs-lite/dedup":      true,
				"go-cqrs-lite/dispatcher": true,
			}
			highTierPrefixes := []string{
				"decider", "middleware", "projectionhost", "scenario",
				"storage", "watermill", "transport", "catalog",
			}

			var findings []finding.Finding

			for _, pkg := range ctx.Packages {
				if pkg.PkgPath == "" || !isCQRSModule(pkg.PkgPath) {
					continue
				}

				pkgBase := strings.TrimPrefix(pkg.PkgPath, "github.com/larsartmann/go-cqrs-lite/")
				if !tier0Modules["go-cqrs-lite/"+pkgBase] {
					continue
				}

				for _, imp := range pkg.Imports {
					if imp == nil {
						continue
					}

					impPath := strings.TrimPrefix(
						imp.PkgPath,
						"github.com/larsartmann/go-cqrs-lite/",
					)
					for _, high := range highTierPrefixes {
						if strings.HasPrefix(impPath, high) {
							f, err := findingTemplate.Builder(
								"E001",
								fmt.Sprintf(
									"Tier-0 module %q imports Tier-3+ module %q — dependency direction violation",
									pkgBase,
									impPath,
								),
								finding.SeverityError,
								finding.Pos(finding.FilePath(ctx.ProjectRoot+"/go.mod"), 1, 1),
							).
								WithCategory(finding.CategoryStructure).
								WithConfidence(finding.ConfidenceHigh).
								WithSuggestion("Tier 0 modules must have zero dependencies on higher tiers").
								Build()
							if err == nil {
								findings = append(findings, f)
							}

							break
						}
					}
				}
			}

			return findings, nil
		},
	)
}

// E002: Circular dependency.
// Detects packages in the analyzed project that import each other.
//
//nolint:ireturn // factory returns public interface
func NewE002Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E002-circular-dependency",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			seen := make(map[string]bool)

			for _, pkg := range ctx.Packages {
				if pkg.PkgPath == "" {
					continue
				}

				for _, imp := range pkg.Imports {
					if imp == nil || imp.PkgPath == "" {
						continue
					}

					for _, reversePkg := range ctx.Packages {
						if reversePkg.PkgPath != imp.PkgPath {
							continue
						}

						for _, reverseImp := range reversePkg.Imports {
							if reverseImp != nil && reverseImp.PkgPath == pkg.PkgPath {
								key := pkg.PkgPath + " <-> " + imp.PkgPath
								if seen[key] || seen[imp.PkgPath+" <-> "+pkg.PkgPath] {
									continue
								}

								seen[key] = true

								f, err := findingTemplate.Builder(
									"E002",
									fmt.Sprintf("Circular dependency: %s ↔ %s", pkg.PkgPath, imp.PkgPath),
									finding.SeverityError,
									finding.Pos(finding.FilePath(ctx.ProjectRoot+"/go.mod"), 1, 1),
								).
									WithCategory(finding.CategoryStructure).
									WithConfidence(finding.ConfidenceHigh).
									WithSuggestion("Break the cycle by extracting shared code into a third package").
									Build()
								if err == nil {
									findings = append(findings, f)
								}
							}
						}
					}
				}
			}

			return findings, nil
		},
	)
}

// E006: Event without projection or fold handler.
// Detects event types emitted by deciders but not handled by any projection
// or fold/apply function. An event that IS consumed by a fold (decider state
// evolution) is NOT orphaned even if no projection handles it — the fold is
// the handler. This rule only fires for truly orphaned events: emitted but
// consumed by neither a fold nor a projection.
//
// The fold arms of a metaengine.Query declaration (metaengine.On, OnTyped,
// OnRecord, OnRecordTyped; Registry.MetaengineProjections) are handlers too:
// every event type an arm names marks that type as handled, like a classic
// projection's subscription. An arm written as a struct sample
// (metaengine.OnRecord(TaskDone{}, ...)) handles the event type that equals
// the sample's Go type name, which is what metaengine.On and OnRecord derive
// from the sample: that name (QueryDeclInfo.SampleTypes) marks the event type
// as handled here as well.
//
//nolint:ireturn // factory returns public interface
func NewE006Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E006-event-without-projection",
		func(_ context.Context) ([]finding.Finding, error) {
			handledTypes := e006HandledTypes(ctx)

			emittedTypes := make(map[string]analyzer.EventEmission)
			maps.Copy(emittedTypes, ctx.Registry.EventTypesEmitted)

			var findings []finding.Finding

			for evtType, emission := range emittedTypes {
				if handledTypes[evtType] {
					continue
				}

				f, err := e006Finding(ctx, evtType, emission)
				if err == nil {
					findings = append(findings, f)
				}
			}

			return findings, nil
		},
	)
}

// e006HandledTypes collects every event type a handler consumes: classic
// projection subscriptions, metaengine fold arms (the event types they name
// and the type names of their struct samples), and switch fold cases.
func e006HandledTypes(ctx *analyzer.AnalysisContext) map[string]bool {
	handledTypes := make(map[string]bool)

	for _, projections := range [][]analyzer.ProjectionInfo{
		ctx.Registry.Projections,
		ctx.Registry.MetaengineProjections,
	} {
		for _, proj := range projections {
			for _, t := range proj.EventTypes {
				handledTypes[t] = true
			}
		}
	}

	for _, query := range ctx.Registry.MetaengineQueries {
		for _, sample := range query.SampleTypes {
			handledTypes[sample] = true
		}
	}

	for _, c := range ctx.CollectFoldCaseStrings() {
		handledTypes[c] = true
	}

	return handledTypes
}

// e006Finding builds the orphaned-event finding, anchored at the emission
// site (at the module root when the scanner recorded no file).
func e006Finding(
	ctx *analyzer.AnalysisContext,
	evtType string,
	emission analyzer.EventEmission,
) (finding.Finding, error) {
	pos := finding.Pos(finding.FilePath(emission.File), emission.Line, 1)
	if emission.File == "" {
		pos = finding.Pos(finding.FilePath(ctx.ProjectRoot+"/go.mod"), 1, 1)
	}

	return findingTemplate.Builder(
		"E006",
		fmt.Sprintf("Event type %q is emitted but no projection or fold handles it", evtType),
		finding.SeverityInfo,
		pos,
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(finding.ConfidenceLow).
		WithSuggestion("Register a projection or add a fold case for this event type, or suppress if intentionally " +
			"unhandled").
		WithSnippet(ctx.SourceLine(emission.File, emission.Line)).
		Build()
}

func isCQRSModule(path string) bool {
	return analyzer.IsCQRSModulePath(path)
}
