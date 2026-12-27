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

// C047: fold aliasing. A fold derives the next state version from the
// previous one and the event; both inputs must come out untouched. Flagged
// with confidence high: (1) in-place growth on a pointer state, a *State
// decider parameter or the previous-state parameter of a metaengine fold
// (s.Items = append(s.Items, x) writes into the backing array the previous
// version shares); (2) the payload stored by reference, a slice, map or
// pointer of the event payload assigned to a state field without a clone
// (s.Tags = p.Tags: the state and the immutable event share memory).
//
// Folds are the registry's decider folds, func(state, event) (state, error)
// as a declaration or an inline Apply literal, and the handler literals of
// metaengine.On / OnTyped / OnRecord / OnRecordTyped arms. The state is the
// state parameter plus the locals copied from it (next := state); the
// payload is the record and event parameters of a metaengine handler and
// what a decider fold decodes from its event. Types are decided with
// go/types; without type info shape 1 keeps its syntactic form (a *State
// parameter, an append(s.Field, ...) call) and shape 2 stays silent. One
// finding per offending assignment.
//
//nolint:ireturn // factory returns public interface
func NewC047Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"C047-fold-aliasing",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if !gf.IsTest && gf.Pkg != nil && gf.AST != nil {
					findings = append(findings, (&c047Scanner{ctx: ctx, gf: gf}).file()...)
				}
			}

			return findings, nil
		},
	)
}

// c047GrowFormat and c047GrowSuggestion are shape 1's message and fix.
const (
	c047GrowFormat     = "fold grows the slice field %q of a pointer state in place: " +
		"the previous state version shares the backing array; build a new slice " +
		"(append to a zero-capacity slice or slices.Clone)"
	c047GrowSuggestion = "Copy before you grow: next := append(s.Items[:0:0], s.Items...), " +
		"then s.Items = append(next, x); or slices.Clone(s.Items) first."
)

// c047StoreFormat and c047StoreSuggestion are shape 2's message and fix.
const (
	c047StoreFormat     = "fold stores the event payload's %q by reference: " +
		"the state and the immutable event share memory; clone it (slices.Clone, maps.Clone, a copy)"
	c047StoreSuggestion = "Store a copy: slices.Clone for slices, maps.Clone for maps, " +
		"a pointer to a copied struct for pointers."
)

// c047Scanner scans the folds of one file.
type c047Scanner struct {
	ctx *analyzer.AnalysisContext
	gf  *analyzer.GoFile
}

// c047Fold is one fold body under inspection.
type c047Fold struct {
	name     string
	body     *ast.BlockStmt
	state    *ast.Field   // the state parameter; nil when the handler has none
	statePtr bool         // the state parameter's type is a pointer
	event    *ast.Ident   // a decider fold's event parameter
	payload  []*ast.Ident // a metaengine handler's record and event parameters
}

// c047Scope names what a fold's state and payload go by: the parameters,
// plus the locals copied from them (next := state, tags := p.Tags).
type c047Scope struct {
	state   map[string]bool
	payload map[string]bool
}

// file scans every fold of the file, one finding per offending assignment.
func (s *c047Scanner) file() []finding.Finding {
	var findings []finding.Finding

	for _, fold := range s.folds() {
		scope := s.scope(fold)
		fresh := map[string]bool{} // state fields the body already rebuilt

		ast.Inspect(fold.body, func(n ast.Node) bool {
			if assign, ok := n.(*ast.AssignStmt); ok {
				findings = append(findings, s.site(fold, assign, scope, fresh)...)
			}

			return true
		})
	}

	return findings
}

