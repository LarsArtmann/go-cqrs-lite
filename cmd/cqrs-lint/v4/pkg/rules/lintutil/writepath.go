package lintutil

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// ReadUseKind classifies how a projection read's result is consumed.
type ReadUseKind int

// The ways in which a write path consumes the result of a projection read.
const (
	ReadUseOther    ReadUseKind = iota // result reaches neither a guard nor a command literal
	ReadUseGuard                       // the result selects between refusing and continuing
	ReadUseCmdField                    // a field of the result is copied into a command literal
)

// ReadUse is one consumption of a projection read's result. A read used in
// several ways carries several values, in source order.
type ReadUse struct {
	Kind ReadUseKind
	Pos  token.Pos // the consuming construct: the if statement, or the use itself
}

// DispatchSite is one place where a write path hands a command to the system.
type DispatchSite struct {
	Callee string    // called function's name: "Dispatch", or the wrapper's name
	Pos    token.Pos // position of the call
	Direct bool      // false when reached through a wrapper
	InLoop bool      // inside a for statement
}

// ReadSite is one place where a write path consults a projection.
type ReadSite struct {
	Callee   string // called read API or accessor, by name
	Pos      token.Pos
	Uses     []ReadUse // how the result is consumed, in source order
	FindArgs FindArgs  // options of a direct system.Find call
}

// FindArgs records the options of a system.Find call (absent options are zero).
type FindArgs struct {
	OrderBy, Limit, Unlimited, Exact, Where bool
}

// WritePath is the picture of one function: where it dispatches commands,
// where it reads projections, and how each read's result is used.
type WritePath struct {
	Name       string         // function name ("" for a function literal)
	IsHandler  bool           // has a parameter of type *http.Request or http.ResponseWriter
	Body       *ast.BlockStmt // the function's body; nil for a declaration without one
	Dispatches []DispatchSite // in source order
	Reads      []ReadSite     // in source order
	Pos        token.Pos      // position of the function
}

// AnalyzeWritePaths returns the write paths of one non-test file: one entry
// per top-level function declaration with a body, and per top-level function
// literal, that has at least one dispatch site or read site, in source order.
// Test files and nil arguments yield nil.
//
// Read accessors and dispatch wrappers are functions identified by qualified
// identity (declaring package, receiver type, name), and a call site names
// its callee through the type checker; a function that merely shares the
// name elsewhere is never mistaken for it. Without type information the
// bare name is the last resort, never for a dispatch surface or a
// constructor. A Dispatch, DispatchTyped or ExecuteCommand on a query
// dispatcher runs a query: it is neither a dispatch site nor a wrapper, nor
// a projection read. Dispatch wrappers are resolved per package and read
// accessors per module; both sets are computed once per AnalysisContext and
// shared between calls, so detectors that ask for the same file pay for
// them once. The function is safe for concurrent detectors.
func AnalyzeWritePaths(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) []WritePath {
	if ctx == nil || gf == nil || gf.IsTest || gf.AST == nil {
		return nil
	}

	index := contextIndex(ctx)
	resolver := &writePathResolver{
		gf:        gf,
		wrappers:  index.wrapperSet(ctx, gf),
		accessors: index.accessorSet(ctx),
	}

	var paths []WritePath

	for _, unit := range fileFuncUnits(gf.AST) {
		path := resolver.analyzeFunc(unit)

		if len(path.Dispatches) > 0 || len(path.Reads) > 0 {
			paths = append(paths, path)
		}
	}

	return paths
}

// funcUnit is one analyzed function: a declaration or a top-level literal.
type funcUnit struct {
	name   string // "" for a function literal
	params *ast.FieldList
	body   *ast.BlockStmt
	pos    token.Pos
}

// fileFuncUnits returns the functions of file that are analyzed on their
// own: every function declaration with a body and every function literal
// declared at package level, in source order. Closures nested inside those
// functions are not separate units.
func fileFuncUnits(file *ast.File) []funcUnit {
	units := make([]funcUnit, 0, len(file.Decls))

	for _, decl := range file.Decls {
		units = append(units, declFuncUnits(decl)...)
	}

	slices.SortStableFunc(units, func(a, b funcUnit) int { return cmp.Compare(a.pos, b.pos) })

	return units
}

// declFuncUnits returns the analyzed functions of one top-level declaration.
func declFuncUnits(decl ast.Decl) []funcUnit {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Body == nil {
			return nil
		}

		return []funcUnit{{name: d.Name.Name, params: d.Type.Params, body: d.Body, pos: d.Pos()}}
	case *ast.GenDecl:
		return literalFuncUnits(d)
	}

	return nil
}

// literalFuncUnits returns the function literals of a package-level var or
// type declaration. A literal nested inside another literal belongs to that
// outer literal and is not listed on its own.
func literalFuncUnits(decl *ast.GenDecl) []funcUnit {
	var units []funcUnit

	ast.Inspect(decl, func(n ast.Node) bool {
		lit, ok := n.(*ast.FuncLit)
		if !ok {
			return true
		}

		units = append(units, funcUnit{params: lit.Type.Params, body: lit.Body, pos: lit.Pos()})

		return false
	})

	return units
}

// isHTTPHandlerParams reports whether any parameter has type *http.Request
// or http.ResponseWriter.
func isHTTPHandlerParams(gf *analyzer.GoFile, params *ast.FieldList) bool {
	if params == nil {
		return false
	}

	for _, field := range params.List {
		if isHTTPDeliveryType(gf, field.Type) {
			return true
		}
	}

	return false
}

// isHTTPDeliveryType reports whether a parameter type is *http.Request or
// http.ResponseWriter. Selectors are matched syntactically (a selector named
// Request or ResponseWriter, behind a star or not); a bare named type only
// counts when its name ends in Request and the type checker cannot resolve
// it to a type outside net/http.
func isHTTPDeliveryType(gf *analyzer.GoFile, expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return isHTTPDeliveryType(gf, t.X)
	case *ast.Ellipsis:
		return isHTTPDeliveryType(gf, t.Elt)
	case *ast.ParenExpr:
		return isHTTPDeliveryType(gf, t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name == "Request" || t.Sel.Name == "ResponseWriter"
	case *ast.Ident:
		return isHTTPNamedType(gf, t)
	}

	return false
}

// isHTTPNamedType reports whether ident denotes net/http's Request or
// ResponseWriter. A name the type checker cannot place keeps the syntactic
// answer (unresolved names are trusted); a resolved name must be net/http's.
func isHTTPNamedType(gf *analyzer.GoFile, ident *ast.Ident) bool {
	if ident.Name != "ResponseWriter" && !strings.HasSuffix(ident.Name, "Request") {
		return false
	}

	if gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return true
	}

	obj, ok := gf.Pkg.TypesInfo.Uses[ident].(*types.TypeName)
	if !ok {
		return true
	}

	named, isNamed := types.Unalias(obj.Type()).(*types.Named)

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "net/http"
}
