package correctness

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// C047: fold aliasing. A fold derives the next state version from the previous
// one and the event; both inputs must come out untouched. Flagged with
// confidence high: (1) in-place growth on a pointer state, a *State decider
// parameter or the previous-state parameter of a metaengine fold: s.Items =
// append(s.Items, x) writes into the backing array the previous version
// shares; (2) the payload stored by reference: a slice, map or pointer of the
// event payload is assigned to a state field without a clone (s.Tags = p.Tags),
// so the state and the immutable event share memory.
//
// Folds are the decider folds of the registry's signature, func(state, event)
// (state, error), and the handler literals of metaengine.On / OnTyped /
// OnRecord / OnRecordTyped arms. The state is the state parameter plus the
// locals copied from it (next := state); the payload is the record and event
// parameters of a metaengine handler and what a decider fold decodes from its
// event. Types are decided with go/types; without type info shape 1 keeps its
// syntactic form (a *State parameter, an append(s.Field, ...) call) and shape 2
// stays silent. One finding per offending assignment.
//
//nolint:ireturn // factory returns public interface
func NewC047Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc("C047-fold-aliasing", func(_ context.Context) ([]finding.Finding, error) {
		var findings []finding.Finding

		for _, gf := range ctx.GoFiles {
			if !gf.IsTest && gf.Pkg != nil && gf.AST != nil {
				findings = append(findings, (&c047Scanner{ctx: ctx, gf: gf}).file()...)
			}
		}

		return findings, nil
	})
}

// The finding texts; %q is the grown state field or the stored payload path.
const (
	c047GrowFormat = "fold grows the slice field %q of a pointer state in place: " +
		"the previous state version shares the backing array; build a new slice " +
		"(append to a zero-capacity slice or slices.Clone)"
	c047GrowSuggestion = "Copy before you grow: next := append(s.Items[:0:0], s.Items...), " +
		"then s.Items = append(next, x); or slices.Clone(s.Items) first."
	c047StoreFormat = "fold stores the event payload's %q by reference: the state and the " +
		"immutable event share memory; clone it (slices.Clone, maps.Clone, a copy)"
	c047StoreSuggestion = "Store a copy: slices.Clone for slices, maps.Clone for maps, " +
		"a pointer to a copied struct for pointers."
)

// c047Scanner scans the folds of one file.
type c047Scanner struct {
	ctx *analyzer.AnalysisContext
	gf  *analyzer.GoFile
}

// c047Fold is one fold body: its state parameter (nil when a metaengine
// handler declares none) and the payload parameters of a metaengine handler.
type c047Fold struct {
	body     *ast.BlockStmt
	state    *ast.Field
	statePtr bool // the state parameter's type is a pointer
	payload  []*ast.Ident
}

// c047Scope names what a fold's state and payload go by: the parameters and
// the locals copied from them (next := state, tags := p.Tags).
type c047Scope struct {
	state   map[string]bool
	payload map[string]bool
}

// file scans the file's folds as they come: the decider functions and the
// metaengine arm handlers, one finding per offending assignment.
func (s *c047Scanner) file() []finding.Finding {
	var findings []finding.Finding

	ast.Inspect(s.gf.AST, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if fold, ok := s.decider(node.Type, node.Body); ok {
				findings = append(findings, s.body(fold)...)
			}
		case *ast.CallExpr:
			if fold, ok := s.arm(node); ok {
				findings = append(findings, s.body(fold)...)
			}
		}

		return true
	})

	return findings
}

// decider describes a decider-shaped function (state, event) (state, error),
// the signature the registry records a fold under: the state is the first
// parameter, the event the second.
func (s *c047Scanner) decider(ftype *ast.FuncType, body *ast.BlockStmt) (c047Fold, bool) {
	if body == nil || ftype == nil || ftype.Params == nil || ftype.Results == nil ||
		len(ftype.Params.List) != 2 || len(ftype.Results.List) != 2 ||
		!analyzer.IsEventTypeParam(s.gf, ftype.Params.List[1].Type) ||
		analyzer.ExprString(ftype.Results.List[1].Type) != "error" {
		return c047Fold{}, false
	}

	state := ftype.Params.List[0]

	return c047Fold{body: body, state: state, statePtr: s.statePointer(state)}, true
}

