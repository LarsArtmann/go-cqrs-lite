package adoption

import (
	"context"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// findQualifierFragment matches the system module (any major version) in
// qualifier resolution, mirroring the P016 matcher for system.Find.
const findQualifierFragment = "go-cqrs-lite/system"

// findOptionArgStart is the first Find argument index that carries options:
// Find[R](ctx, sys, name, opts...).
const findOptionArgStart = 3

// F031 detects uncapped projection reads: a metaengine reader Scan without
// WithLimit, or a system.Find without Limit/Unlimited/Exact. Without an
// explicit bound the read silently truncates at 100 rows: a correctness
// hazard, not a performance one (consumers reading page 101 never know rows
// are missing; see G-T14). The nudge coaches the sanctioned paths: an
// explicit limit per read (metaengine.WithLimit / system.Limit), WithLimit(0)
// or system.Unlimited for intentionally unbounded reads, system.Exact to
// turn a truncation into an error, or the operator's store-wide
// WithDefaultLimit ceiling.
//
// Fires only when the project imports metaengine (HasMetaengine). Skipped
// entirely when the project sets metaengine.WithDefaultLimit: the operator
// has already bounded the store.
//
//nolint:ireturn // factory returns public interface
func NewF031Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F031-scan-without-limit",
		func(_ context.Context) ([]finding.Finding, error) {
			var out []finding.Finding

			for _, sc := range coachingScopes(ctx) {
				out = append(out, f031ScopeFinding(ctx, sc)...)
			}

			return out, nil
		},
	)
}

// f031ScopeFinding builds the F031 finding for one module scope, or nil:
// the metaengine gate, the operator-ceiling suppression, then the first
// uncapped read in the scope's non-test files.
func f031ScopeFinding(ctx *analyzer.AnalysisContext, sc moduleScope) []finding.Finding {
	if !importsPathIn(sc.files, "go-cqrs-lite/metaengine") &&
		!sc.profile.HasMetaengine {
		return nil
	}

	if hasCallIn(sc.files, "metaengine", "WithDefaultLimit") {
		return nil
	}

	pos, ok := firstScanWithoutLimitPosIn(ctx.Fset, sc.files)
	if !ok {
		return nil
	}

	return singleWarningFinding(
		ctx,
		"F031",
		f031Message,
		f031Suggestion,
		pos, finding.ConfidenceLow,
	)
}

// f031Message names both uncapped-read shapes the rule coaches.
const f031Message = "Uncapped read (a metaengine Scan without WithLimit or a " +
	"system.Find without Limit/Unlimited/Exact) silently truncates at 100 " +
	"rows; larger collections return wrong (partial) results"

// f031Suggestion offers the explicit-bound fixes for both read shapes.
const f031Suggestion = "Pass metaengine.WithLimit(n) with the page size you want " +
	"(WithLimit(0) for intentionally unbounded), or system.Limit(n) on a " +
	"system.Find; make the full read explicit with system.Unlimited when the " +
	"whole collection is really wanted (or system.Exact to turn truncation " +
	"into an error), or set the store-wide operator ceiling " +
	"metaengine.WithDefaultLimit(n) at Plan time"

// firstScanWithoutLimitPosIn returns the position of the first non-test call
// that coaches an uncapped read: a metaengine reader Scan whose arguments
// carry no WithLimit option, or a system.Find instantiation whose options
// carry no Limit, Unlimited or Exact. Only the FIRST hit per module scope is
// reported. The Scan receiver's static type is consulted when type info is
// available: only metaengine readers (*TypedReader and friends) are coached,
// so bufio.Scanner and database/sql rows.Scan loops must not fire
// (nsfw-classifier feedback, 2026-10-03); unresolvable receivers keep the
// legacy syntactic behavior.
func firstScanWithoutLimitPosIn(
	fset *token.FileSet,
	files []*analyzer.GoFile,
) (token.Position, bool) {
	for _, gf := range files {
		if gf.IsTest {
			continue
		}

		if hit := firstUncappedReadCall(gf); hit != nil {
			return fset.Position(hit.Pos()), true
		}
	}

	return token.Position{}, false
}

