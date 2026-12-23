package correctness

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// c046DurableNames are the call-name fragments of a durable replay guard.
// A function that reaches one of them claims the key in the store, so its
// map is only a cache in front of it.
var c046DurableNames = []string{ //nolint:gochecknoglobals // read-only vocabulary
	"DedupCheckAndRecord", "CheckAndRecord", "Record", "Seen", "Idempotent", "Idempotency", "Dedup",
}

// c046Callee is a call site's callee: its name and whether it is a member.
type c046Callee struct {
	name   string
	member bool
}

// key returns the callee's name in the package function index: a method is
// keyed with a leading dot, apart from same-named plain functions.
func (c c046Callee) key() string {
	if c.member {
		return "." + c.name
	}

	return c.name
}

// c046HasDurableGuard reports whether the request path reaches a durable
// claim: a call named after one of c046DurableNames, in its own body or in
// a same-package function it calls directly by name.
func c046HasDurableGuard(index map[string][]*ast.FuncDecl, unit c046Unit) bool {
	durable, callees := c046UnitCallees(unit.body)
	if durable {
		return true
	}

	return slices.ContainsFunc(callees, func(callee c046Callee) bool {
		return slices.ContainsFunc(index[callee.key()], func(fn *ast.FuncDecl) bool {
			reached, _ := c046UnitCallees(fn.Body)

			return reached
		})
	})
}

// c046UnitCallees returns the callees of one function body, closures
// included, and whether one of them is itself a durable guard.
func c046UnitCallees(body *ast.BlockStmt) (bool, []c046Callee) {
	var callees []c046Callee

	durable := false

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		name, ok := c046CalleeName(call)
		if !ok {
			return true
		}

		if c046IsDurableName(name) {
			durable = true

			return false
		}

		_, member := analyzer.SelectorFromExpr(call.Fun)
		callees = append(callees, c046Callee{name: name, member: member})

		return true
	})

	return durable, callees
}

// c046CalleeName returns the called function's name: the member of a
// selector (s.sys.DedupCheckAndRecord), or a bare identifier.
func c046CalleeName(call *ast.CallExpr) (string, bool) {
	if sel, ok := analyzer.SelectorFromExpr(call.Fun); ok {
		return sel.Sel.Name, true
	}

	ident, ok := call.Fun.(*ast.Ident)
	if !ok {
		return "", false
	}

	return ident.Name, true
}

// c046IsDurableName reports whether a callee name is or contains one of the
// durable-guard names.
func c046IsDurableName(name string) bool {
	return slices.ContainsFunc(c046DurableNames, func(fragment string) bool {
		return strings.Contains(name, fragment)
	})
}

// c046PackageFuncs indexes the function declarations with a body of gf's
// package, once per file: a plain function by name, a method by ".name".
func c046PackageFuncs(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) map[string][]*ast.FuncDecl {
	index := map[string][]*ast.FuncDecl{}

	for _, file := range ctx.GoFiles {
		if file.IsTest || file.AST == nil || !c046SamePackage(gf, file) {
			continue
		}

		index = c046IndexFile(index, file)
	}

	return index
}

// c046IndexFile adds the function declarations of one file to the index.
func c046IndexFile(index map[string][]*ast.FuncDecl, file *analyzer.GoFile) map[string][]*ast.FuncDecl {
	for _, decl := range file.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		key := fn.Name.Name
		if fn.Recv != nil {
			key = "." + key
		}

		index[key] = append(index[key], fn)
	}

	return index
}

// c046SamePackage reports whether both files belong to one package.
func c046SamePackage(a, b *analyzer.GoFile) bool {
	if a.Pkg == b.Pkg {
		return true
	}

	return a.Pkg != nil && b.Pkg != nil && a.Pkg.PkgPath != "" && a.Pkg.PkgPath == b.Pkg.PkgPath
}
