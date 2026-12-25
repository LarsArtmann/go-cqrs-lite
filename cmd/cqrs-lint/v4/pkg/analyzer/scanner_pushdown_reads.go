package analyzer

import (
	"go/ast"
	"go/types"
)

// findCollectionArgIndex is the system.Find argument carrying the collection
// name: Find[R](ctx, sys, name, opts...). The options follow it.
const findCollectionArgIndex = 2

// findOptionArgStart is the first system.Find argument that carries options.
const findOptionArgStart = 3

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

// scanAppliedPushdownRead records call when it is a read site that APPLIES
// a pushdown: a system.Find passing system.OrderBy or system.Where (keyed
// by its collection), or a metaengine.TypedReader method passing
// metaengine.WithSort, WithSortColumns or WithFilter (keyed by the reader's
// value type name), the evidence ResolveAppliedPushdownReads publishes as
// Registry.AppliedPushdownKeys. A read that applies none here but spreads a
// parameter of its enclosing function is a parametrized read
// (scanParametrizedPushdownRead); every call is kept as a possible call site.
func scanAppliedPushdownRead(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	reg := ctx.Registry
	reg.recordPushdownCallSite(gf, call)

	read, ok := appliedFindRead(gf, call)
	if !ok {
		read, ok = appliedReaderRead(gf, call)
	}

	if !ok {
		scanParametrizedPushdownRead(ctx, gf, call)
		return
	}

	reg.pendingAppliedPushdownReads = append(reg.pendingAppliedPushdownReads, read)
}

// appliedFindRead classifies a system.Find[R](ctx, sys, collection, opts...)
// call whose options call OrderBy or Where: an applied pushdown read keyed
// by its collection. Find is package-qualified and generic, so its Fun is an
// IndexExpr or an IndexListExpr and another package's Find never matches. A
// collection the call site does not name (a variable, a call) yields no key.
func appliedFindRead(gf *GoFile, call *ast.CallExpr) (pushdownKey, bool) {
	if !isSystemFindCall(gf, call) || len(call.Args) <= findCollectionArgIndex ||
		!appliesFindPushdown(gf, call) {
		return pushdownKey{}, false
	}

	return collectionReadKey(gf, call.Args[findCollectionArgIndex])
}

// isSystemFindCall reports whether call instantiates the system package's
// projection read: a generic instantiation of a Find selector whose
// qualifier resolves to the system package; a plain Find never matches.
func isSystemFindCall(gf *GoFile, call *ast.CallExpr) bool {
	switch call.Fun.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
	default:
		return false
	}

	sel, ok := SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "Find" {
		return false
	}

	return IsQualifierFor(gf, sel, "go-cqrs-lite/system")
}

// appliesFindPushdown reports whether one of the Find options is a call to
// OrderBy or Where, passed directly or spread in from a slice the enclosing
// function builds itself (opts...). Only the system package builds a
// FindOption, so the option is matched by name.
func appliesFindPushdown(gf *GoFile, call *ast.CallExpr) bool {
	for i := findOptionArgStart; i < len(call.Args); i++ {
		if optionArgOrSpread(gf, call, i, findOptionCall) {
			return true
		}
	}

	return false
}

// findOptionCall reports whether call builds a Find option that applies a
// pushdown: an OrderBy or a Where. Only the system package builds a
// FindOption, so the option is matched by name alone.
func findOptionCall(_ *GoFile, call *ast.CallExpr) bool {
	sel, ok := SelectorFromExpr(call.Fun)

	return ok && findPushdownOptionName(sel.Sel.Name)
}

