package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A parametrized pushdown read is a read whose options come from a parameter
// of the function it sits in: the helper takes the option slice and spreads
// it into the read, so inside the helper the spread is unknown and only the
// helper's CALL sites say whether a sort or filter is applied:
//
//	func (s *OwnershipService) heldWhere(ctx context.Context, opts []metaengine.ScanOption) ([]View, error) {
//		return s.reader().Scan(ctx, append(
//			[]metaengine.ScanOption{metaengine.WithLimit(0)}, opts...,
//		)...)
//	}
//
//	// the caller applies the filter:
//	ids, err := s.heldWhere(ctx, []metaengine.ScanOption{metaengine.WithFilter("OwnerPartyID", metaengine.FilterEq, partyID)})
//
// The scan registers the read under the enclosing function's key, the emit
// helpers' key (emitHelperKey: a package-level function by its name, a method
// by "ReceiverType.method", pointer and value receiver alike), together with
// the parameter's index and the read's own pushdown key. After all files are
// scanned, ResolveAppliedPushdownReads replays every recorded call site (see
// paramHelperCallKey for how a callee is matched) and keys the read when the
// argument at the parameter's index carries a pushdown option.
//
// One level only: the argument is never followed through another helper, a
// caller passing its own parameter on stays unknown, and so does a variadic
// parameter (opts ...ScanOption forwards single options, a different shape).

// parametrizedPushdownRead is one read whose options come from a slice
// parameter of its enclosing function.
type parametrizedPushdownRead struct {
	paramIndex int         // the option slice's position in the helper's parameter list
	key        pushdownKey // the read's key: its collection or its value type name
	reader     bool        // a typed reader read (metaengine option names); false: a system.Find read
}

// pushdownCallSite is one call with arguments seen during the scan: a helper
// may be declared in a file scanned after its callers, so every candidate
// call site waits in the registry for the post-pass.
type pushdownCallSite struct {
	gf   *GoFile
	call *ast.CallExpr
}

// pushdownReadShape is a read as the parametrized scan classifies it.
type pushdownReadShape struct {
	key      pushdownKey
	reader   bool
	argStart int // the first of the call's arguments that carries options
}

// scanParametrizedPushdownRead registers a parametrized pushdown read when
// call is a system.Find or a typed reader read whose options spread, directly
// or inside an append container, a slice parameter of the enclosing function
// (or method). A read with no enclosing declaration, a method on an unnamed
// receiver type, or a spread that names no parameter of the enclosing
// function registers nothing.
func scanParametrizedPushdownRead(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	shape, ok := parametrizableRead(gf, call)
	if !ok {
		return
	}

	fn := enclosingFuncDecl(gf, call.Pos())
	if fn == nil || emitHelperKey(fn) == "" {
		return
	}

	for _, idx := range spreadParamIndexes(gf, fn, call, shape.argStart) {
		ctx.Registry.recordParametrizedPushdownRead(emitHelperKey(fn), parametrizedPushdownRead{
			paramIndex: idx, key: shape.key, reader: shape.reader,
		})
	}
}