// arm describes the handler literal of a metaengine fold arm (On / OnTyped /
// OnRecord / OnRecordTyped, handler last): the payload is the event parameter
// and, for a record arm, the record before it; a further parameter is the
// previous state.
func (s *c047Scanner) arm(call *ast.CallExpr) (c047Fold, bool) {
	constructor, ok := isMetaengineFoldArm(s.gf, call)
	if !ok || len(constructor.Args) == 0 {
		return c047Fold{}, false
	}

	lit, isLit := constructor.Args[len(constructor.Args)-1].(*ast.FuncLit)
	if !isLit {
		return c047Fold{}, false
	}

	sel, _ := analyzer.SelectorFromExpr(constructor.Fun)
	lead := 1
	if strings.HasPrefix(sel.Sel.Name, "OnRecord") {
		lead = 2
	}

	params := lit.Type.Params.List
	fold := c047Fold{body: lit.Body}
	for _, field := range params[:min(lead, len(params))] {
		fold.payload = append(fold.payload, paramIdent(field))
	}

	if len(params) > lead {
		fold.state = params[len(params)-1]
		fold.statePtr = s.statePointer(fold.state)
	}

	return fold, true
}

// body scans one fold body with its resolved state and payload names.
func (s *c047Scanner) body(fold c047Fold) []finding.Finding {
	var findings []finding.Finding

	scope := s.scope(fold)

	ast.Inspect(fold.body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok {
			findings = append(findings, s.site(fold, as, scope)...)
		}

		return true
	})

	return findings
}

// statePointer reports whether the state parameter is a pointer, with
// go/types, else from its syntax.
func (s *c047Scanner) statePointer(field *ast.Field) bool {
	if s.gf.Pkg.TypesInfo != nil && len(field.Names) > 0 {
		if obj := s.gf.Pkg.TypesInfo.Defs[field.Names[0]]; obj != nil && obj.Type() != nil {
			_, isPtr := types.Unalias(obj.Type()).(*types.Pointer)

			return isPtr
		}
	}

	_, isPtr := field.Type.(*ast.StarExpr)

	return isPtr
}

// scope resolves a fold's state and payload names: the parameters, plus the
// locals the body copies from them (next := s, tags := p.Tags) and the payload
// a decode returns (p, err := event.DecodePayloadAuto[T](evt)).
func (s *c047Scanner) scope(fold c047Fold) c047Scope {
	scope := c047Scope{state: map[string]bool{}, payload: map[string]bool{}}
	if name := paramIdent(fold.state); name != nil {
		scope.state[name.Name] = true
	}

	for _, name := range fold.payload {
		if name != nil {
			scope.payload[name.Name] = true
		}
	}

	ast.Inspect(fold.body, func(n ast.Node) bool {
		return s.learn(&scope, n)
	})

	return scope
}

// learn records the local copies one assignment makes and reports whether to
// keep walking the body.
func (s *c047Scanner) learn(scope *c047Scope, n ast.Node) bool {
	as, ok := n.(*ast.AssignStmt)
	if !ok || len(as.Rhs) == 0 {
		return true
	}

	lhs, isIdent := as.Lhs[0].(*ast.Ident)
	if !isIdent || lhs.Name == "_" {
		return true
	}

	sole := len(as.Lhs) == 1
	_, fromPayload := s.payloadPath(as.Rhs[0], scope.payload)
	switch {
	case c047IsDecode(as.Rhs[0]):
		scope.payload[lhs.Name] = true
	case sole && c047Names(as.Rhs[0], scope.state):
		scope.state[lhs.Name] = true
	case sole && fromPayload:
		scope.payload[lhs.Name] = true
	}

	return true
}

// site classifies one assignment to a state field: shape 1, the growth of the
// field itself on a pointer state, wins; then shape 2, a payload reference
// stored as is. At most one finding per site.
func (s *c047Scanner) site(fold c047Fold, as *ast.AssignStmt, scope c047Scope) []finding.Finding {
	if as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}

	lhs, ok := as.Lhs[0].(*ast.SelectorExpr)
	if !ok || !c047Names(lhs, scope.state) {
		return nil
	}

	if fold.statePtr && s.grows(as.Rhs[0], lhs, scope.state) {
		return s.finding(lhs, c047GrowFormat, lhs.Sel.Name, c047GrowSuggestion)
	}

	stored, fromPayload := s.payloadPath(as.Rhs[0], scope.payload)
	if !fromPayload || !s.isReference(as.Rhs[0], lhs) {
		return nil
	}

	if stored == "" {
		stored = lhs.Sel.Name
	}

	return s.finding(lhs, c047StoreFormat, stored, c047StoreSuggestion)
}

