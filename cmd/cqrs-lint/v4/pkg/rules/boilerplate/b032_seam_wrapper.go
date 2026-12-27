package boilerplate

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// maxWrapperDepth is how many wrapper functions the skip rule follows
// between the command.New site and the seam: a wrapper, or a wrapper of a
// wrapper. A third level does not count (a documented limit).
const maxWrapperDepth = 2

// wrapperAnalyzer answers, per package, whether a function declared there
// reaches the declared seam: its body calls the seam, or calls a wrapper
// that does within maxWrapperDepth, and it hands commands to nothing else
// (every dispatch site the write-path resolver finds in it goes through the
// seam or such a wrapper). Verdicts are memoized per remaining depth.
type wrapperAnalyzer struct {
	ctx      *analyzer.AnalysisContext
	seam     analyzer.DispatchSeam
	decls    map[string]map[analyzer.FuncKey][]funcDecl
	verdicts map[wrapperKey]bool
	visiting map[wrapperKey]bool // keyed with depth 0: the chain under evaluation
}

// wrapperKey identifies a verdict: the declaration and the wrapper depth
// still allowed below it.
type wrapperKey struct {
	pkgPath string
	key     analyzer.FuncKey
	depth   int
}

// funcDecl is a declared function with the file it lives in.
type funcDecl struct {
	gf *analyzer.GoFile
	fn *ast.FuncDecl
}

// newWrapperAnalyzer returns the wrapper analyzer of a run.
func newWrapperAnalyzer(ctx *analyzer.AnalysisContext, seam analyzer.DispatchSeam) *wrapperAnalyzer {
	return &wrapperAnalyzer{
		ctx:      ctx,
		seam:     seam,
		decls:    map[string]map[analyzer.FuncKey][]funcDecl{},
		verdicts: map[wrapperKey]bool{},
		visiting: map[wrapperKey]bool{},
	}
}

// callReachesSeam reports whether call invokes a function of gf's own
// package whose body reaches the seam: the wrapper hop of the skip rule.
func (w *wrapperAnalyzer) callReachesSeam(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	key, ok := analyzer.SamePackageCallee(gf, call)
	if !ok {
		return false
	}

	return w.reachesSeam(gf.Pkg.PkgPath, key, 1)
}

// reachesSeam reports whether the function key of pkgPath reaches the seam
// with depth wrapper levels already used below the command.New site. A
// chain that closes on itself reaches nothing.
func (w *wrapperAnalyzer) reachesSeam(pkgPath string, key analyzer.FuncKey, depth int) bool {
	if depth > maxWrapperDepth {
		return false
	}

	k := wrapperKey{pkgPath: pkgPath, key: key, depth: depth}
	if verdict, memoized := w.verdicts[k]; memoized {
		return verdict
	}

	if w.visiting[w.chainKey(pkgPath, key)] {
		return false
	}

	w.visiting[w.chainKey(pkgPath, key)] = true
	defer delete(w.visiting, w.chainKey(pkgPath, key))

	verdict := w.declarationsReachSeam(pkgPath, key, depth)
	w.verdicts[k] = verdict

	return verdict
}

// declarationsReachSeam evaluates every declaration matching key (one, or
// every same-named method when the receiver type is unknown); all of them
// must reach the seam, none may exist, then nothing does.
func (w *wrapperAnalyzer) declarationsReachSeam(pkgPath string, key analyzer.FuncKey, depth int) bool {
	matches := w.packageDecls(pkgPath)[key]
	if key.Receiver == analyzer.AnyReceiver {
		matches = w.anyReceiverDecls(pkgPath, key.Name)
	}

	if len(matches) == 0 {
		return false
	}

	for _, decl := range matches {
		if !w.bodyReachesSeam(pkgPath, decl, depth) {
			return false
		}
	}

	return true
}

