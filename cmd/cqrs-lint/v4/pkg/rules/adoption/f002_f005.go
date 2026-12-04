package adoption

import (
	"context"
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// F002 detects projects with 3+ event types that do not call catalog.NewBuilder.
// The catalog module generates AsyncAPI, OpenAPI, D2, and EventCatalog docs.
//
//nolint:ireturn // factory returns public interface
func NewF002Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F002-no-catalog-documentation",
		func(_ context.Context) ([]finding.Finding, error) {
			if eventCount(ctx) < 3 {
				return nil, nil
			}

			// catalog/simple.New is a thin, canonical wrapper around
			// catalog.NewBuilder; consumers declaring their whole vocabulary
			// through the builder are fully documented.
			if projectHasCall(ctx, "catalog", "NewBuilder") ||
				projectHasCallInPath(ctx, "go-cqrs-lite/catalog/simple", "New") {
				return nil, nil
			}

			pos, ok := firstFilePos(ctx)
			if !ok {
				return nil, nil
			}

			return singleInfoFinding(
				ctx,
				"F002",
				"Project has "+itoa(eventCount(ctx))+
					" event types but no catalog.NewBuilder — event documentation "+
					"is not generated",
				"Import catalog and call catalog.NewBuilder() to generate AsyncAPI, "+
					"OpenAPI, D2 diagrams, and EventCatalog documentation from your "+
					"event types.",
				pos, finding.ConfidenceLow,
			), nil
		},
	)
}

// F005 detects projects with evolving event schemas (a schema version beyond
// the first, or 5+ event types) that declare no version migration: neither a
// schema.NewUpcaster registration nor a system.SchemaEvent declaration.
//
//nolint:ireturn // factory returns public interface
func NewF005Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F005-no-schema-upcasters",
		func(_ context.Context) ([]finding.Finding, error) {
			if f005Satisfied(ctx) {
				return nil, nil
			}

			hasVersioning := hasSchemaVersionBeyondFirst(ctx)
			if eventCount(ctx) < 5 && !hasVersioning {
				return nil, nil
			}

			pos, ok := firstFilePos(ctx)
			if !ok {
				return nil, nil
			}

			return singleInfoFinding(
				ctx, "F005", f005Message(hasVersioning),
				"Use schema.NewUpcaster(eventType, fromVersion, migrateFn) to transform "+
					"old event payloads to the current schema on load. Register upcasters "+
					"via event.DecorateStore(store, nil, schema.UpcastSourceTransform(...)).",
				pos, finding.ConfidenceLow,
			), nil
		},
	)
}

// f005Satisfied reports whether the project already handles schema migration
// through a sanctioned surface: a schema.NewUpcaster registration, or the
// shipped package-level system.SchemaEvent[T] declaration builder whose
// declarations carry the current version and upcast ops.
func f005Satisfied(ctx *analyzer.AnalysisContext) bool {
	return projectHasCall(ctx, "schema", "NewUpcaster") ||
		projectHasCall(ctx, "system", "SchemaEvent")
}

func f005Message(hasVersioning bool) string {
	if hasVersioning {
		return "Project uses event.WithSchemaVersion but has no schema.NewUpcaster — " +
			"versioned events need upcasters for backward-compatible migration"
	}

	return "Project has evolving event schemas but no schema.NewUpcaster — " +
		"schema migrations on load are not handled"
}

// itoa is a thin wrapper to avoid importing strconv in every rule file.
func itoa(n int) string { return strconvItoa(n) }

// hasSchemaVersionBeyondFirst reports whether any non-test file stamps a
// schema version provably beyond the first through event.WithSchemaVersion: a
// literal other than 1. Stamping the first version is what D013 asks for and
// what cqrs-gen derives by default; until a second version exists there is
// nothing to upcast from.
func hasSchemaVersionBeyondFirst(ctx *analyzer.AnalysisContext) bool {
	for _, gf := range ctx.GoFiles {
		if gf.IsTest {
			continue
		}

		if fileStampsVersionBeyondFirst(gf) {
			return true
		}
	}

	return false
}

func fileStampsVersionBeyondFirst(gf *analyzer.GoFile) bool {
	found := false

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if stampsVersionBeyondFirst(call) {
			found = true
			return false
		}

		return true
	})

	return found
}

func stampsVersionBeyondFirst(call *ast.CallExpr) bool {
	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "WithSchemaVersion" {
		return false
	}

	if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "event" {
		return false
	}

	return !stampsFirstVersion(call)
}

// stampsFirstVersion reports whether the call's only argument provably names
// the first version: the literal 1, bare or wrapped in a conversion such as
// event.SchemaVersion(1). A named constant or any other identifier cannot be
// proven to be beyond the first, so it does not count as an evolution.
func stampsFirstVersion(call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}

	arg := call.Args[0]

	if conversion, ok := arg.(*ast.CallExpr); ok && len(conversion.Args) == 1 {
		arg = conversion.Args[0]
	}

	lit, ok := arg.(*ast.BasicLit)
	if !ok {
		return true
	}

	return lit.Kind == token.INT && lit.Value == "1"
}
