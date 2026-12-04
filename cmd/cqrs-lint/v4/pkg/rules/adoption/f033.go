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
// Baseline for existing consumers: put //cqrs-lint:ignore(F033) with a
// reason on the flagged registration site, or list F033 under "disable" in
// the "rules" key of .cqrs-lint.json together with a "disable-reasons"
// entry that names the migration ticket. The rule is not locked by the
// owner policy (ADR-0170), so neither path needs an owner waiver.
//
//nolint:ireturn // factory returns public interface
func NewF033Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F033-hand-registered-catalog-beside-system",
		func(_ context.Context) ([]finding.Finding, error) {
			var out []finding.Finding

			for _, sc := range coachingScopes(ctx) {
				if !importsPathIn(sc.files, systemModuleFragment) ||
					importsPathIn(sc.files, "go-cqrs-lite/systemcatalog") {
					continue
				}

				pos, ok := firstHandCatalogSiteIn(ctx.Fset, sc.files)
				if !ok {
					continue
				}

				out = append(out, singleWarningFinding(
					ctx,
					"F033",
					"Hand-registered catalog beside a System — the inventory is a copy " +
						"of the DomainConfig that nothing keeps in sync",
					"Derive the catalog instead: systemcatalog.DeriveInto(builder, sys, domain) " +
						"registers the commands, queries, and declared event universe of a booted " +
						"System on your catalog.Builder (systemcatalog.FromDomainConfig boots an " +
						"ephemeral System when you have none); keep curated entries through " +
						"systemcatalog.WithMessageOverrides and systemcatalog.WithCurator. " +
						"To defer: //cqrs-lint:ignore(F033) <reason> at this site, or \"F033\" in " +
						"rules.disable plus a rules.disable-reasons entry in .cqrs-lint.json.",
					pos, finding.ConfidenceMedium,
				)...)
			}

			return out, nil
		},
	)
}

const systemModuleFragment = "go-cqrs-lite/system/v"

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