// firstUncappedReadCall returns the first call in gf matching either
// uncapped-read shape, or nil when the file is clean.
func firstUncappedReadCall(gf *analyzer.GoFile) ast.Node {
	var hit ast.Node

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if hit != nil {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok || !isUncappedReadCall(gf, call) {
			return true
		}

		hit = call

		return false
	})

	return hit
}

// isUncappedReadCall reports whether call matches either shape the rule
// coaches: the metaengine Scan path or the system.Find path.
func isUncappedReadCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	return scanIsUncapped(gf, call) || findIsUncapped(gf, call)
}

// scanIsUncapped reports whether call is a metaengine reader Scan that
// passes no WithLimit option (the rule's original shape, kept byte-identical).
func scanIsUncapped(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "Scan" {
		return false
	}

	if !scanReceiverIsMetaengine(gf, sel) {
		return false
	}

	return !slices.ContainsFunc(call.Args, callsWithLimit)
}

// findIsUncapped reports whether call instantiates the system package's
// Find (an IndexExpr for one type argument, an IndexListExpr for several)
// with no bounding option among the arguments after ctx, sys and name. A
// spread argument leaves the option set unknown, so it never fires; a plain
// (non-generic) Find call never matches either.
func findIsUncapped(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	switch call.Fun.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
	default:
		return false
	}

	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "Find" ||
		!analyzer.IsQualifierFor(gf, sel, findQualifierFragment) {
		return false
	}

	if call.Ellipsis != token.NoPos {
		return false
	}

	return !findOptionsBound(call.Args)
}

// findOptionsBound reports whether the Find arguments after ctx, sys and
// name pin the read: any Limit, Unlimited or Exact call bounds it, and an
// Ellipsis argument makes the option set unknown (treated as bounded so the
// rule stays silent).
func findOptionsBound(args []ast.Expr) bool {
	for _, arg := range args[findOptionArgStart:] {
		if _, spread := arg.(*ast.Ellipsis); spread {
			return true
		}

		if boundsFindRead(arg) {
			return true
		}
	}

	return false
}

// boundsFindRead reports whether expr is a direct call to one of the
// bounding Find options (Limit, Unlimited or Exact).
func boundsFindRead(expr ast.Expr) bool {
	opt, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}

	sel, ok := analyzer.SelectorFromExpr(opt.Fun)
	if !ok {
		return false
	}

	switch sel.Sel.Name {
	case "Limit", "Unlimited", "Exact":
		return true
	}

	return false
}

// scanReceiverIsMetaengine reports whether the Scan receiver resolves to a
// metaengine type. Unresolvable receivers (no type info for the expression)
// are conservatively treated as metaengine candidates to preserve the rule's
// legacy syntactic coverage.
func scanReceiverIsMetaengine(gf *analyzer.GoFile, sel *ast.SelectorExpr) bool {
	if gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return true
	}

	recvType := gf.Pkg.TypesInfo.TypeOf(sel.X)
	if recvType == nil {
		return true
	}

	// Type strings render full import paths
	// (github.com/larsartmann/go-cqrs-lite/metaengine/v5.TypedReader[...]);
	// match the module path segment, which stdlib types (bufio.Scanner,
	// database/sql rows) never contain.
	return strings.Contains(recvType.String(), "cqrs-lite/metaengine")
}

// callsWithLimit reports whether the expression references a WithLimit
// identifier (metaengine.WithLimit or a locally aliased option value).
func callsWithLimit(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		switch e := n.(type) {
		case *ast.SelectorExpr:
			if strings.Contains(e.Sel.Name, "WithLimit") {
				found = true

				return false
			}
		case *ast.Ident:
			if strings.Contains(e.Name, "WithLimit") {
				found = true

				return false
			}
		}

		return true
	})

	return found
}
