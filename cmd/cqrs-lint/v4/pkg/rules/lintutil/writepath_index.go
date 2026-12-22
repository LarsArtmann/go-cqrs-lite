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
func (x *writePathIndex) dispatchWrappers(gf *analyzer.GoFile) map[string]bool {
	if gf.Pkg == nil {
		return nil
	}

	x.mu.Lock()
	defer x.mu.Unlock()

	pkgPath := gf.Pkg.PkgPath
	if x.wrappers[pkgPath] == nil {
		x.wrappers[pkgPath] = reachWithin(packageFiles(gf, pkgPath), isDirectDispatchCall, maxWrapperDepth)
	}

	return x.wrappers[pkgPath]
}

// packageFiles returns the non-test files of the package that gf belongs to.
func packageFiles(gf *analyzer.GoFile, pkgPath string) []*analyzer.GoFile {
	var files []*analyzer.GoFile

	for _, sibling := range allFiles(gf) {
		if !sibling.IsTest && sibling.Pkg != nil && sibling.Pkg.PkgPath == pkgPath {
			files = append(files, sibling)
		}
	}

	return files
}