// finding builds the finding of one site, anchored at the state field.
func (s *c047Scanner) finding(lhs *ast.SelectorExpr, format, what, suggestion string) []finding.Finding {
	pos := s.ctx.Fset.Position(lhs.Pos())

	f, err := findingTemplate.Builder(
		"C047",
		fmt.Sprintf(format, what),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(pos.Filename), pos.Line, pos.Column),
	).
		WithConfidence(finding.ConfidenceHigh).
		WithSuggestion(suggestion).
		WithSnippet(s.ctx.SourceLine(pos.Filename, pos.Line)).
		Build()
	if err != nil {
		return nil
	}

	return []finding.Finding{f}
}

// grows reports whether rhs grows lhs itself in place: the append builtin whose
// first argument is the same state field (s.Items = append(s.Items, x)). A
// zero-capacity reslice or a fresh first argument is a copy, not a growth.
func (s *c047Scanner) grows(rhs, lhs ast.Expr, state map[string]bool) bool {
	call, ok := rhs.(*ast.CallExpr)
	if !ok || !isAppend(call) || len(call.Args) == 0 {
		return false
	}

	first := call.Args[0]
	if !c047Names(first, state) || analyzer.ExprString(first) != analyzer.ExprString(lhs) {
		return false
	}

	underlying := s.underlying(lhs)
	_, isSlice := underlying.(*types.Slice)

	return underlying == nil || isSlice
}

// payloadPath reports whether expr is the payload or a field of it that still
// shares its memory, and returns the path from the payload variable ("" for
// the variable itself, "Tags", "Inner.Tags"). append(first, ...) keeps the
// reference; any other call, slices.Clone and maps.Clone included, builds a
// new value.
func (s *c047Scanner) payloadPath(expr ast.Expr, payload map[string]bool) (string, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return "", payload[e.Name]
	case *ast.SelectorExpr:
		prefix, ok := s.payloadPath(e.X, payload)
		if !ok {
			return "", false
		}

		return strings.TrimPrefix(prefix+"."+e.Sel.Name, "."), true
	case *ast.CallExpr:
		if isAppend(e) && len(e.Args) > 0 {
			return s.payloadPath(e.Args[0], payload)
		}
	}

	return "", false
}

// isReference reports whether the stored value is of a reference type (slice,
// map or pointer), by the value's type else the state field's; without type
// info nothing is decided.
func (s *c047Scanner) isReference(rhs, lhs ast.Expr) bool {
	underlying := s.underlying(rhs)
	if underlying == nil {
		underlying = s.underlying(lhs)
	}

	switch underlying.(type) {
	case *types.Slice, *types.Map, *types.Pointer:
		return true
	}

	return false
}

// underlying returns expr's go/types underlying type, nil without type info
// or for an expression the checker could not resolve.
func (s *c047Scanner) underlying(expr ast.Expr) types.Type {
	if s.gf.Pkg.TypesInfo == nil {
		return nil
	}

	if typ := s.gf.Pkg.TypesInfo.TypeOf(expr); typ != nil && typ != types.Typ[types.Invalid] {
		return types.Unalias(typ).Underlying()
	}

	return nil
}

// paramIdent returns a parameter's name, nil for a missing, unnamed or blank
// parameter.
func paramIdent(field *ast.Field) *ast.Ident {
	if field == nil || len(field.Names) == 0 || field.Names[0].Name == "_" {
		return nil
	}

	return field.Names[0]
}

// c047Names reports whether expr is one of the named identifiers or a field
// of one (s, s.Items, s.Inner.Items for the state name s).
func c047Names(expr ast.Expr, names map[string]bool) bool {
	for {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			break
		}

		expr = sel.X
	}

	ident, isIdent := expr.(*ast.Ident)

	return isIdent && names[ident.Name]
}

// isAppend reports whether call is the append builtin.
func isAppend(call *ast.CallExpr) bool {
	ident, ok := call.Fun.(*ast.Ident)

	return ok && ident.Name == "append"
}

// c047IsDecode reports whether call decodes or unmarshals a payload, by the
// callee's name (DecodePayloadAuto, Decode, Unmarshal).
func c047IsDecode(call ast.Expr) bool {
	expr, isCall := call.(*ast.CallExpr)
	if !isCall {
		return false
	}

	name := ""
	if sel, ok := analyzer.SelectorFromExpr(expr.Fun); ok {
		name = sel.Sel.Name
	} else if ident, isIdent := expr.Fun.(*ast.Ident); isIdent {
		name = ident.Name
	}

	lower := strings.ToLower(name)

	return strings.HasPrefix(lower, "decode") || strings.Contains(lower, "unmarshal")
}
