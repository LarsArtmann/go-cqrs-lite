package adoption

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// firstUnboundedTimeAfterPosIn returns the position of the first counted
// time.After call in the given files. The timeout arm of a select,
// case <-time.After(d):, only bounds a concurrent wait, so it is not counted;
// every other use of time.After is.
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

// timeAfterScan records the first counted time.After call as ast.Walk
// descends. Selects are walked clause by clause so the timeout arm of a case
// can be skipped without skipping the rest of the select.
type timeAfterScan struct {
	hit *ast.CallExpr
}

func (w *timeAfterScan) Visit(n ast.Node) ast.Visitor {
	if w.hit != nil {
		return nil
	}

	switch node := n.(type) {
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

func (w *timeAfterScan) walkSelect(node *ast.SelectStmt) {
	for _, stmt := range node.Body.List {
		clause, ok := stmt.(*ast.CommClause)
		if !ok {
			continue
		}

		if !timeoutArm(clause.Comm) {
			w.walk(clause.Comm)
		}

		for _, s := range clause.Body {
			w.walk(s)
		}

		if w.hit != nil {
			return
		}
	}
}

func (w *timeAfterScan) walk(n ast.Node) {
	if n == nil || w.hit != nil {
		return
	}

	ast.Walk(w, n)
}

// timeoutArm reports whether comm is the idiomatic bounded wait,
// case <-time.After(d):. An assigned receive such as
// case v := <-time.After(d): still counts as a hand-rolled timer.
func timeoutArm(comm ast.Stmt) bool {
	exprStmt, ok := comm.(*ast.ExprStmt)
	if !ok {
		return false
	}

	unary, ok := exprStmt.X.(*ast.UnaryExpr)
	if !ok || unary.Op != token.ARROW {
		return false
	}

	return isTimePkgFnCall(unary.X)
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
