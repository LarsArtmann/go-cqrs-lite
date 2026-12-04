package adoption

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

func firstUnboundedTimeAfterPosIn(
	fset *token.FileSet,
	files []*analyzer.GoFile,
) (token.Position, bool) {
	for _, gf := range files {
		if gf.IsTest {
			continue
		}

		w := &timeAfterScan{}
		ast.Walk(w, gf.AST)

		if w.hit != nil {
			return fset.Position(w.hit.Pos()), true
		}
	}

	return token.Position{}, false
}

type timeAfterScan struct {
	inFor bool
	hit   *ast.CallExpr
}

func (w *timeAfterScan) Visit(n ast.Node) ast.Visitor {
	if w.hit != nil {
		return nil
	}

	switch node := n.(type) {
	case *ast.FuncLit:
		w.walk(node.Body, false)
		return nil
	case *ast.ForStmt:
		w.walkFor(node)
		return nil
	case *ast.RangeStmt:
		w.walk(node.X, false)
		w.walk(node.Body, true)
		return nil
	case *ast.SelectStmt:
		w.walkSelect(node)
		return nil
	case *ast.CallExpr:
		if isTimePkgFn(node, "After") {
			w.hit = node
		}
	}

	return w
}

func (w *timeAfterScan) walk(n ast.Node, inFor bool) {
	if n == nil || w.hit != nil {
		return
	}

	sub := &timeAfterScan{inFor: inFor}
	ast.Walk(sub, n)
	w.hit = sub.hit
}

func (w *timeAfterScan) walkFor(node *ast.ForStmt) {
	for _, part := range []ast.Node{node.Init, node.Cond, node.Post} {
		w.walk(part, false)
	}

	w.walk(node.Body, true)
}

func (w *timeAfterScan) walkSelect(node *ast.SelectStmt) {
	for _, stmt := range node.Body.List {
		clause, ok := stmt.(*ast.CommClause)
		if !ok {
			continue
		}

		w.walkClause(clause)

		if w.hit != nil {
			return
		}
	}
}

func (w *timeAfterScan) walkClause(clause *ast.CommClause) {
	if !w.timeoutArm(clause.Comm) {
		w.walk(clause.Comm, false)
	}

	for _, stmt := range clause.Body {
		w.walk(stmt, w.inFor)
	}
}

func (w *timeAfterScan) timeoutArm(comm ast.Stmt) bool {
	if !w.inFor {
		return false
	}

	unary, ok := commExpr(comm).(*ast.UnaryExpr)

	return ok && unary.Op == token.ARROW && isTimePkgFnCall(unary.X)
}

func commExpr(comm ast.Stmt) ast.Expr {
	switch s := comm.(type) {
	case *ast.ExprStmt:
		return s.X
	case *ast.AssignStmt:
		if len(s.Rhs) == 1 {
			return s.Rhs[0]
		}
	}

	return nil
}

func isTimePkgFn(call *ast.CallExpr, fnName string) bool {
	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok {
		return false
	}

	pkg, ok := sel.X.(*ast.Ident)

	return ok && pkg.Name == "time" && sel.Sel.Name == fnName
}

func isTimePkgFnCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)

	return ok && isTimePkgFn(call, "After")
}