// folds returns the folds of the file: the registry's decider folds, inline
// Apply literals, and metaengine arm handlers.
func (s *c047Scanner) folds() []c047Fold {
	var folds []c047Fold

	ast.Inspect(s.gf.AST, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if fold, ok := s.registryFold(node); ok {
				folds = append(folds, fold)
			}
		case *ast.KeyValueExpr:
			if key, ok := node.Key.(*ast.Ident); ok && key.Name == "Apply" {
				if lit, alright := node.Value.(*ast.FuncLit); alright {
					if fold, isFold := s.decider("Apply", lit.Type, lit.Body); isFold {
						folds = append(folds, fold)
					}
				}
			}
		case *ast.CallExpr:
			if fold, ok := s.arm(node); ok {
				folds = append(folds, fold)
			}
		}

		return true
	})

	return folds
}

// registryFold describes fn when it is one of the registry's decider folds
// (the scan recorded this declaration's position under its file).
func (s *c047Scanner) registryFold(fn *ast.FuncDecl) (c047Fold, bool) {
	if fn.Body == nil || fn.Name == nil {
		return c047Fold{}, false
	}

	offset := s.ctx.Fset.Position(fn.Pos()).Offset
	for _, fold := range s.ctx.Registry.Folds {
		if fold.File == s.gf.Path && fold.Pos.Offset == offset {
			return s.decider(fn.Name.Name, fn.Type, fn.Body)
		}
	}

	return c047Fold{}, false
}

// decider describes a decider-shaped function (state, event) (state, error):
// the state is the first parameter, the event the second.
func (s *c047Scanner) decider(name string, ftype *ast.FuncType, body *ast.BlockStmt) (c047Fold, bool) {
	if body == nil || ftype.Params == nil || ftype.Results == nil ||
		len(ftype.Params.List) != 2 || len(ftype.Results.List) != 2 ||
		!analyzer.IsEventTypeParam(s.gf, ftype.Params.List[1].Type) ||
		analyzer.ExprString(ftype.Results.List[1].Type) != "error" {
		return c047Fold{}, false
	}

	state := ftype.Params.List[0]

	return c047Fold{
		name:     name,
		body:     body,
		state:    state,
		statePtr: s.statePointer(state),
		event:    paramIdent(ftype.Params.List[1]),
	}, true
}

// arm describes the handler literal of a metaengine fold arm (On / OnTyped /
// OnRecord / OnRecordTyped, handler last). The payload is the event
// parameter and, for a record arm, the record parameter before it; the
// state is the previous-state parameter when the handler declares one.
func (s *c047Scanner) arm(call *ast.CallExpr) (c047Fold, bool) {
	constructor, ok := isMetaengineFoldArm(s.gf, call)
	if !ok || len(constructor.Args) == 0 {
		return c047Fold{}, false
	}

	lit, alright := constructor.Args[len(constructor.Args)-1].(*ast.FuncLit)
	if !alright {
		return c047Fold{}, false
	}

	sel, _ := analyzer.SelectorFromExpr(constructor.Fun)
	lead := 1
	if strings.HasPrefix(sel.Sel.Name, "OnRecord") {
		lead = 2
	}

	params := lit.Type.Params.List
	fold := c047Fold{name: sel.Sel.Name, body: lit.Body}
	for _, field := range params[:min(lead, len(params))] {
		fold.payload = append(fold.payload, paramIdent(field))
	}

	if len(params) > lead {
		fold.state = params[len(params)-1]
		fold.statePtr = s.statePointer(fold.state)
	}

	return fold, true
}

// statePointer reports whether a state parameter is a pointer: decided with
// go/types, else from the parameter's syntax.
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

// scope resolves a fold's state and payload names, following the copies its
// body makes.
func (s *c047Scanner) scope(fold c047Fold) c047Scope {
	scope := c047Scope{state: map[string]bool{}, payload: map[string]bool{}}
	if name := paramIdent(fold.state); name != nil {
		scope.state[name.Name] = true
	}

	for _, name := range fold.payload {
		scope.payload[name.Name] = true
	}

	ast.Inspect(fold.body, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok && len(assign.Rhs) > 0 {
			s.learn(fold, &scope, assign)
		}

		return true
	})

	return scope
}