// findPushdownOptionName reports whether name is a Find option that applies
// a pushdown: a sort order or an equality filter.
func findPushdownOptionName(name string) bool {
	return name == "OrderBy" || name == "Where"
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

// appliedReaderRead classifies a metaengine.TypedReader[V] read method whose
// arguments call metaengine.WithSort, WithSortColumns or WithFilter: an
// applied pushdown read keyed by the type name of V, since a reader binds
// its collection at NewReader and not at the read. The receiver's static
// type comes from the type checker; without it the call is skipped rather
// than guessed from the method name (rows.Scan and friends share it).
func appliedReaderRead(gf *GoFile, call *ast.CallExpr) (pushdownKey, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !typedReaderReadName(sel.Sel.Name) || !appliesReaderPushdown(gf, call) {
		return pushdownKey{}, false
	}

	value := typedReaderValueTypeName(gf, sel.X)

	return pushdownKey{value: value}, value != ""
}

// typedReaderReadName reports whether name is a metaengine.TypedReader
// method that reads rows through scan options (point lookups and the
// WithPrefetch/Explain helpers take none).
func typedReaderReadName(name string) bool {
	switch name {
	case "Scan", "ScanPage", "Distinct", "GroupBy",
		"GroupedCount", "GroupedSum", "GroupedMin", "GroupedMax", "GroupedAvg",
		"MultiAggregate", "MultiGroupedAggregate",
		"Count", "Sum", "Min", "Max", "Avg":
		return true
	}

	return false
}

// appliesReaderPushdown reports whether one of the call's arguments is a
// call to metaengine.WithSort, WithSortColumns or WithFilter: passed
// directly, or spread in from a slice the enclosing function builds itself
// (opts...). A spread of anything else (a parameter, a field, a
// package-level variable, a call result) is not an argument and does not
// count.
func appliesReaderPushdown(gf *GoFile, call *ast.CallExpr) bool {
	for i := range call.Args {
		if optionArgOrSpread(gf, call, i, readerOptionCall) {
			return true
		}
	}

	return false
}

// readerOptionCall reports whether call builds a scan option that applies a
// pushdown: a metaengine WithSort, WithSortColumns or WithFilter.
func readerOptionCall(gf *GoFile, call *ast.CallExpr) bool {
	sel, ok := SelectorFromExpr(call.Fun)

	return ok && readerPushdownOptionName(sel.Sel.Name) &&
		IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine")
}

// readerPushdownOptionName reports whether name is a scan option that
// applies a pushdown: a sort or a filter.
func readerPushdownOptionName(name string) bool {
	switch name {
	case "WithSort", "WithSortColumns", "WithFilter":
		return true
	}

	return false
}

// typedReaderValueTypeName returns the type name of V for a receiver whose
// static type is metaengine.TypedReader[V] (value or pointer, alias
// unwrapped), or "" when the type checker cannot place it so.
func typedReaderValueTypeName(gf *GoFile, recv ast.Expr) string {
	if gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return ""
	}

	reader, ok := namedTypeOf(gf.Pkg.TypesInfo.TypeOf(recv))
	if !ok || !isMetaengineTypedReader(reader) || reader.TypeArgs().Len() != 1 {
		return ""
	}

	return typeArgName(reader.TypeArgs().At(0))
}

// typeArgName returns the type name of a reader's value type argument
// (TaskView, *TaskView and pkg.Row all give "Row"); an unnamed type
// (struct{...}, []string) gives "".
func typeArgName(t types.Type) string {
	named, ok := namedTypeOf(t)
	if !ok {
		return ""
	}

	return named.Obj().Name()
}

// namedTypeOf strips aliases and one pointer layer from t and returns the
// named type it bottoms out at.
func namedTypeOf(t types.Type) (*types.Named, bool) {
	if t == nil {
		return nil, false
	}

	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}

	named, ok := t.(*types.Named)

	return named, ok
}

// isMetaengineTypedReader reports whether named is the metaengine module's
// TypedReader: a consumer's own look-alike of the same name is not one.
func isMetaengineTypedReader(named *types.Named) bool {
	obj := named.Obj()

	return obj != nil && obj.Name() == "TypedReader" && obj.Pkg() != nil &&
		PathContainsFragment(obj.Pkg().Path(), "go-cqrs-lite/metaengine")
}

// ResolveAppliedPushdownReads resolves every applied pushdown read site
// recorded during the scan into Registry.AppliedPushdownKeys, then replays
// the call sites of the parametrized reads. Must run AFTER all files are
// scanned and after ResolveEmittedEventTypeConsts expanded the alias chains:
// a collection constant usually lives in another file or package, scanned
// after the read. Idempotent.
func ResolveAppliedPushdownReads(reg *CQRSRegistry) {
	for _, read := range reg.pendingAppliedPushdownReads {
		if key, ok := read.resolve(reg); ok {
			reg.recordAppliedPushdownKey(key)
		}
	}

	reg.pendingAppliedPushdownReads = nil
	resolveParametrizedPushdownReads(reg)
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

// metaenginePushdownAdopted reports whether pushdown is adopted: the module
// declares FilterOnField/SortOnField AND at least one declared Query has a
// read site that applies its sort or filter. A declaration no read applies
// is dead configuration (the application sorts or filters in Go and the
// planned index is never used) and earns no credit.
func metaenginePushdownAdopted(declared bool, reg *CQRSRegistry) bool {
	if !declared {
		return false
	}

	for _, query := range reg.MetaengineQueries {
		if reg.HasAppliedPushdownRead(query) {
			return true
		}
	}

	return false
}
