package lintutil

import (
	"go/ast"
	"runtime"
	"sync"
	"weak"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// Fixpoint depth limits. A function reaches a dispatch through at most two
// other wrappers and a read API through at most three other accessors to
// count; deeper chains are ignored so that a run() or main() that calls
// into every handler is never mistaken for a wrapper or an accessor.
const (
	maxWrapperDepth  = 2
	maxAccessorDepth = 3
)

// callReach summarises one declaration: whether it calls the target API
// itself, which functions it calls by qualified identity, and which names
// it calls without the type checker placing them.
type callReach struct {
	direct  bool
	callees map[funcKey]bool
	loose   map[string]bool
}

// writePathIndex caches the two fixpoints that every write-path analysis of
// one AnalysisContext shares: the read accessors (whole module) and, per
// package, the dispatch wrappers. Both are sets of functions keyed by
// qualified identity (declaring package, receiver type, name). Computing
// them per function would walk the module once per function and per
// detector; this way once.
type writePathIndex struct {
	mu             sync.Mutex
	accessors      funcSet
	accessorsBuilt bool
	wrappers       map[string]funcSet
}

// writePathIndexes memoizes one writePathIndex per AnalysisContext. The keys
// are weak, so an analysis context that is no longer referenced takes its
// index with it instead of piling up in a long-lived process.
var writePathIndexes sync.Map //nolint:gochecknoglobals // weak-pointer keyed per-analysis memo

// contextIndex returns the cached index of ctx, creating it on first use.
func contextIndex(ctx *analyzer.AnalysisContext) *writePathIndex {
	key := weak.Make(ctx)

	if cached, ok := writePathIndexes.Load(key); ok {
		if index, matches := cached.(*writePathIndex); matches {
			return index
		}

		return &writePathIndex{wrappers: map[string]funcSet{}}
	}

	created := &writePathIndex{wrappers: map[string]funcSet{}}
	actual, loaded := writePathIndexes.LoadOrStore(key, created)
	if loaded {
		return actual.(*writePathIndex) //nolint:forcetypeassert // only this function stores into the map
	}

	runtime.AddCleanup(ctx, dropWritePathIndex, key)

	return created
}

// dropWritePathIndex forgets the index of a collected analysis context.
func dropWritePathIndex(key weak.Pointer[analyzer.AnalysisContext]) {
	writePathIndexes.Delete(key)
}

// accessorSet returns the module-wide read accessors: every function or
// method of a non-test file whose body reaches a read API within
// maxAccessorDepth calls.
func (x *writePathIndex) accessorSet(ctx *analyzer.AnalysisContext) funcSet {
	x.mu.Lock()
	defer x.mu.Unlock()

	if !x.accessorsBuilt {
		x.accessors = newFuncSet(reachWithin(ctx.GoFiles, isDirectReadCall, maxAccessorDepth))
		x.accessorsBuilt = true
	}

	return x.accessors
}

// wrapperSet returns the dispatch wrappers of gf's package: every function
// or method of the package whose body reaches a dispatch call within
// maxWrapperDepth calls, including the functions that dispatch directly (a
// call to those is a wrapper site too).
func (x *writePathIndex) wrapperSet(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) funcSet {
	if gf.Pkg == nil {
		return funcSet{}
	}

	x.mu.Lock()
	defer x.mu.Unlock()

	pkgPath := gf.Pkg.PkgPath
	if set, built := x.wrappers[pkgPath]; built {
		return set
	}

	set := newFuncSet(reachWithin(packageFiles(ctx, pkgPath), isDirectDispatchCall, maxWrapperDepth))
	x.wrappers[pkgPath] = set

	return set
}

// packageFiles returns the non-test files of one package.
func packageFiles(ctx *analyzer.AnalysisContext, pkgPath string) []*analyzer.GoFile {
	var files []*analyzer.GoFile

	for _, gf := range ctx.GoFiles {
		if !gf.IsTest && gf.Pkg != nil && gf.Pkg.PkgPath == pkgPath {
			files = append(files, gf)
		}
	}

	return files
}

// reachWithin runs the bounded reachability fixpoint over the non-test
// functions of files. A function reaches the target API at depth 0 when its
// declaration calls the API directly, and at 1 + the smallest depth of its
// callees otherwise; functions deeper than maxDepth are left out.
func reachWithin(
	files []*analyzer.GoFile,
	isTarget func(*analyzer.GoFile, *ast.CallExpr) bool,
	maxDepth int,
) map[funcKey]bool {
	reach := callReachOf(files, isTarget)
	depth := map[funcKey]int{}
	byName := map[string]int{}

	for key, summary := range reach {
		if summary.direct {
			assignDepth(depth, byName, key, 0)
		}
	}

	for changed := true; changed; {
		changed = deepen(reach, depth, byName, maxDepth)
	}

	keys := make(map[funcKey]bool, len(depth))
	for key := range depth {
		keys[key] = true
	}

	return keys
}

// callReachOf summarises every function declaration with a body in files,
// keyed by qualified identity. Bodies are walked whole, closures included:
// a function reaches a target API through its closures as much as directly.
func callReachOf(
	files []*analyzer.GoFile,
	isTarget func(*analyzer.GoFile, *ast.CallExpr) bool,
) map[funcKey]*callReach {
	reach := map[funcKey]*callReach{}

	for _, gf := range files {
		if gf.IsTest || gf.AST == nil {
			continue
		}

		for _, decl := range gf.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}

			key := declKey(gf, fn)
			summary := reach[key]
			if summary == nil {
				summary = &callReach{callees: map[funcKey]bool{}, loose: map[string]bool{}}
				reach[key] = summary
			}

			summarizeBody(gf, fn.Body, summary, isTarget)
		}
	}

	return reach
}

