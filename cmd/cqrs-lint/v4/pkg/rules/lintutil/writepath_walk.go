package lintutil

import (
	"cmp"
	"go/ast"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// writePathResolver analyses the functions of one file against the cached
// dispatch-wrapper and read-accessor sets.
type writePathResolver struct {
	gf        *analyzer.GoFile
	wrappers  funcSet
	accessors funcSet
}

// analyzeFunc computes the write path of one function or function literal.
func (r *writePathResolver) analyzeFunc(unit funcUnit) WritePath {
	walk := r.walk(unit.body)
	path := WritePath{
		Name:       unit.name,
		IsHandler:  isHTTPHandlerParams(r.gf, unit.params),
		Body:       unit.body,
		Dispatches: walk.dispatches,
		Pos:        unit.pos,
	}

	for _, binding := range walk.reads {
		path.Reads = append(path.Reads, walk.readSite(binding))
	}

	slices.SortStableFunc(path.Dispatches, func(a, b DispatchSite) int { return cmp.Compare(a.Pos, b.Pos) })
	slices.SortStableFunc(path.Reads, func(a, b ReadSite) int { return cmp.Compare(a.Pos, b.Pos) })

	return path
}

// walk collects the sites and variable occurrences of one function body.
func (r *writePathResolver) walk(body *ast.BlockStmt) *bodyWalk {
	walk := &bodyWalk{gf: r.gf, wrappers: r.wrappers, accessors: r.accessors}
	ast.Inspect(body, walk.visit)

	return walk
}

// bodyWalk collects, in one pass over a function body, the dispatch and
// read sites and every variable occurrence, with the context needed to
// classify the occurrences afterwards. Closures inside the body are not
// walked: their sites are not the enclosing function's, and their returns
// are not exits of it.
type bodyWalk struct {
	gf          *analyzer.GoFile
	wrappers    funcSet
	accessors   funcSet
	ancestors   []ast.Node
	loopDepth   int
	cmdDepth    int
	dispatches  []DispatchSite
	reads       []*readBinding
	occurrences []identUse
	errChecks   []errCheck
	aliases     []varAlias
}

// visit is the ast.Inspect callback: it records a node on the way in and
// pops it from the ancestor stack on the way out.
func (w *bodyWalk) visit(n ast.Node) bool {
	if n == nil {
		w.leave()

		return true
	}

	if !w.enter(n) {
		return false
	}

	w.ancestors = append(w.ancestors, n)

	return true
}

// enter records what a node about to be visited contributes and reports
// whether its children are walked.
func (w *bodyWalk) enter(n ast.Node) bool {
	switch node := n.(type) {
	case *ast.FuncLit:
		return false
	case *ast.RangeStmt:
		w.loopDepth++
		w.bindAliases(node)
	case *ast.ForStmt:
		w.loopDepth++
	case *ast.CompositeLit:
		if isCommandLiteralType(node.Type) {
			w.cmdDepth++
		}
	case *ast.CallExpr:
		w.visitCall(node)
	case *ast.Ident:
		w.visitIdent(node)
	case *ast.IfStmt:
		w.visitIf(node)
	}

	return true
}

// leave pops the node whose children were just visited.
func (w *bodyWalk) leave() {
	last := len(w.ancestors) - 1
	node := w.ancestors[last]
	w.ancestors = w.ancestors[:last]

	switch typed := node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		w.loopDepth--
	case *ast.CompositeLit:
		if isCommandLiteralType(typed.Type) {
			w.cmdDepth--
		}
	}
}

// visitCall records call as a dispatch site and as a read site. A call can
// be both: metaengine.Execute is a read API and, off its qualifier, counts
// as a dispatch surface.
func (w *bodyWalk) visitCall(call *ast.CallExpr) {
	site, dispatch := w.dispatchSite(call)
	if dispatch {
		site.InLoop = w.loopDepth > 0
		w.dispatches = append(w.dispatches, site)
	}

	if binding, read := w.bindRead(call); read {
		w.reads = append(w.reads, binding)
	}
}

// bindRead recognises call as a read site, a direct read API call or a call
// to a read accessor by qualified identity, and records the variables it
// assigns.
func (w *bodyWalk) bindRead(call *ast.CallExpr) (*readBinding, bool) {
	name, sel, ok := callCallee(call)
	if !ok {
		return nil, false
	}

	if !isDirectReadCall(w.gf, call) && !w.readsThroughAccessor(call) {
		return nil, false
	}

	binding := &readBinding{site: ReadSite{Callee: name, Pos: call.Pos()}}
	if sel != nil && isDirectSystemFind(w.gf, sel) {
		binding.site.FindArgs = findArgsOf(call)
	}

	w.bindResults(call, binding)

	return binding, true
}