// parametrizableRead classifies call as a read whose options a parameter
// could feed: the classification of appliedFindRead and appliedReaderRead
// minus the demand that the options apply a pushdown at this site. A
// system.Find[R](ctx, sys, collection, opts...) is keyed by its collection
// (options from the fourth argument), a metaengine.TypedReader read method by
// its value type name (every argument).
func parametrizableRead(gf *GoFile, call *ast.CallExpr) (pushdownReadShape, bool) {
	if isSystemFindCall(gf, call) && len(call.Args) > findCollectionArgIndex {
		key, ok := collectionReadKey(gf, call.Args[findCollectionArgIndex])

		return pushdownReadShape{key: key, argStart: findOptionArgStart}, ok
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !typedReaderReadName(sel.Sel.Name) {
		return pushdownReadShape{}, false
	}

	value := typedReaderValueTypeName(gf, sel.X)

	return pushdownReadShape{key: pushdownKey{value: value}, reader: true}, value != ""
}

// spreadParamIndexes returns the positions, in the parameter list of fn, of
// the slice parameters that the read's option arguments spread in. A spread
// of anything but a parameter of fn (a local, a field) and a variadic
// parameter are not among them.
func spreadParamIndexes(gf *GoFile, fn *ast.FuncDecl, call *ast.CallExpr, argStart int) []int {
	var indexes []int

	for i := argStart; i < len(call.Args); i++ {
		last := i == len(call.Args)-1 && call.Ellipsis != token.NoPos
		for _, ident := range spreadOptionIdents(call.Args[i], last) {
			if idx := optionSliceParamIndex(gf, fn, ident); idx >= 0 {
				indexes = append(indexes, idx)
			}
		}
	}

	return indexes
}

// optionSliceParamIndex returns the position of the parameter that ident
// names in fn's parameter list, or -1 when ident is not one of fn's
// parameters or is the variadic one (opts ...ScanOption forwards single
// options: a different shape, which stays unknown).
func optionSliceParamIndex(gf *GoFile, fn *ast.FuncDecl, ident *ast.Ident) int {
	idx := 0

	for _, field := range fn.Type.Params.List {
		_, variadic := field.Type.(*ast.Ellipsis)
		for _, name := range field.Names {
			if name.Name == ident.Name && namesSameObject(gf, name, ident) && !variadic {
				return idx
			}

			idx++
		}

		if len(field.Names) == 0 {
			idx++
		}
	}

	return -1
}

// namesSameObject reports whether ident refers to the parameter name. Without
// type information (a syntax-only load) the names alone decide; with it, the
// type checker's objects must be the same, so a local of an inner block that
// shadows the parameter is not mistaken for it.
func namesSameObject(gf *GoFile, name, ident *ast.Ident) bool {
	if gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return true
	}

	def, use := gf.Pkg.TypesInfo.Defs[name], gf.Pkg.TypesInfo.Uses[ident]

	return def == nil || use == nil || def == use
}

// enclosingFuncDecl returns the function or method declaration whose body
// contains pos, or nil for a read outside every declaration (a package-level
// initializer).
func enclosingFuncDecl(gf *GoFile, pos token.Pos) *ast.FuncDecl {
	if gf == nil || gf.AST == nil {
		return nil
	}

	for _, decl := range gf.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Body != nil && fn.Body.Pos() <= pos && pos < fn.Body.End() {
			return fn
		}
	}

	return nil
}

// recordParametrizedPushdownRead adds read to the helper's parametrized
// reads, creating the table on first use (a hand-built registry starts
// without one).
func (r *CQRSRegistry) recordParametrizedPushdownRead(helperKey string, read parametrizedPushdownRead) {
	if r.parametrizedPushdownReads == nil {
		r.parametrizedPushdownReads = make(map[string][]parametrizedPushdownRead)
	}

	r.parametrizedPushdownReads[helperKey] = append(r.parametrizedPushdownReads[helperKey], read)
}

// recordPushdownCallSite remembers call as a possible call site of a
// parametrized-read helper: only a call with arguments and a nameable callee
// (a function, a method, a generic instantiation) can be one.
func (r *CQRSRegistry) recordPushdownCallSite(gf *GoFile, call *ast.CallExpr) {
	if len(call.Args) == 0 || calleeBaseName(call.Fun) == "" {
		return
	}

	r.pendingPushdownCallSites = append(r.pendingPushdownCallSites, pushdownCallSite{gf: gf, call: call})
}

// resolveParametrizedPushdownReads replays every call site recorded during
// the scan against the parametrized reads: the argument a call passes at the
// helper's option parameter is examined with the read's own option
// predicates, and a pushdown option found there keys the read like a read
// applying it directly. A call of no parametrized-read helper, or an
// argument without a pushdown option, records nothing. Drains the call
// sites, so a second run replays nothing.
func resolveParametrizedPushdownReads(reg *CQRSRegistry) {
	sites := reg.pendingPushdownCallSites
	reg.pendingPushdownCallSites = nil

	if len(reg.parametrizedPushdownReads) == 0 {
		return
	}

	for _, site := range sites {
		helperKey, ok := paramHelperCallKey(site.gf, site.call, reg.parametrizedPushdownReads)
		if !ok {
			continue
		}

		for _, read := range reg.parametrizedPushdownReads[helperKey] {
			recordParametrizedPushdownCall(reg, site, read)
		}
	}
}

