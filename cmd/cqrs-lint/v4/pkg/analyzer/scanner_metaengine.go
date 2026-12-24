package analyzer

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

// scanMetaengineQueryDecl records metaengine.Query[Q,R](collection, opts...)
// declarations: the R type name, the Volume literal, whether declarative
// pushdown options (FilterOnField/SortOnField) are present, and the fold
// arms (see scanMetaengineFoldArms). The utilization rules (F022/F023) coach
// Go-side sort/filter call sites over a registered R type whose declaration
// lacks them (nsfw-classifier feedback, 2026-10-03); the arms feed the
// coeffect rules through Registry.MetaengineProjections. The collection is
// also kept as a pushdown key, so a read of its constant's value is matched
// to the declaration (CQRSRegistry.HasAppliedPushdownRead).
//
// The generic instantiation's Fun is an *ast.IndexListExpr, which the
// SelectorExpr-based call scanner cannot see — hence this dedicated walk.
func scanMetaengineQueryDecl(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	scanMetaengineAutoCRUD(ctx, gf, call) // same walk: the AutoCRUD constructors are call-shaped too

	idxList, ok := metaengineQueryInstantiation(gf, call)
	if !ok {
		return
	}

	resultType := typeNameFromGenericArg(idxList.Indices[1])
	if resultType == "" {
		return
	}

	pos := ctx.Fset.Position(call.Pos())
	info := QueryDeclInfo{
		ResultType: resultType,
		File:       gf.Path,
		Line:       pos.Line,
		pkgPath:    filePackagePath(gf),
		pos:        pos,
	}

	info.Collection = queryCollectionName(call.Args)
	info.collectionKey = declarationCollectionKey(gf, call.Args)
	info.applyPushdownOptions(call.Args)
	scanMetaengineFoldArms(gf, call, &info)

	ctx.Registry.MetaengineQueries = append(ctx.Registry.MetaengineQueries, info)
}

// metaengineQueryInstantiation returns the two-type generic instantiation
// of a metaengine.Query call, or ok=false for any other call.
func metaengineQueryInstantiation(gf *GoFile, call *ast.CallExpr) (*ast.IndexListExpr, bool) {
	idxList, ok := call.Fun.(*ast.IndexListExpr)
	if !ok || len(idxList.Indices) != 2 {
		return nil, false
	}

	sel, ok := SelectorFromExpr(idxList.X)
	if !ok || sel.Sel.Name != "Query" {
		return nil, false
	}

	if !IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
		return nil, false
	}

	return idxList, true
}

// filePackagePath returns the file's package path, "" when it is unknown.
func filePackagePath(gf *GoFile) string {
	if gf.Pkg == nil {
		return ""
	}

	return gf.Pkg.PkgPath
}

// queryCollectionName returns the declaration's collection: the first
// argument as a string literal or as a bare/qualified identifier name.
func queryCollectionName(args []ast.Expr) string {
	if len(args) == 0 {
		return ""
	}

	if lit := StringLit(args[0]); lit != "" {
		return lit
	}

	return ExprIdentName(args[0])
}

// applyPushdownOptions records the declarative pushdown options among the
// declaration's arguments.
func (info *QueryDeclInfo) applyPushdownOptions(args []ast.Expr) {
	for _, arg := range args {
		opt, ok := arg.(*ast.CallExpr)
		if !ok || len(opt.Args) == 0 {
			continue
		}

		switch optionName(opt) {
		case "Volume":
			if n, ok := intLiteral(opt.Args[0]); ok {
				info.Volume = n
				info.HasVolume = true
			}
		case "FilterOnField":
			info.HasFilterOnField = true
		case "SortOnField":
			info.HasSortOnField = true
		}
	}
}

// optionName renders a Query option call's function name, unwrapping generic
// instantiation (FilterOnField[itemView](...) → "FilterOnField").
func optionName(call *ast.CallExpr) string {
	fun := call.Fun

	if idx, ok := fun.(*ast.IndexExpr); ok {
		fun = idx.X
	} else if idxList, ok := fun.(*ast.IndexListExpr); ok {
		fun = idxList.X
	}

	sel, ok := SelectorFromExpr(fun)
	if !ok {
		return ""
	}

	return sel.Sel.Name
}

// intLiteral parses a decimal integer literal expression, accepting Go's
// underscore digit separators (100_000). Non-literal expressions (constants,
// variables) are reported as absent — an unresolvable volume must not gate
// coaching on.
func intLiteral(expr ast.Expr) (int, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}

	value := strings.ReplaceAll(lit.Value, "_", "")

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}

	return n, true
}
