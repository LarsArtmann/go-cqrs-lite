package adoption

import (
	"context"
	"go/token"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// F033 detects a hand-registered catalog beside a System: a non-test file
// imports catalog/simple or calls catalog.NewBuilder while the same module
// also imports the system module and never imports systemcatalog.
//
// A hand-built inventory is a copy of the DomainConfig's message universe.
// Every event added to the domain has to be re-registered by hand, and
// nothing fails when it is not: the copy silently drifts from the declared
// truth. systemcatalog derives the inventory instead: DeriveInto registers
// the commands, queries, and declared event universe of a booted System on
// an existing catalog.Builder, FromDomainConfig boots an ephemeral System
// for the derivation, and WithMessageOverrides plus WithCurator keep the
// curated parts (typed payload schemas, display names, users, flows) that
// derivation must not own.
//
// Scope: modules without a system import are out of scope (no System, no
// derivation path); catalog usage in test files only is out of scope; any
// systemcatalog import satisfies the rule. Severity is warning because the
// hand-registered catalog still builds and exports: the finding is advice
// to stop copying, not a broken build.
//
// When the registry can read the scope's events, the message also names the
// drift: domain events the hand catalog does not declare, and catalog events
// the domain does not know. f033_drift.go states what the check can know and
// where it stays silent.
//
// Baseline for existing consumers (18 hand-registering repos as of
// 2026-12-03): check in a findings baseline (cqrs-lint --baseline
// .cqrs-lint-baseline.json, regenerate with --update-baseline) so only NEW
// hand-registered sites gate; waive single sites with
// //cqrs-lint:ignore(F033) plus a reason; turn the rule off project-wide
// with rules.disable plus a rules.disable-reasons entry in .cqrs-lint.json.
// The rule is not locked by the owner policy (ADR-0170), so none of the
// three paths needs an owner waiver.
//
//nolint:ireturn // factory returns public interface
func NewF033Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F033-hand-registered-catalog-beside-system",
		func(_ context.Context) ([]finding.Finding, error) {
			scopes := coachingScopes(ctx)
			out := make([]finding.Finding, 0, len(scopes))

			for _, sc := range scopes {
				out = append(out, f033FindingsInScope(ctx, sc, len(scopes) == 1)...)
			}

			return out, nil
		},
	)
}

// f033FindingsInScope returns the rule's finding for one module scope, or
// nothing when the scope does not hand-register a catalog beside a System.
// soleScope reports whether the scope is the context's only module.
func f033FindingsInScope(ctx *analyzer.AnalysisContext, sc moduleScope, soleScope bool) []finding.Finding {
	pos, ok := f033HandCatalogSiteInScope(ctx, sc)
	if !ok {
		return nil
	}

	message := "Hand-registered catalog beside a System — the inventory is a copy " +
		"of the DomainConfig that nothing keeps in sync"
	message += f033DriftSuffix(ctx, sc, soleScope)

	return singleWarningFinding(
		ctx,
		"F033",
		message,
		"Derive the catalog instead: systemcatalog.DeriveInto(builder, sys, domain) "+
			"registers the commands, queries, and declared event universe of a booted "+
			"System on your catalog.Builder (systemcatalog.FromDomainConfig boots an "+
			"ephemeral System when you have none); keep curated entries through "+
			"systemcatalog.WithMessageOverrides and systemcatalog.WithCurator. "+
			"To migrate gradually: cqrs-lint --baseline .cqrs-lint-baseline.json "+
			"hides the findings you already adjudicated so only NEW hand-registered "+
			"sites gate the build; //cqrs-lint:ignore(F033) <reason> waives a single "+
			"site; rules.disable plus a rules.disable-reasons entry in "+
			".cqrs-lint.json turns the rule off project-wide.",
		pos, finding.ConfidenceMedium,
	)
}

const systemModuleFragment = "go-cqrs-lite/system/v"

// f033HandCatalogSiteInScope returns the position of the scope's first
// hand-registered catalog site: the scope imports the system module, never
// systemcatalog, and holds a catalog/simple import or a catalog.NewBuilder
// call. ok is false when the scope is out of the rule's scope.
func f033HandCatalogSiteInScope(
	ctx *analyzer.AnalysisContext,
	sc moduleScope,
) (token.Position, bool) {
	if !importsPathIn(sc.files, systemModuleFragment) ||
		importsPathIn(sc.files, "go-cqrs-lite/systemcatalog") {
		return token.Position{}, false
	}

	return firstHandCatalogSiteIn(ctx.Fset, sc.files)
}

// firstHandCatalogSiteIn returns the position of the first hand-registered
// catalog site in files: a catalog/simple import, else a catalog.NewBuilder
// call. Files without either are skipped.
func firstHandCatalogSiteIn(
	fset *token.FileSet,
	files []*analyzer.GoFile,
) (token.Position, bool) {
	for _, gf := range files {
		if gf == nil || gf.IsTest || gf.AST == nil {
			continue
		}

		for _, imp := range gf.AST.Imports {
			if imp != nil && imp.Path != nil &&
				analyzer.PathContainsFragment(strings.Trim(imp.Path.Value, `"`), "go-cqrs-lite/catalog/simple") {
				return fset.Position(imp.Pos()), true
			}
		}
	}

	return firstCallPosIn(fset, files, "catalog", "NewBuilder")
}