// anyReceiverDecls returns every method named name of pkgPath.
func (w *wrapperAnalyzer) anyReceiverDecls(pkgPath, name string) []funcDecl {
	var matches []funcDecl

	for key, decls := range w.packageDecls(pkgPath) {
		if key.Receiver != "" && key.Name == name {
			matches = append(matches, decls...)
		}
	}

	return matches
}

// bodyReachesSeam reports whether decl's body calls the seam, or a wrapper
// that reaches it at the next depth, and dispatches through nothing else.
func (w *wrapperAnalyzer) bodyReachesSeam(pkgPath string, decl funcDecl, depth int) bool {
	if decl.fn.Body == nil {
		return false
	}

	reached := false

	ast.Inspect(decl.fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if reached {
			return false
		}

		if analyzer.CallTargetsSeam(decl.gf, call, w.seam) {
			reached = true

			return false
		}

		if callee, isSame := analyzer.SamePackageCallee(decl.gf, call); isSame {
			reached = w.reachesSeam(pkgPath, callee, depth+1)
		}

		return !reached
	})

	return reached && w.dispatchesNothingElse(pkgPath, decl, depth)
}

// dispatchesNothingElse reports whether every dispatch site the write-path
// resolver finds in decl goes through the seam or a wrapper reaching it;
// a wrapper that also hands commands to another dispatcher does not count.
func (w *wrapperAnalyzer) dispatchesNothingElse(pkgPath string, decl funcDecl, depth int) bool {
	for _, path := range lintutil.AnalyzeWritePaths(w.ctx, decl.gf) {
		if path.Body != decl.fn.Body {
			continue
		}

		for _, site := range path.Dispatches {
			if !w.siteReachesSeam(pkgPath, decl, site.Pos, depth) {
				return false
			}
		}
	}

	return true
}

// siteReachesSeam classifies one dispatch site of decl at pos.
func (w *wrapperAnalyzer) siteReachesSeam(pkgPath string, decl funcDecl, pos token.Pos, depth int) bool {
	call := callAtPos(decl.fn.Body, pos)
	if call == nil || analyzer.CallTargetsSeam(decl.gf, call, w.seam) {
		return call != nil
	}

	callee, ok := analyzer.SamePackageCallee(decl.gf, call)
	if !ok {
		return false
	}

	// A wrapper calling itself is the chain under evaluation, not a detour
	// to another dispatcher.
	return w.visiting[w.chainKey(pkgPath, callee)] || w.reachesSeam(pkgPath, callee, depth+1)
}

// chainKey is the visiting-set key of a declaration, whatever its depth.
func (w *wrapperAnalyzer) chainKey(pkgPath string, key analyzer.FuncKey) wrapperKey {
	return wrapperKey{pkgPath: pkgPath, key: key}
}

// packageDecls returns the function declarations of pkgPath with a body,
// keyed by declaration, indexing the package on first use.
func (w *wrapperAnalyzer) packageDecls(pkgPath string) map[analyzer.FuncKey][]funcDecl {
	if decls, indexed := w.decls[pkgPath]; indexed {
		return decls
	}

	decls := map[analyzer.FuncKey][]funcDecl{}
	for _, gf := range w.ctx.GoFiles {
		if gf.IsTest || gf.Pkg == nil || gf.Pkg.PkgPath != pkgPath || gf.AST == nil {
			continue
		}

		for _, node := range gf.AST.Decls {
			if fn, ok := node.(*ast.FuncDecl); ok && fn.Body != nil {
				key := analyzer.FuncDeclKey(fn)
				decls[key] = append(decls[key], funcDecl{gf: gf, fn: fn})
			}
		}
	}

	w.decls[pkgPath] = decls

	return decls
}

// callAtPos returns the call starting at pos inside body, or nil.
func callAtPos(body *ast.BlockStmt, pos token.Pos) *ast.CallExpr {
	var found *ast.CallExpr

	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && call.Pos() == pos {
			found = call

			return false
		}

		return found == nil
	})

	return found
}
