package architecture

import (
	"context"
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// E014: No read consistency guard for async projections.
// Detects projects using projectionhost or system that never consult a
// read-freshness surface. Projections catch up in the background, so the read
// model may be stale when the command handler returns: the "I just created
// it but it's not there" bug.
//
// Uses type-aware receiver matching. A guard is a staleness or lag call on a
// projectionhost.Host, the host's Status() read, or system.WorkerStatus()
// (the settle wait a system consumer polls until the workers are idle).
// Falls back to a variable-name heuristic in unit tests without type info.
//
//nolint:ireturn // factory returns public interface
func NewE014Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E014-no-read-your-writes",
		func(_ context.Context) ([]finding.Finding, error) {
			if !e014Applies(ctx) || e014HasGuard(ctx) {
				return nil, nil
			}

			pos, ok := firstFilePos(ctx)
			if !ok {
				return nil, nil
			}

			return singleFinding(
				ctx,
				"E014",
				e014Message,
				e014Suggestion,
				pos,
				finding.SeverityInfo,
				finding.ConfidenceLow,
			), nil
		},
	)
}

const (
	e014Message = "Project uses projectionhost or system but never checks projection staleness " +
		"nor waits for projections to settle: projections catch up asynchronously, " +
		"so the read model may be stale when the command handler returns"

	e014Suggestion = "Make read-after-write explicit: guard read-model reads with " +
		"host.CheckStaleness(maxStaleness) (or host.CheckProjectionStaleness) and answer 503 or " +
		"stale data on ErrProjectionStale, poll system.WorkerStatus() until every worker " +
		"is idle before the first read, or respond from the command's own state instead of " +
		"the read model"
)

const (
	e014HostTypePaths  = "go-cqrs-lite/projectionhost"
	e014SystemTypePath = "go-cqrs-lite/system"
)

var e014HostGuardMethods = []string{
	"CheckStaleness", "CheckProjectionStaleness", "LagDuration", "LagPerProjection", "Status",
}

var e014SystemGuardMethods = []string{"WorkerStatus", "LagDuration", "LagPerProjection"}

var e014FallbackReceiverNames = []string{"sys", "system"}

func e014Applies(ctx *analyzer.AnalysisContext) bool {
	return importsPathSuffix(ctx, e014HostTypePaths) || importsPathSuffix(ctx, e014SystemTypePath)
}

func e014HasGuard(ctx *analyzer.AnalysisContext) bool {
	if e014CallsGuardOn(ctx, e014HostGuardMethods, e014HostTypePaths) {
		return true
	}

	return e014CallsSystemSettle(ctx)
}

func e014CallsGuardOn(
	ctx *analyzer.AnalysisContext,
	methods []string,
	typePath string,
) bool {
	_, found := projectCallsMethodOnType(ctx, methods, []string{typePath})

	return found
}

// e014CallsSystemSettle reports whether any non-test file calls a guard
// method on a system.System. With type info the receiver type decides; the
// name heuristic only runs for AST-only contexts, where system receivers have
// no variable-name rule in receiverTypeMatches.
func e014CallsSystemSettle(ctx *analyzer.AnalysisContext) bool {
	for _, gf := range ctx.GoFiles {
		if gf.IsTest {
			continue
		}

		if e014FileCallsSystemGuard(gf) {
			return true
		}
	}

	return false
}

func e014FileCallsSystemGuard(gf *analyzer.GoFile) bool {
	println("ZZFILE enter path=", gf.Path)
	names := make(map[string]bool, len(e014SystemGuardMethods))
	for _, m := range e014SystemGuardMethods {
		names[m] = true
	}

	found := false

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if _, isCall := n.(*ast.CallExpr); isCall {
			println("ZZWALK call node")
		}
		if found {
			return false
		}

		return e014MarkSystemGuard(gf, n, names, &found)
	})

	return found
}

func e014MarkSystemGuard(
	gf *analyzer.GoFile,
	n ast.Node,
	names map[string]bool,
	found *bool,
) bool {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}

	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	println("ZZMARK visit ok=", ok, " name=", selName(sel), " inNames=", names[selName(sel)])
	if !ok || !names[sel.Sel.Name] {
		return false
	}

	typed := receiverTypeMatches(gf, sel.X, []string{e014SystemTypePath})
	println("ZZMARK typed=", typed)
	if typed || (!hasTypeInfo(gf) && isNamedReceiver(sel.X, e014FallbackReceiverNames)) {
		*found = true
	}

	return *found
}

func selName(sel *ast.SelectorExpr) string {
	if sel == nil {
		return "<nil>"
	}

	return sel.Sel.Name
}

func hasTypeInfo(gf *analyzer.GoFile) bool {
	return gf.Pkg != nil && gf.Pkg.TypesInfo != nil && len(gf.Pkg.TypesInfo.Types) > 0
}

func isNamedReceiver(expr ast.Expr, names []string) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}

	for _, n := range names {
		if ident.Name == n {
			return true
		}
	}

	return false
}

// E015: Watermill EventBus without ordered delivery.
// Detects projects that configure a Watermill EventBus with
// BlockPublishUntilSubscriberAck set to false. This breaks ordered event
// delivery — projections that depend on event ordering (e.g., building a
// sequence of state changes) will receive events out of order, leading to
// inconsistent read models. The library defaults BlockPublishUntilSubscriberAck
// to true, so an explicit false is a deliberate override.
//
//nolint:ireturn // factory returns public interface
func NewE015Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E015-watermill-no-ordered-delivery",
		func(_ context.Context) ([]finding.Finding, error) {
			if !importsPathSuffix(ctx, "go-cqrs-lite/watermill") {
				return nil, nil
			}

			if !findKeyBoolLit(ctx, "BlockPublishUntilSubscriberAck", false) {
				return nil, nil
			}

			pos, ok := firstKeyBoolPos(ctx, "BlockPublishUntilSubscriberAck", false)
			if !ok {
				pos, _ = firstFilePos(ctx)
			}

			return singleFinding(
				ctx,
				"E015",
				"BlockPublishUntilSubscriberAck: false breaks ordered event delivery — "+
					"projections that depend on event ordering will receive events out of order",
				"Remove the explicit false (the library defaults to true) or ensure all "+
					"projections are order-independent before disabling this guarantee",
				pos,
				finding.SeverityWarning,
				finding.ConfidenceHigh,
			), nil
		},
	)
}

// firstKeyBoolPos returns the position of the first composite-literal
// key-value pair where key == keyName and value is a bool matching wantBool.
func firstKeyBoolPos(
	ctx *analyzer.AnalysisContext,
	keyName string,
	wantBool bool,
) (token.Position, bool) {
	for _, gf := range ctx.GoFiles {
		if gf.IsTest {
			continue
		}

		var hit ast.Node

		ast.Inspect(gf.AST, func(n ast.Node) bool {
			if hit != nil {
				return false
			}

			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}

			for _, elt := range cl.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}

				ident, ok := kv.Key.(*ast.Ident)
				if !ok || ident.Name != keyName {
					continue
				}

				bid, ok := kv.Value.(*ast.Ident)
				if !ok {
					continue
				}

				if (wantBool && bid.Name == "true") || (!wantBool && bid.Name == "false") {
					hit = kv
					return false
				}
			}

			return true
		})

		if hit != nil {
			return ctx.Fset.Position(hit.Pos()), true
		}
	}

	return token.Position{}, false
}
