package correctness

import (
	"go/ast"
	"go/constant"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// c046ErrorStatusMin is the first HTTP status that refuses a request.
const c046ErrorStatusMin = 400

// c046RefusesIn reports whether node holds a return, a refusal call, or an
// error-status assignment. Closures are skipped: their return does not
// leave the request path.
func c046RefusesIn(gf *analyzer.GoFile, node ast.Node) bool {
	if node == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		switch t := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.CallExpr:
			found = c046IsRefusalCall(gf, t)
		case *ast.AssignStmt:
			found = c046AssignsErrorStatus(gf, t)
		}

		return !found
	})

	return found
}

// c046IsRefusalCall reports whether the call answers the request with a
// refusal: a fail/reject/refuse helper or one whose name ends in error
// (http.Error, failForm, writeError), or WriteHeader carrying, or not
// ruling out, an error status.
func c046IsRefusalCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	name, ok := c046CalleeName(call)
	if !ok {
		return false
	}

	lower := strings.ToLower(name)
	if strings.Contains(lower, "fail") || strings.Contains(lower, "reject") ||
		strings.Contains(lower, "refuse") || strings.HasSuffix(lower, "error") {
		return true
	}

	return lower == "writeheader" && c046WritesErrorStatus(gf, call)
}

// c046WritesErrorStatus reports whether a WriteHeader call carries an error
// status, or a status the rule cannot rule out as one.
func c046WritesErrorStatus(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return true
	}

	status, known := c046ConstInt(gf, call.Args[0])

	return !known || status >= c046ErrorStatusMin
}

// c046AssignsErrorStatus reports whether the assignment stores an error
// status (status = http.StatusConflict): the refusal the request path
// plays once the branch is done.
func c046AssignsErrorStatus(gf *analyzer.GoFile, assign *ast.AssignStmt) bool {
	return slices.ContainsFunc(assign.Rhs, func(rhs ast.Expr) bool {
		status, known := c046ConstInt(gf, rhs)

		return known && status >= c046ErrorStatusMin
	})
}

// c046ConstInt returns the constant integer value of expr: a literal, or a
// constant expression the type checker evaluated (http.StatusConflict).
func c046ConstInt(gf *analyzer.GoFile, expr ast.Expr) (int, bool) {
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.INT {
		value, err := strconv.Atoi(lit.Value)

		return value, err == nil
	}

	tv, ok := gf.Pkg.TypesInfo.Types[expr]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}

	value, exact := constant.Int64Val(tv.Value)

	return int(value), exact
}
