package analyzer

import (
	"go/ast"
	"go/types"
)

// The pushdown keys are the vocabulary the applied-read scan publishes as
// Registry.AppliedPushdownKeys: how a read's key is named at its call site
// (pushdownKey, collectionReadKey), how a constant reference resolves once
// every declaration is scanned (pushdownKey.resolve), and how the set is
// recorded and asked about (recordAppliedPushdownKey, HasAppliedPushdownRead).
// The reads themselves are classified in scanner_pushdown_reads.go.

// pushdownKey is a pushdown read's key as its call site names it: directly
// (a string literal collection, a typed reader's value type name) or through
// a constant reference whose type-checked object is captured while the
// file's type info is at hand.
type pushdownKey struct {
	value     string       // the key itself: a string literal or a type name
	constName string       // constant reference: the bare identifier or Sel name
	obj       types.Object // the reference's type-checked object; nil without type info
}

// resolve returns the key: its own value, or the referenced constant's. A
// reference that resolves to nothing (a variable, an unscanned constant)
// yields no key: a key must be a real collection name or type name.
func (k pushdownKey) resolve(reg *CQRSRegistry) (string, bool) {
	if k.value != "" {
		return k.value, true
	}

	if k.constName == "" || isTypedVariable(k.obj) {
		return "", false
	}

	value := resolveConstRef(reg, k.constName, k.obj)

	return value, value != ""
}

// collectionReadKey classifies a read's collection argument: a string
// literal is the key itself; a constant reference (bare, package-qualified,
// or under a string(...) conversion) awaits the constant tables; anything
// else names no key.
func collectionReadKey(gf *GoFile, expr ast.Expr) (pushdownKey, bool) {
	switch e := unwrapIdConversions(gf, expr).(type) {
	case *ast.BasicLit:
		if value := StringLit(e); value != "" {
			return pushdownKey{value: value}, true
		}
	case *ast.Ident:
		return constReadKey(gf, e.Name, e), true
	case *ast.SelectorExpr:
		return constReadKey(gf, e.Sel.Name, e.Sel), true
	}

	return pushdownKey{}, false
}

// constReadKey records a constant reference together with its type-checked
// object, which tells the resolver a variable from a constant.
func constReadKey(gf *GoFile, name string, ident *ast.Ident) pushdownKey {
	key := pushdownKey{constName: name}
	if gf.Pkg != nil && gf.Pkg.TypesInfo != nil {
		key.obj = gf.Pkg.TypesInfo.Uses[ident]
	}

	return key
}

// declarationCollectionKey returns the pushdown key a Query declaration's
// collection argument names (see collectionReadKey); a declaration without
// arguments names none.
func declarationCollectionKey(gf *GoFile, args []ast.Expr) pushdownKey {
	if len(args) == 0 {
		return pushdownKey{}
	}

	key, _ := collectionReadKey(gf, args[0])

	return key
}

// HasAppliedPushdownRead reports whether a declared Query has at least one
// read site that applies a sort or filter: an AppliedPushdownKeys entry
// equals the declaration's result type name, its collection, or the value of
// its collection constant. The pushdown credit and the dead-configuration
// rule both ask this, so they cannot disagree on what "applied" means.
func (r *CQRSRegistry) HasAppliedPushdownRead(query QueryDeclInfo) bool {
	if r.AppliedPushdownKeys[query.ResultType] || r.AppliedPushdownKeys[query.Collection] {
		return true
	}

	collection, ok := query.collectionKey.resolve(r)

	return ok && r.AppliedPushdownKeys[collection]
}

// recordAppliedPushdownKey adds key to AppliedPushdownKeys, creating the map
// on first use (a hand-built registry starts without one).
func (r *CQRSRegistry) recordAppliedPushdownKey(key string) {
	if r.AppliedPushdownKeys == nil {
		r.AppliedPushdownKeys = make(map[string]bool)
	}

	r.AppliedPushdownKeys[key] = true
}