// learn records the local copies one assignment makes: a payload decoded
// from the event, a copy of the payload, or a copy of the state.
func (s *c047Scanner) learn(fold c047Fold, scope *c047Scope, assign *ast.AssignStmt) {
	if decoded := s.decoded(fold, assign); decoded != "" {
		scope.payload[decoded] = true
	}

	if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return
	}

	name, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || name.Name == "_" {
		return
	}

	rhs := assign.Rhs[0]
	switch {
	case c047Names(rhs, scope.state), c047AddressOf(rhs, scope.state):
		scope.state[name.Name] = true
	case s.isPayload(rhs, scope.payload):
		scope.payload[name.Name] = true
	}
}

// decoded returns the variable an assignment decodes the event's payload
// into: the first result of a decode of the event (p, err :=
// event.DecodePayloadAuto[T](evt)), or the variable whose address a decode
// receives (json.Unmarshal(evt.Payload(), &p)). Empty when it is no decode.
func (s *c047Scanner) decoded(fold c047Fold, assign *ast.AssignStmt) string {
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok || fold.event == nil || !c047IsDecode(call) || !c047Mentions(call, fold.event) {
		return ""
	}

	for _, arg := range call.Args {
		if addr, alright := c047Unparen(arg).(*ast.UnaryExpr); alright && addr.Op == token.AND {
			if name, isIdent := addr.X.(*ast.Ident); isIdent {
				return name.Name
			}
		}
	}

	if name, isIdent := assign.Lhs[0].(*ast.Ident); isIdent && name.Name != "_" {
		return name.Name
	}

	return ""
}

