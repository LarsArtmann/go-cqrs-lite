package architecture

import (
	"context"
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e028MessageFormat is the finding message; its verbs name the importing
// package and the imported package.
const e028MessageFormat = "delivery adapter package %q imports delivery adapter package %q: " +
	"each adapter owns its handlers, shared code belongs in a package without handlers"

// e028Suggestion names the two sanctioned shapes.
const e028Suggestion = "Move the shared code into a package without request handlers " +
	"(the application system, a views package), or let one adapter call the other through the application layer"

// e028Package is what the rule knows about one package of the run.
type e028Package struct {
	module   string // the go.mod directory that owns the package
	handlers bool   // a non-test, non-generated file declares a request handler
}

// E028: a delivery adapter imports another delivery adapter. Each adapter
// (the HTTP API, a machine API, a CLI) owns its handlers; code that two of
// them need belongs in a package without handlers (the application system,
// a views package). When a package that holds request handlers imports
// another package of the same module that holds them too, the two adapters
// are one adapter with two names: a handler change in one changes the
// other. The rule builds its package facts once per run: a package holds
// request handlers when a non-test, non-generated file declares a function
// whose parameters hold both *net/http.Request and net/http.ResponseWriter,
// or one that returns a handler (by the type's string form; a function
// literal is no declaration). A function that only reads a request or only
// writes a response is a helper, and a package that only wraps handlers
// (middleware) is infrastructure: neither makes a package an adapter. It
// then reports every import spec of a non-test, non-generated file of such
// a package that reaches another one. Five shapes stay silent: a package
// of another module or outside the run (a dependency), a subpackage of the
// importer (a routing package mounts the handlers of its own subpackages:
// one adapter in several directories), an importer without handlers (a
// library may import an adapter), a test or generated importer, and a
// package whose handlers sit only in test or generated files.
//
//nolint:ireturn // factory returns public interface
func NewE028Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	index := sync.OnceValue(func() map[string]e028Package { return e028Index(ctx) })

	return finding.NamedDetectorFunc(
		"E028-delivery-adapter-cross-import",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				e028ReportFile(ctx, gf, index(), &findings)
			}

			return findings, nil
		},
	)
}

// e028Index returns the packages of the run by path, each with its module
// and its handler fact. The file set is scanned once per run, so the work
// per file is its own imports only.
func e028Index(ctx *analyzer.AnalysisContext) map[string]e028Package {
	index := map[string]e028Package{}

	for _, gf := range ctx.GoFiles {
		if gf.Pkg == nil || gf.Pkg.PkgPath == "" {
			continue
		}

		pkg := index[gf.Pkg.PkgPath]
		pkg.module = e028ModuleOf(ctx, gf)
		pkg.handlers = pkg.handlers || e028HasHandler(gf)
		index[gf.Pkg.PkgPath] = pkg
	}

	return index
}

// e028ModuleOf returns the module that owns gf: the go.mod directory the
// loader recorded. ModuleDir is empty on hand-built (unit-test) contexts;
// the file's directory is the equivalent key there.
func e028ModuleOf(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) string {
	if gf.ModuleDir != "" {
		return gf.ModuleDir
	}

	if ctx.Fset == nil || gf.AST == nil {
		return ""
	}

	return filepath.Dir(ctx.Fset.Position(gf.AST.Package).Filename)
}

// e028HasHandler reports whether a non-test, non-generated file declares a
// request-handling function.
func e028HasHandler(gf *analyzer.GoFile) bool {
	if gf.IsTest || gf.AST == nil || e027IsGenerated(gf.AST) {
		return false
	}

	for _, decl := range gf.AST.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && e028IsHandler(gf, fn) {
			return true
		}
	}

	return false
}

// e028RequestForm and e028WriterForm are the type checker's string forms
// of a request handler's two parameters.
const (
	e028RequestForm = "*net/http.Request"
	e028WriterForm  = "net/http.ResponseWriter"
)

// e028IsHandler reports whether the function declaration is a request
// handler: its parameters hold both the response writer and the request,
// or it returns a handler (a handler factory). A function that takes a
// handler and returns one wraps handlers (middleware); one that only reads
// a request or only writes a response is a helper.
func e028IsHandler(gf *analyzer.GoFile, fn *ast.FuncDecl) bool {
	for _, field := range fn.Type.Params.List {
		if form, ok := e028TypeForm(gf, field.Type); ok && e028IsHandlerFactoryForm(form) {
			return false
		}
	}

	if fn.Type.Results != nil {
		for _, field := range fn.Type.Results.List {
			if form, ok := e028TypeForm(gf, field.Type); ok && e028IsHandlerFactoryForm(form) {
				return true
			}
		}
	}

	var hasWriter, hasRequest bool

	for _, field := range fn.Type.Params.List {
		form, ok := e028TypeForm(gf, field.Type)
		if !ok {
			continue
		}

		hasWriter = hasWriter || form == e028WriterForm
		hasRequest = hasRequest || form == e028RequestForm
	}

	return hasWriter && hasRequest
}

