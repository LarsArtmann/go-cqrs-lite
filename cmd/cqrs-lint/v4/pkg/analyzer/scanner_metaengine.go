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
// An unnamed result type (a map, a slice, a pointer, a basic type) is
// registered too: the entry is named after the identifier the call is
// assigned to (a var spec or single-name assignment) or, when the call names
// no identifier, by its collection like every other declaration, so such a
// declaration's fold arms reach the coeffect rules.
//
// The generic instantiation's Fun is an *ast.IndexListExpr, which the
// SelectorExpr-based call scanner cannot see — hence this dedicated walk.
func scanMetaengineQueryDecl(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	scanMetaengineAutoCRUD(ctx, gf, call) // same walk: the AutoCRUD constructors are call-shaped too

	idxList, ok := metaengineQueryInstantiation(gf, call)
	if !ok {
		return
	}

	// An unnamed result type ("" here) is still a declaration: its fold
	// arms handle events, so it registers instead of being dropped.
	resultType := typeNameFromGenericArg(idxList.Indices[1])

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
	if resultType == "" {
		info.declName = queryDeclAssignedName(gf, call)
	}
	info.applyPushdownOptions(call.Args)
	scanMetaengineFoldArms(gf, call, &info)

	ctx.Registry.MetaengineQueries = append(ctx.Registry.MetaengineQueries, info)
}

// queryDeclAssignedName returns the identifier the Query call is assigned to
// when the call is exactly one right side of a var spec or a single-name
// assignment (RetryCount = metaengine.Query[...]()), and "" otherwise: a
// return, a plain call argument, a blank or multi-name target. Recorded only
// for an unnamed result type, whose projection entry is then named after it.
func queryDeclAssignedName(gf *GoFile, call *ast.CallExpr) string {
	if gf.AST == nil {
		return ""
	}

	var name string

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ValueSpec:
			if i := exactValueIndex(node.Values, call); i >= 0 {
				name = specTargetName(node.Names, i)
			}
		case *ast.AssignStmt:
			if node.Tok == token.ASSIGN || node.Tok == token.DEFINE {
				if i := exactValueIndex(node.Rhs, call); i >= 0 {
					name = exprTargetName(node.Lhs, i)
				}
			}
		}

		return name == ""
	})

	return name
}

// exactValueIndex returns the index of the right-side expression that is
// exactly call, or -1 when the call is no value of the spec or assignment.
func exactValueIndex(values []ast.Expr, call *ast.CallExpr) int {
	for i, value := range values {
		if value == ast.Expr(call) {
			return i
		}
	}

	return -1
}

// specTargetName names the i-th var spec name when it is one plain,
// non-blank identifier; anything else names nothing usable.
func specTargetName(names []*ast.Ident, i int) string {
	if i >= len(names) || names[i].Name == "_" {
		return ""
	}

	return names[i].Name
}

// exprTargetName names the i-th assignment target when it is one plain,
// non-blank identifier; anything else names nothing usable.
func exprTargetName(lhs []ast.Expr, i int) string {
	if i >= len(lhs) {
		return ""
	}

	id, ok := lhs[i].(*ast.Ident)
	if !ok || id.Name == "_" {
		return ""
	}

	return id.Name
}

// projectionName returns the name the declaration's projection entry carries:
// the assigned identifier when the result type is unnamed (no result-type
// name exists), the collection like every other declaration otherwise.
func (query *QueryDeclInfo) projectionName() string {
	if query.ResultType == "" && query.declName != "" {
		return query.declName
	}

	return query.Collection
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