// recordParametrizedPushdownCall keys the parametrized read when the call
// site's argument at its parameter's index applies a pushdown.
func recordParametrizedPushdownCall(reg *CQRSRegistry, site pushdownCallSite, read parametrizedPushdownRead) {
	if read.paramIndex >= len(site.call.Args) {
		return
	}

	applies := pushdownOptionCheck(read.reader)
	if !callSiteArgAppliesPushdown(site.gf, site.call.Args[read.paramIndex], applies) {
		return
	}

	if key, ok := read.key.resolve(reg); ok {
		reg.recordAppliedPushdownKey(key)
	}
}

// pushdownOptionCheck returns the option predicate of the read's kind: the
// typed reader's (metaengine.WithSort, WithSortColumns, WithFilter) or
// system.Find's (OrderBy, Where).
func pushdownOptionCheck(reader bool) spreadOptionCheck {
	if reader {
		return readerOptionCall
	}

	return findOptionCall
}

// callSiteArgAppliesPushdown reports whether the argument a caller passes
// for the helper's option slice carries a pushdown option: a slice literal,
// an append container or a direct option call (any spread flag, which only
// an identifier uses), or an identifier the caller's body builds, spread or
// not: a slice parameter takes the slice itself. A parameter of the caller
// names nothing its body builds, so it stays unknown.
func callSiteArgAppliesPushdown(gf *GoFile, expr ast.Expr, applies spreadOptionCheck) bool {
	if ident, ok := expr.(*ast.Ident); ok {
		return spreadIdentAppliesPushdown(gf, ident, applies, 0)
	}

	return containerArgumentAppliesPushdown(gf, expr, true, applies, 0)
}

// paramHelperCallKey resolves the key of the parametrized-read function that
// call calls, by the mechanism of emitHelperCallParamIndex
// (ResolveHelperEmitCalls):
//
//   - helper(...), pkg.helper(...), helper[T](...): a package-level function
//     helper, matched by name like every name-keyed table here (cross-package
//     collisions are a documented limitation).
//   - recv.helper(...): a method helper, matched by receiver type AND method
//     name through the type checker's selection for the call. Never by name
//     alone: a method of the same name on another receiver type, a call
//     through an interface-typed value and a method expression record
//     nothing.
//   - Without type information (a syntax-only load) a receiver cannot be
//     typed, so only the name match of a function helper remains.
func paramHelperCallKey(
	gf *GoFile,
	call *ast.CallExpr,
	table map[string][]parametrizedPushdownRead,
) (string, bool) {
	if sel, ok := SelectorFromExpr(unparenExpr(call.Fun)); ok {
		return selectorParamHelperKey(gf, sel, table)
	}

	name := calleeBaseName(call.Fun)
	_, found := table[name]

	return name, found
}

// selectorParamHelperKey matches a selector call (pkg.helper(...) or
// recv.helper(...)) against the parametrized reads, like
// selectorHelperParamIndex matches it against the emit helpers.
func selectorParamHelperKey(
	gf *GoFile,
	sel *ast.SelectorExpr,
	table map[string][]parametrizedPushdownRead,
) (string, bool) {
	if gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil || gf.Pkg.TypesInfo.Selections == nil {
		_, found := table[sel.Sel.Name]

		return sel.Sel.Name, found
	}

	info := gf.Pkg.TypesInfo

	if selection, ok := info.Selections[sel]; ok && selection.Kind() != types.FieldVal {
		// A method expression passes the receiver as its first argument, so
		// the helper's parameter positions do not apply to it.
		if selection.Kind() == types.MethodExpr {
			return "", false
		}

		key := methodHelperKey(selection.Obj())
		_, found := table[key]

		return key, found
	}

	if info.Uses[sel.Sel] == nil {
		return "", false
	}

	_, found := table[sel.Sel.Name]

	return sel.Sel.Name, found
}