// e028IsHandlerFactoryForm reports whether the string form is that of a
// handler a function returns: net/http's Handler or HandlerFunc.
func e028IsHandlerFactoryForm(form string) bool {
	return form == "net/http.Handler" || form == "net/http.HandlerFunc"
}

// e028TypeForm returns the string form of a parameter or result type: the
// type checker's when the file carries type information (so an alias of
// net/http's Request counts), else the source form with the package
// qualifier resolved to its import path (so stubs and aliased imports read
// *net/http.Request too). ok is false when neither names a form.
func e028TypeForm(gf *analyzer.GoFile, expr ast.Expr) (string, bool) {
	if gf.Pkg != nil && gf.Pkg.TypesInfo != nil {
		typ := gf.Pkg.TypesInfo.TypeOf(expr)
		if typ != nil && typ != types.Typ[types.Invalid] {
			return e028TypedForm(typ), true
		}
	}

	return e028SourceForm(gf.AST, expr)
}

// e028TypedForm returns the type checker's string form of a parameter type,
// with an alias standing for net/http's request or writer resolved to the
// type it names, inside a pointer as well.
func e028TypedForm(typ types.Type) string {
	if ptr, ok := typ.(*types.Pointer); ok {
		return "*" + types.Unalias(ptr.Elem()).String()
	}

	return types.Unalias(typ).String()
}

// e028SourceForm returns the source form of a type expression with the
// package qualifier resolved to its import path through the file's import
// table, in the type checker's notation (path dot name): *net/http.Request
// for a pointer to http.Request under import "net/http", whatever the
// import is named. ok is false for an expression that names no
// package-qualified type, such as a bare name (its package needs type
// information).
func e028SourceForm(file *ast.File, expr ast.Expr) (string, bool) {
	switch t := expr.(type) {
	case *ast.StarExpr:
		form, ok := e028SourceForm(file, t.X)

		return "*" + form, ok
	case *ast.ParenExpr:
		return e028SourceForm(file, t.X)
	case *ast.SelectorExpr:
		return e028SelectorForm(file, t)
	}

	return "", false
}

// e028SelectorForm returns the qualified name of a selector type in the
// type checker's notation: the import path of its package qualifier, a
// dot, and the type name.
func e028SelectorForm(file *ast.File, sel *ast.SelectorExpr) (string, bool) {
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}

	path, resolved := lintutil.QualifierToImportPath(file, pkg.Name)

	return path + "." + sel.Sel.Name, resolved
}

// e028ReportFile appends one finding per import spec of a non-test,
// non-generated file whose package holds request handlers, when the import
// reaches another handler package of the same module.
func e028ReportFile(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	index map[string]e028Package,
	findings *[]finding.Finding,
) {
	if gf.IsTest || gf.Pkg == nil || gf.Pkg.PkgPath == "" || gf.AST == nil || e027IsGenerated(gf.AST) {
		return
	}

	if !index[gf.Pkg.PkgPath].handlers {
		return
	}

	for _, imp := range gf.AST.Imports {
		e028ReportImport(ctx, gf, imp, index, findings)
	}
}

// e028ReportImport appends the finding for one import spec when the
// imported package is part of the run, of the importer's module, and a
// handler package too.
func e028ReportImport(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	imp *ast.ImportSpec,
	index map[string]e028Package,
	findings *[]finding.Finding,
) {
	if imp == nil || imp.Path == nil {
		return
	}

	path, err := strconv.Unquote(imp.Path.Value)
	if err != nil {
		return
	}

	target, inRun := index[path]
	if !inRun || !target.handlers || target.module != e028ModuleOf(ctx, gf) || e028IsSubpackage(path, gf.Pkg.PkgPath) {
		return
	}

	f, buildErr := e028Finding(ctx, gf, path, imp)
	lintutil.AppendBuild(findings, f, buildErr)
}

// e028IsSubpackage reports whether the imported package is a subpackage of
// the importing one: a routing package that mounts the handlers of its own
// subpackages is one adapter in several directories, not two adapters.
func e028IsSubpackage(imported, importer string) bool {
	return strings.HasPrefix(imported, importer+"/")
}

// e028Finding builds the finding for one import spec, anchored at the spec.
func e028Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	imported string,
	imp *ast.ImportSpec,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(imp.Pos())

	return findingTemplate.Builder(
		"E028",
		fmt.Sprintf(e028MessageFormat, gf.Pkg.PkgPath, imported),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(gf.Path), pos.Line, pos.Column),
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(finding.ConfidenceHigh).
		WithSuggestion(e028Suggestion).
		WithSnippet(ctx.SourceLine(gf.Path, pos.Line)).
		Build()
}
