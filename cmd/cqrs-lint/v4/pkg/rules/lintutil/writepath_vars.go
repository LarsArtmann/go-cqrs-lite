package lintutil

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// errorInterface is the universe's error interface, used to recognise error
// variables through the type checker.
var errorInterface = types.Universe.Lookup("error").Type().Underlying().(*types.Interface) //nolint:gochecknoglobals,forcetypeassert // the universe's error is always an interface

// varKey identifies a local variable across its occurrences: by the type
// checker's object when available, else by name.
type varKey struct {
	obj  *types.Var
	name string
}

// sameVar reports whether two keys denote the same variable. A key without a
// type-checked object (a syntax-only load, or a hole in a typed one) falls
// back to comparing names.
func sameVar(a, b varKey) bool {
	if a.obj != nil && b.obj != nil {
		return a.obj == b.obj
	}

	return a.name == b.name
}

// identUse is one occurrence of a variable in the analyzed function.
type identUse struct {
	key      varKey
	pos      token.Pos
	condOf   *ast.IfStmt // the if statement whose condition holds the occurrence
	write    bool
	inCmdLit bool
}

// readBinding is a read site plus the variables its call assigned.
type readBinding struct {
	site    ReadSite
	results []varKey
	errKey  varKey
	hasErr  bool
}

// errCheck is an `if x != nil` statement and the variable x it tests.
type errCheck struct {
	stmt    *ast.IfStmt
	condPos token.Pos
	key     varKey
}

// varAlias is a loop variable bound by ranging over a tracked variable.
type varAlias struct {
	key  varKey
	root varKey
	pos  token.Pos
}

// typesInfo returns the file's type information, or nil for a syntax-only load.
func typesInfo(gf *analyzer.GoFile) *types.Info {
	if gf == nil || gf.Pkg == nil {
		return nil
	}

	return gf.Pkg.TypesInfo
}

// varKeyOf returns the key of a variable occurrence. Without type
// information every identifier gets a name key (a non-variable never shares
// a result variable's name in practice); with it, only real variables and
// identifiers the checker could not place are keyed.
func varKeyOf(gf *analyzer.GoFile, ident *ast.Ident) (varKey, bool) {
	info := typesInfo(gf)
	if info == nil {
		return varKey{name: ident.Name}, true
	}

	if v := varObject(gf, ident); v != nil {
		return varKey{obj: v, name: ident.Name}, true
	}

	if info.Defs[ident] != nil || info.Uses[ident] != nil {
		return varKey{}, false
	}

	return varKey{name: ident.Name}, true
}

// varObject returns the variable ident denotes, or nil when type information
// is unavailable or ident is not a variable.
func varObject(gf *analyzer.GoFile, ident *ast.Ident) *types.Var {
	info := typesInfo(gf)
	if info == nil {
		return nil
	}

	obj := info.Defs[ident]
	if obj == nil {
		obj = info.Uses[ident]
	}

	v, _ := obj.(*types.Var)

	return v
}

// isErrorIdent reports whether ident declares an error variable. The type
// checker decides when it resolved the variable (any type implementing
// error); otherwise the name does (err, loadErr, ...).
func isErrorIdent(gf *analyzer.GoFile, ident *ast.Ident) bool {
	if v := varObject(gf, ident); v != nil && v.Type() != nil && v.Type() != types.Typ[types.Invalid] {
		return types.Implements(v.Type(), errorInterface)
	}

	return looksLikeErrorName(ident.Name)
}

// looksLikeErrorName reports whether a variable name follows the error
// convention (err, getErr, ...).
func looksLikeErrorName(name string) bool {
	lower := strings.ToLower(name)

	return lower == "err" || strings.HasSuffix(lower, "err")
}

// isWriteIdent reports whether ident is the target of an assignment: the
// left side of := or =, a range or var binding, or the operand of ++/--.
func isWriteIdent(parent ast.Node, ident *ast.Ident) bool {
	switch p := parent.(type) {
	case *ast.AssignStmt:
		return slices.Contains(p.Lhs, ast.Expr(ident))
	case *ast.RangeStmt:
		return p.Key == ast.Expr(ident) || p.Value == ast.Expr(ident)
	case *ast.ValueSpec:
		return slices.Contains(p.Names, ident)
	case *ast.IncDecStmt:
		return p.X == ast.Expr(ident)
	}

	return false
}

// nilComparedIdent returns the identifier compared against nil in an
// `x != nil` or `nil != x` condition.
func nilComparedIdent(cond ast.Expr) *ast.Ident {
	binary, ok := cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ {
		return nil
	}

	left, leftIsIdent := binary.X.(*ast.Ident)
	right, rightIsIdent := binary.Y.(*ast.Ident)
	if !leftIsIdent || !rightIsIdent {
		return nil
	}

	switch {
	case right.Name == "nil":
		return left
	case left.Name == "nil":
		return right
	}

	return nil
}