// summarizeBody adds the calls of one function body to its declaration's
// summary.
func summarizeBody(
	gf *analyzer.GoFile,
	body *ast.BlockStmt,
	summary *callReach,
	isTarget func(*analyzer.GoFile, *ast.CallExpr) bool,
) {
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if name, _, called := callCallee(call); called {
			summarizeCallee(gf, call, name, summary)
		}

		if isTarget(gf, call) {
			summary.direct = true
		}

		return true
	})
}

// summarizeCallee records the edge from a call to its callee: by key when
// the callee is placed, else by bare name, and never under an excluded
// name (a Dispatch or a New elsewhere is no evidence of a read). A callee
// the checker placed as something that is not a function (a conversion, a
// builtin, a call through a value) is no edge at all.
func summarizeCallee(gf *analyzer.GoFile, call *ast.CallExpr, name string, summary *callReach) {
	ref := resolveCall(gf, call)
	if ref.notFunc {
		return
	}

	if ref.known {
		summary.callees[ref.key] = true

		return
	}

	if !fallbackExcluded(name) {
		summary.loose[name] = true
	}
}

// deepen runs one fixpoint round and reports whether it assigned a depth.
// A placed callee counts at its own depth; a bare name counts at the
// smallest depth of any function so named.
func deepen(reach map[funcKey]*callReach, depth map[funcKey]int, byName map[string]int, maxDepth int) bool {
	changed := false

	for key, summary := range reach {
		if _, known := depth[key]; known {
			continue
		}

		d, found := smallestDepth(summary.callees, depth)
		if !found {
			d, found = smallestDepth(summary.loose, byName)
		}

		if found && d < maxDepth {
			assignDepth(depth, byName, key, d+1)
			changed = true
		}
	}

	return changed
}

// assignDepth records d as the function's depth and keeps the smallest
// depth per bare name for the calls that could not be placed.
func assignDepth(depth map[funcKey]int, byName map[string]int, key funcKey, d int) {
	depth[key] = d

	if known, found := byName[key.name]; !found || d < known {
		byName[key.name] = d
	}
}

// smallestDepth returns the smallest depth the callees are already at.
func smallestDepth[K comparable](callees map[K]bool, depth map[K]int) (int, bool) {
	best, found := 0, false

	for callee := range callees {
		if d, known := depth[callee]; known && (!found || d < best) {
			best, found = d, true
		}
	}

	return best, found
}
