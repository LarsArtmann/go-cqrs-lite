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

// callReach summarises the declarations that share one name: whether one of
// them calls the target API itself, and which names those declarations call.
// Matching is by name; receiver types are not resolved.
type callReach struct {
	direct  bool
	callees map[string]bool
}

// writePathIndex caches the two name fixpoints that every write-path
// analysis of one AnalysisContext shares: the read accessors (whole module)
// and, per package, the dispatch wrappers. Computing them per function would
// walk the module once per function and per detector; this way once.
type writePathIndex struct {
	mu        sync.Mutex
	accessors map[string]bool
	wrappers  map[string]map[string]bool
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

		return &writePathIndex{wrappers: map[string]map[string]bool{}}
	}

	created := &writePathIndex{wrappers: map[string]map[string]bool{}}
	actual, loaded := writePathIndexes.LoadOrStore(key, created)
	if loaded {
		return actual.(*writePathIndex) //nolint:forcetypeassert // only this function stores into the map
	}

	runtime.AddCleanup(ctx, dropWritePathIndex, key)

	return created
}

// dropWritePathIndex forgets the index of a collected analysis context.
func dropWritePathIndex(key weak.Pointer[*analyzer.AnalysisContext]) {
	writePathIndexes.Delete(key)
}

// accessorNames returns the module-wide read-accessor names: every function
// or method of a non-test file whose body reaches a read API within
// maxAccessorDepth calls.
func (x *writePathIndex) accessorNames(ctx *analyzer.AnalysisContext) map[string]bool {
	x.mu.Lock()
	defer x.mu.Unlock()

	if x.accessors == nil {
		x.accessors = reachWithin(ctx.GoFiles, isDirectReadCall, maxAccessorDepth)
	}

	return x.accessors
}

// dispatchWrappers returns the dispatch-wrapper names of gf's package: every
// function or method of the package whose body reaches a dispatch call
// within maxWrapperDepth calls, including the functions that dispatch
// directly (a call to those is a wrapper site too).
func (x *writePathIndex) dispatchWrappers(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) map[string]bool {
	if gf.Pkg == nil {
		return nil
	}

	x.mu.Lock()
	defer x.mu.Unlock()

	pkgPath := gf.Pkg.PkgPath
	if x.wrappers[pkgPath] == nil {
		x.wrappers[pkgPath] = reachWithin(packageFiles(ctx, pkgPath), isDirectDispatchCall, maxWrapperDepth)
	}

	return x.wrappers[pkgPath]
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
// functions of files. A name reaches the target API at depth 0 when a
// declaration carrying it calls the API directly, and at 1 + the smallest
// depth of its callees otherwise; names deeper than maxDepth are left out.
func reachWithin(
	files []*analyzer.GoFile,
	isTarget func(*analyzer.GoFile, *ast.CallExpr) bool,
	maxDepth int,
) map[string]bool {
	reach := callReachOf(files, isTarget)
	depth := map[string]int{}

	for name, summary := range reach {
		if summary.direct {
			depth[name] = 0
		}
	}

	for changed := true; changed; {
		changed = deepen(reach, depth, maxDepth)
	}

	names := make(map[string]bool, len(depth))
	for name := range depth {
		names[name] = true
	}

	return names
}

// callReachOf summarises every function declaration with a body in files,
// merged by name. Bodies are walked whole, closures included: a function
// reaches a target API through its closures as much as directly.
func callReachOf(
	files []*analyzer.GoFile,
	isTarget func(*analyzer.GoFile, *ast.CallExpr) bool,
) map[string]*callReach {
	reach := map[string]*callReach{}

	for _, gf := range files {
		if gf.IsTest || gf.AST == nil {
			continue
		}

		for _, decl := range gf.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}

			summary := reach[fn.Name.Name]
			if summary == nil {
				summary = &callReach{callees: map[string]bool{}}
				reach[fn.Name.Name] = summary
			}

			summarizeBody(gf, fn.Body, summary, isTarget)
		}
	}

	return reach
}

// summarizeBody adds the calls of one function body to its name's summary.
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
			summary.callees[name] = true
		}

		if isTarget(gf, call) {
			summary.direct = true
		}

		return true
	})
}

// deepen runs one fixpoint round and reports whether it assigned a depth.
func deepen(reach map[string]*callReach, depth map[string]int, maxDepth int) bool {
	changed := false

	for name, summary := range reach {
		if _, known := depth[name]; known {
			continue
		}

		if d, found := smallestDepth(summary.callees, depth); found && d < maxDepth {
			depth[name] = d + 1
			changed = true
		}
	}

	return changed
}

// smallestDepth returns the smallest depth the callees are already at.
func smallestDepth(callees map[string]bool, depth map[string]int) (int, bool) {
	best, found := 0, false

	for callee := range callees {
		if d, known := depth[callee]; known && (!found || d < best) {
			best, found = d, true
		}
	}

	return best, found
}