// site classifies one assignment to a state field: shape 1, the growth of
// the field itself on a pointer state, wins; then shape 2, a payload
// reference stored as is. A field the body rebuilt earlier (s.Items =
// append(s.Items[:0:0], s.Items...)) is a fresh slice, so growing it is no
// aliasing. At most one finding per site.
func (s *c047Scanner) site(fold c047Fold, assign *ast.AssignStmt, scope c047Scope, fresh map[string]bool) []finding.Finding {
	if assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil
	}

	lhs, ok := assign.Lhs[0].(*ast.SelectorExpr)
	if !ok || !c047Names(lhs, scope.state) {
		return nil
	}

	rhs := assign.Rhs[0]
	path := analyzer.ExprString(lhs)
	if fold.statePtr && !fresh[path] && s.grows(rhs, lhs, scope.state) {
		return s.finding(lhs, c047GrowFormat, lhs.Sel.Name, c047GrowSuggestion)
	}

	stored, isPayload := s.payloadPath(rhs, scope.payload)
	if !isPayload || !s.isReference(rhs, lhs) {
		fresh[path] = true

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

// grows reports whether rhs grows lhs itself in place: the append builtin
// whose first argument is the same state field (s.Items = append(s.Items, x)).
// A zero-capacity reslice or a fresh first argument is a copy, not a growth.
func (s *c047Scanner) grows(rhs, lhs ast.Expr, state map[string]bool) bool {
	call, ok := c047Unparen(rhs).(*ast.CallExpr)
	if !ok || !s.isAppend(call) || len(call.Args) == 0 {
		return false
	}

	first := c047Unparen(call.Args[0])
	if !c047Names(first, state) || analyzer.ExprString(first) != analyzer.ExprString(lhs) {
		return false
	}

	underlying := s.underlying(lhs)
	if underlying == nil {
		return true
	}

	_, isSlice := underlying.(*types.Slice)

	return isSlice
}

// isAppend reports whether call is the append builtin; with type info a
// function shadowing the builtin does not count.
func (s *c047Scanner) isAppend(call *ast.CallExpr) bool {
	ident, ok := c047Unparen(call.Fun).(*ast.Ident)
	if !ok || ident.Name != "append" || s.gf.Pkg.TypesInfo == nil {
		return ok && ident.Name == "append"
	}

	obj, resolved := s.gf.Pkg.TypesInfo.Uses[ident]
	_, isBuiltin := obj.(*types.Builtin)

	return !resolved || isBuiltin
}

// payloadPath reports whether expr is the payload or a part of it that still
// shares its memory, and returns the path from the payload variable ("" for
// the variable itself, "Tags", "Inner.Tags"). A reslice, an index, the
// address-of and dereference operators, a conversion and append(first, ...)
// keep the reference; any other call, slices.Clone and maps.Clone included,
// builds a new value.
func (s *c047Scanner) payloadPath(expr ast.Expr, payload map[string]bool) (string, bool) {
	switch e := c047Unparen(expr).(type) {
	case *ast.Ident:
		return "", payload[e.Name]
	case *ast.SelectorExpr:
		prefix, ok := s.payloadPath(e.X, payload)
		if !ok {
			return "", false
		}

		return strings.TrimPrefix(prefix+"."+e.Sel.Name, "."), true
	case *ast.SliceExpr:
		return s.payloadPath(e.X, payload)
	case *ast.IndexExpr:
		return s.payloadPath(e.X, payload)
	case *ast.UnaryExpr:
		if e.Op == token.AND || e.Op == token.MUL {
			return s.payloadPath(e.X, payload)
		}
	case *ast.CallExpr:
		if (s.isConversion(e) || s.isAppend(e)) && len(e.Args) > 0 {
			return s.payloadPath(e.Args[0], payload)
		}
	}

	return "", false
}

// isPayload is the boolean form of payloadPath.
func (s *c047Scanner) isPayload(expr ast.Expr, payload map[string]bool) bool {
	_, ok := s.payloadPath(expr, payload)

	return ok
}

// isConversion reports whether call is a type conversion ([]string(x)), which
// keeps the memory, rather than a function call; syntax alone cannot tell.
func (s *c047Scanner) isConversion(call *ast.CallExpr) bool {
	if s.gf.Pkg.TypesInfo == nil {
		return false
	}

	typ, ok := s.gf.Pkg.TypesInfo.Types[call.Fun]

	return ok && typ.IsType()
}

// isReference reports whether the stored value is of a reference type (slice,
// map or pointer): by the value's type, else by the state field's. Without
// type info nothing is decided.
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

// underlying returns the go/types underlying type of expr; nil without type
// info or for an expression the checker could not resolve.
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
	root := c047Unparen(expr)
	for {
		sel, ok := c047Unparen(root).(*ast.SelectorExpr)
		if !ok {
			break
		}

		root = sel.X
	}

	ident, _ := c047Unparen(root).(*ast.Ident)

	return ident != nil && names[ident.Name]
}

// c047AddressOf reports whether expr takes the address or the pointed-to
// value of a named identifier (next := *s, inner := &s.Inner).
func c047AddressOf(expr ast.Expr, names map[string]bool) bool {
	unary, ok := c047Unparen(expr).(*ast.UnaryExpr)
	if !ok || (unary.Op != token.AND && unary.Op != token.MUL) {
		return false
	}

	return c047Names(unary.X, names)
}

// c047IsDecode reports whether call decodes or unmarshals a payload, by the
// callee's name (DecodePayloadAuto, Decode, Unmarshal).
func c047IsDecode(call *ast.CallExpr) bool {
	name := ""
	if sel, ok := analyzer.SelectorFromExpr(call.Fun); ok {
		name = sel.Sel.Name
	} else if ident, ok := call.Fun.(*ast.Ident); ok {
		name = ident.Name
	}

	lower := strings.ToLower(name)

	return strings.HasPrefix(lower, "decode") || strings.Contains(lower, "unmarshal")
}

// c047Mentions reports whether expr contains an identifier named like want.
func c047Mentions(expr ast.Expr, want *ast.Ident) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == want.Name {
			found = true
		}

		return !found
	})

	return found
}

// c047Unparen removes the parentheses around an expression.
func c047Unparen(expr ast.Expr) ast.Expr {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}

		expr = paren.X
	}
}