// readsThroughAccessor reports whether call invokes a read accessor of the
// module. A call named after a dispatch method never does, whatever a
// same-named function does elsewhere and whichever dispatcher takes it: a
// command Dispatch hands a command over, and a query Dispatch is a read,
// but not a projection read (see isQueryDispatchCall).
func (w *bodyWalk) readsThroughAccessor(call *ast.CallExpr) bool {
	if isQueryDispatchCall(w.gf, call) || isDispatchMethodCall(w.gf, call) {
		return false
	}

	return w.accessors.holds(resolveCall(w.gf, call))
}

// bindResults records the variables the assignment around call receives,
// split into result variables and the error variable.
func (w *bodyWalk) bindResults(call *ast.CallExpr, binding *readBinding) {
	for _, ident := range assignedIdents(w.parent(), call) {
		if ident.Name == "_" {
			continue
		}

		key, ok := varKeyOf(w.gf, ident)
		if !ok {
			continue
		}

		if isErrorIdent(w.gf, ident) {
			binding.errKey, binding.hasErr = key, true

			continue
		}

		binding.results = append(binding.results, key)
	}
}

// visitIdent records a variable occurrence with its context.
func (w *bodyWalk) visitIdent(ident *ast.Ident) {
	if ident.Name == "_" {
		return
	}

	key, ok := varKeyOf(w.gf, ident)
	if !ok {
		return
	}

	w.occurrences = append(w.occurrences, identUse{
		key:      key,
		pos:      ident.Pos(),
		condOf:   condOwner(w.ancestors, ident),
		write:    isWriteIdent(w.parent(), ident),
		inCmdLit: w.cmdDepth > 0,
	})
}

// visitIf records an `if x != nil` statement together with the variable x.
func (w *bodyWalk) visitIf(node *ast.IfStmt) {
	ident := nilComparedIdent(node.Cond)
	if ident == nil {
		return
	}

	key, ok := varKeyOf(w.gf, ident)
	if !ok {
		return
	}

	w.errChecks = append(w.errChecks, errCheck{stmt: node, condPos: node.Cond.Pos(), key: key})
}

// bindAliases records the loop variables of a range statement whose
// expression reads a variable (items) or a field chain rooted at one
// (view.Items); their occurrences count as uses of that variable.
func (w *bodyWalk) bindAliases(node *ast.RangeStmt) {
	root, ok := rangeRoot(w.gf, node.X)
	if !ok {
		return
	}

	for _, ident := range rangeVars(node) {
		if ident == nil || ident.Name == "_" {
			continue
		}

		if key, resolves := varKeyOf(w.gf, ident); resolves {
			w.aliases = append(w.aliases, varAlias{key: key, root: root, pos: ident.Pos()})
		}
	}
}

// rangeVars returns the key and value variables of a range statement that
// are plain identifiers.
func rangeVars(node *ast.RangeStmt) []*ast.Ident {
	return lhsIdents([]ast.Expr{node.Key, node.Value})
}

// rangeRoot returns the variable at the root of a range expression.
func rangeRoot(gf *analyzer.GoFile, expr ast.Expr) (varKey, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return varKeyOf(gf, e)
	case *ast.SelectorExpr:
		return rangeRoot(gf, e.X)
	}

	return varKey{}, false
}

// parent returns the node directly enclosing the node being visited.
func (w *bodyWalk) parent() ast.Node {
	if len(w.ancestors) == 0 {
		return nil
	}

	return w.ancestors[len(w.ancestors)-1]
}

// condOwner returns the if statement whose condition holds ident, if any.
func condOwner(ancestors []ast.Node, ident *ast.Ident) *ast.IfStmt {
	for _, node := range slices.Backward(ancestors) {
		ifStmt, ok := node.(*ast.IfStmt)
		if !ok {
			continue
		}

		if ifStmt.Cond != nil && ifStmt.Cond.Pos() <= ident.Pos() && ident.End() <= ifStmt.Cond.End() {
			return ifStmt
		}

		return nil
	}

	return nil
}

// assignedIdents returns the identifiers on the left side of the := or =
// that receives call (the names of a var spec count as well). A multi-value
// call assigns every left-hand side; otherwise only the one at its index.
func assignedIdents(parent ast.Node, call *ast.CallExpr) []*ast.Ident {
	switch assign := parent.(type) {
	case *ast.AssignStmt:
		if len(assign.Rhs) == 1 {
			return lhsIdents(assign.Lhs)
		}

		for i, rhs := range assign.Rhs {
			if rhs == call && i < len(assign.Lhs) {
				return lhsIdents([]ast.Expr{assign.Lhs[i]})
			}
		}
	case *ast.ValueSpec:
		if len(assign.Values) == 1 {
			return assign.Names
		}

		for i, value := range assign.Values {
			if value == call && i < len(assign.Names) {
				return []*ast.Ident{assign.Names[i]}
			}
		}
	}

	return nil
}

// lhsIdents returns the plain identifiers among assignment targets.
func lhsIdents(exprs []ast.Expr) []*ast.Ident {
	var idents []*ast.Ident

	for _, expr := range exprs {
		if ident, ok := expr.(*ast.Ident); ok {
			idents = append(idents, ident)
		}
	}

	return idents
}
