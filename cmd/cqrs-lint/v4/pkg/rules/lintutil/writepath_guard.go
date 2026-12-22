package lintutil

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// refusalNameFragments are substrings (matched case-insensitively) of the
// names of functions that answer a request with a refusal.
var refusalNameFragments = []string{ //nolint:gochecknoglobals // read-only vocabulary
	"fail", "writeerror", "responderror", "respond",
}

// refusalNamePrefixes mark helper functions that refuse a request outright.
var refusalNamePrefixes = []string{"fail", "reject", "refuse"} //nolint:gochecknoglobals // read-only vocabulary

// errorFamilyRefusals are the go-error-family constructors that express a
// refusal to the requester.
var errorFamilyRefusals = []string{"NewConflict", "NewRejection"} //nolint:gochecknoglobals // read-only vocabulary

// isGuardIf reports whether an if statement makes a function-level decision:
// exactly one of its branches exits the function while the other continues.
func isGuardIf(ifStmt *ast.IfStmt) bool {
	thenExits := stmtExits(ifStmt.Body)
	elseExits := ifStmt.Else != nil && stmtExits(ifStmt.Else)

	return thenExits != elseExits
}

// stmtExits reports whether executing st always leaves the function: a
// return, a panic call, or a construct whose every path does the same.
func stmtExits(st ast.Stmt) bool {
	switch s := st.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		return isPanicCall(s.X)
	case *ast.BlockStmt:
		return len(s.List) > 0 && stmtExits(s.List[len(s.List)-1])
	case *ast.LabeledStmt:
		return stmtExits(s.Stmt)
	case *ast.IfStmt:
		return stmtExits(s.Body) && s.Else != nil && stmtExits(s.Else)
	case *ast.ForStmt:
		return s.Cond == nil && !hasBreak(s.Body)
	case *ast.SelectStmt:
		return len(s.Body.List) == 0
	}

	return false
}

// isPanicCall reports whether expr is a call to the panic builtin.
func isPanicCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}

	ident, isIdent := call.Fun.(*ast.Ident)

	return isIdent && ident.Name == "panic"
}

// hasBreak reports whether the statement contains a break that would leave
// the enclosing for statement.
func hasBreak(body ast.Node) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if branch, ok := n.(*ast.BranchStmt); ok && branch.Tok == token.BREAK && branch.Label == nil {
			found = true
		}

		return !found
	})

	return found
}

// listRefuses reports whether the statement list answers with a refusal
// call that is followed by an exit of the function: either the call's own
// statement exits, or the list ends in an exit. Nested branches are judged
// against their own end.
func (w *bodyWalk) listRefuses(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}

	tailExits := stmtExits(list[len(list)-1])

	for _, st := range list {
		if (tailExits || stmtExits(st)) && w.stmtRefusalCall(st) {
			return true
		}

		if slices.ContainsFunc(nestedLists(st), w.listRefuses) {
			return true
		}
	}

	return false
}

// stmtRefusalCall reports whether st contains a refusal call outside the
// statement bodies nested in it (those are judged by listRefuses, against
// their own exit). Closures are not looked into.
func (w *bodyWalk) stmtRefusalCall(st ast.Stmt) bool {
	found := false

	ast.Inspect(st, func(n ast.Node) bool {
		if found {
			return false
		}

		if n != st && isNestedBody(n) {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if ok && isRefusalCall(w.gf, call) {
			found = true

			return false
		}

		return true
	})

	return found
}

// nestedLists returns the statement lists nested directly in st.
func nestedLists(st ast.Stmt) [][]ast.Stmt {
	switch s := st.(type) {
	case *ast.BlockStmt:
		return [][]ast.Stmt{s.List}
	case *ast.LabeledStmt:
		return [][]ast.Stmt{{s.Stmt}}
	case *ast.IfStmt:
		return ifBranchLists(s)
	case *ast.ForStmt:
		return [][]ast.Stmt{s.Body.List}
	case *ast.RangeStmt:
		return [][]ast.Stmt{s.Body.List}
	case *ast.SwitchStmt:
		return clauseLists(s.Body)
	case *ast.TypeSwitchStmt:
		return clauseLists(s.Body)
	case *ast.SelectStmt:
		return clauseLists(s.Body)
	}

	return nil
}

// ifBranchLists returns the then list and the else branch of an if.
func ifBranchLists(ifStmt *ast.IfStmt) [][]ast.Stmt {
	lists := [][]ast.Stmt{ifStmt.Body.List}
	if ifStmt.Else == nil {
		return lists
	}

	if block, ok := ifStmt.Else.(*ast.BlockStmt); ok {
		return append(lists, block.List)
	}

	return append(lists, []ast.Stmt{ifStmt.Else})
}

// clauseLists returns the statement lists of the case clauses of a switch
// or select body.
func clauseLists(body *ast.BlockStmt) [][]ast.Stmt {
	var lists [][]ast.Stmt

	for _, st := range body.List {
		switch clause := st.(type) {
		case *ast.CaseClause:
			lists = append(lists, clause.Body)
		case *ast.CommClause:
			lists = append(lists, clause.Body)
		}
	}

	return lists
}

// isNestedBody reports whether n opens a statement body or closure whose
// statements are judged on their own.
func isNestedBody(n ast.Node) bool {
	switch n.(type) {
	case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
		*ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit, *ast.CaseClause, *ast.CommClause:
		return true
	}

	return false
}

// isRefusalCall reports whether call answers the requester with a refusal:
// a function whose name contains fail, writeError, respondError or respond,
// a helper whose name starts with fail, reject or refuse, http.Error, or a
// go-error-family NewConflict or NewRejection.
func isRefusalCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	name, sel, ok := callCallee(call)
	if !ok {
		return false
	}

	lower := strings.ToLower(name)
	if hasAnySubstring(lower, refusalNameFragments) || hasAnyPrefix(lower, refusalNamePrefixes) {
		return true
	}

	if sel == nil {
		return false
	}

	qualifier, isIdent := sel.X.(*ast.Ident)
	if !isIdent {
		return false
	}

	switch {
	case slices.Contains(errorFamilyRefusals, name):
		return QualifierTargetsModule(gf, qualifier, errorFamilyPath)
	case name == "Error":
		return QualifierTargetsModule(gf, qualifier, "net/http")
	}

	return false
}

// hasAnySubstring reports whether s contains any of the fragments.
func hasAnySubstring(s string, fragments []string) bool {
	return slices.ContainsFunc(fragments, func(fragment string) bool { return strings.Contains(s, fragment) })
}

// hasAnyPrefix reports whether s starts with any of the prefixes.
func hasAnyPrefix(s string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(s, prefix) })
}
