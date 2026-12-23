package correctness

import (
	"context"
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// C046: memory-only replay guard on a request path. A handler keeps a "have
// I seen this key" set (map[string]struct{} or map[string]bool) in process
// memory to make a replayed or retried request safe. The set dies with the
// process and is never shared between replicas, so after a restart (or on a
// second instance) the replay is applied again while the application looks
// guarded. The library's durable answer is metaengine.DedupCheckAndRecord
// over an engine collection, or the idempotency module's CheckAndRecord.
//
// Scope and precision carve-outs:
//   - The file's module must have a persistent store
//     (FeatureProfile.AnyStorePersistent): in a memory-only module the set
//     is not the odd state out, nothing survives a restart there.
//   - A request path is a function declaration or a top-level function
//     literal with a *http.Request or http.ResponseWriter parameter; its
//     body, closures included, is scanned.
//   - The set is a receiver field or a package-level variable whose declared
//     type is map[string]struct{} or map[string]bool. When the type checker
//     cannot reach the declaration, only a name spelling seen, dedup, or
//     idempot is trusted.
//   - A set the module only reads is a lookup table, not a guard: the set
//     must be written somewhere in non-test code (an index assignment, a
//     delete, a mutating map helper) for its lookup to count.
//   - The lookup must guard: its result feeds an if or switch whose branch
//     returns, or stores or plays a refusal (an error status, http.Error,
//     failForm, WriteHeader). A write-only use never fires.
//   - Durable-first shapes stay silent: the function, or a same-package
//     function it calls by name, reaches a call named after Dedup,
//     CheckAndRecord, Record, Seen, or Idempotent; the map is then only a
//     cache in front of the store. Rate limiters (a set whose name contains
//     "limit") stay silent too.
//
// One finding per lookup site.
//
//nolint:ireturn // factory returns public interface
func NewC046Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	// The written-set index is a module-level fact: built once per
	// AnalysisContext here, not once per scanned file.
	written := c046WrittenSets(ctx)

	return finding.NamedDetectorFunc(
		"C046-memory-only-replay-guard",
		func(_ context.Context) ([]finding.Finding, error) {
			return c046ScanFiles(ctx, written), nil
		},
	)
}

// c046ScanFiles runs the request-path scan over every typed non-test file
// of a module with a persistent store.
func c046ScanFiles(ctx *analyzer.AnalysisContext, written map[c046WrittenSet]struct{}) []finding.Finding {
	var findings []finding.Finding

	for _, gf := range ctx.GoFiles {
		if gf.IsTest || gf.Pkg == nil || gf.Pkg.TypesInfo == nil || gf.AST == nil {
			continue
		}

		// An in-memory set is only the odd state out when the rest of this
		// module survives a restart (the C017/C036 scope).
		profile := ctx.ProfileForFile(gf.Path)
		if !profile.AnyStorePersistent() {
			continue
		}

		findings = append(findings, detectMemoryReplayGuards(ctx, gf, written)...)
	}

	return findings
}

// c046Unit is one request path: a function declaration or a top-level
// function literal whose parameters carry *http.Request or
// http.ResponseWriter.
type c046Unit struct {
	name string         // function name, or the variable a literal is bound to
	recv *ast.Ident     // the method's receiver variable, nil for a plain function
	body *ast.BlockStmt // the function's body
}

// c046Lookup is one read of a seen-keys set inside a request path.
type c046Lookup struct {
	idx  *ast.IndexExpr
	expr string // the rendered set expression, e.g. "s.seen"
}

// c046MessageFormat is the finding message; its verbs name the request path
// and the set it consults.
const c046MessageFormat = "write path %q guards with an in-memory seen-keys set (%s): " +
	"it is lost on restart and is not shared between replicas, so a replayed request is applied again"

// c046Suggestion names the durable claim that replaces the in-memory set.
const c046Suggestion = "Claim the key durably before the write: metaengine.DedupCheckAndRecord " +
	"over an engine collection, or idempotency.CheckAndRecord; keep the map only as a cache in front of it."

// c046LiteralName replaces the function name of a function literal that no
// single variable binds.
const c046LiteralName = "(function literal)"

// detectMemoryReplayGuards scans the request paths of one file, one finding
// per seen-keys lookup that guards, is written by the module, and is not
// fronted by a durable claim.
func detectMemoryReplayGuards(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	written map[c046WrittenSet]struct{},
) []finding.Finding {
	units := c046RequestUnits(gf)
	if len(units) == 0 {
		return nil
	}

	var findings []finding.Finding

	index := c046PackageFuncs(ctx, gf)

	for _, unit := range units {
		if c046HasDurableGuard(index, unit) {
			continue
		}

		for _, lookup := range c046GuardingLookups(gf, unit, written) {
			if f, err := c046Finding(ctx, unit, lookup); err == nil {
				findings = append(findings, f)
			}
		}
	}

	return findings
}

// c046Finding builds the finding for one lookup site, anchored at the lookup.
func c046Finding(
	ctx *analyzer.AnalysisContext,
	unit c046Unit,
	lookup c046Lookup,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(lookup.idx.Pos())
	name := unit.name
	if name == "" {
		name = c046LiteralName
	}

	return findingTemplate.Builder(
		"C046",
		fmt.Sprintf(c046MessageFormat, name, lookup.expr),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(pos.Filename), pos.Line, pos.Column),
	).
		WithConfidence(finding.ConfidenceMedium).
		WithSuggestion(c046Suggestion).
		WithSnippet(ctx.SourceLine(pos.Filename, pos.Line)).
		Build()
}

// c046RequestUnits returns the request paths of one file, in source order:
// every function declaration with a body and every top-level function
// literal whose parameters carry *http.Request or http.ResponseWriter.
// Closures nested inside those are not separate paths.
func c046RequestUnits(gf *analyzer.GoFile) []c046Unit {
	var units []c046Unit

	for _, decl := range gf.AST.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body != nil && c046IsRequestParams(gf, d.Type.Params) {
				units = append(units, c046Unit{
					name: d.Name.Name, recv: c046ReceiverIdent(d), body: d.Body,
				})
			}
		case *ast.GenDecl:
			units = append(units, c046LiteralUnits(gf, d)...)
		}
	}

	return units
}

// c046ReceiverIdent returns the method's receiver variable, nil for a plain
// function or an unnamed receiver.
func c046ReceiverIdent(fn *ast.FuncDecl) *ast.Ident {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return nil
	}

	name := fn.Recv.List[0].Names[0]
	if name.Name == "_" {
		return nil
	}

	return name
}

// c046LiteralUnits returns the top-level function literals of a package-level
// value declaration that take a request.
func c046LiteralUnits(gf *analyzer.GoFile, decl *ast.GenDecl) []c046Unit {
	var units []c046Unit

	for _, spec := range decl.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if ok {
			units = append(units, c046SpecUnits(gf, value)...)
		}
	}

	return units
}

// c046SpecUnits returns the top-level function literals of one value spec
// (var handler = func(w, r) {...}), named after the variable when the spec
// binds exactly one. A literal nested inside another literal belongs to the
// outer one and is not listed on its own.
func c046SpecUnits(gf *analyzer.GoFile, spec *ast.ValueSpec) []c046Unit {
	var units []c046Unit

	name := ""
	if len(spec.Names) == 1 && spec.Names[0].Name != "_" {
		name = spec.Names[0].Name
	}

	ast.Inspect(spec, func(n ast.Node) bool {
		lit, ok := n.(*ast.FuncLit)
		if !ok {
			return true
		}

		if c046IsRequestParams(gf, lit.Type.Params) {
			units = append(units, c046Unit{name: name, body: lit.Body})
		}

		return false
	})

	return units
}

// c046IsRequestParams reports whether any parameter has type *http.Request
// or http.ResponseWriter.
func c046IsRequestParams(gf *analyzer.GoFile, params *ast.FieldList) bool {
	if params == nil {
		return false
	}

	for _, field := range params.List {
		if c046IsRequestType(gf, field.Type) {
			return true
		}
	}

	return false
}

// c046IsRequestType reports whether a parameter type is *http.Request or
// http.ResponseWriter. net/http is confirmed through the type checker; a
// name the checker cannot place (a syntax-only load) is trusted by shape.
func c046IsRequestType(gf *analyzer.GoFile, expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return c046IsRequestType(gf, t.X)
	case *ast.Ellipsis:
		return c046IsRequestType(gf, t.Elt)
	case *ast.ParenExpr:
		return c046IsRequestType(gf, t.X)
	case *ast.SelectorExpr:
		return c046IsHTTPSelector(gf, t)
	case *ast.Ident:
		return c046IsHTTPIdent(gf, t)
	}

	return false
}

// c046IsHTTPSelector reports whether sel spells http.Request or
// http.ResponseWriter: the member name must match, and the type it names
// (or, unplaced, its qualifier) must be net/http's.
func c046IsHTTPSelector(gf *analyzer.GoFile, sel *ast.SelectorExpr) bool {
	if sel.Sel.Name != "Request" && sel.Sel.Name != "ResponseWriter" {
		return false
	}

	if path, placed := c046TypePackage(gf, sel.Sel); placed {
		return path == "net/http"
	}

	qual, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}

	if path, resolved := analyzer.ResolveQualifierTyped(gf, qual); resolved {
		return path == "net/http"
	}

	return qual.Name == "http" || strings.HasSuffix(qual.Name, "http")
}

// c046IsHTTPIdent reports whether ident is a bare Request or ResponseWriter
// type name: a placed name must be net/http's, an unplaced one is trusted by
// shape.
func c046IsHTTPIdent(gf *analyzer.GoFile, ident *ast.Ident) bool {
	if path, placed := c046TypePackage(gf, ident); placed {
		return path == "net/http"
	}

	if gf.Pkg.TypesInfo.Uses[ident] != nil {
		return false
	}

	return ident.Name == "ResponseWriter" || strings.HasSuffix(ident.Name, "Request")
}

// c046TypePackage returns the package path of the named type ident refers
// to, when the type checker placed it.
func c046TypePackage(gf *analyzer.GoFile, ident *ast.Ident) (string, bool) {
	obj, ok := gf.Pkg.TypesInfo.Uses[ident].(*types.TypeName)
	if !ok {
		return "", false
	}

	named, ok := types.Unalias(obj.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return "", false
	}

	return named.Obj().Pkg().Path(), true
}
