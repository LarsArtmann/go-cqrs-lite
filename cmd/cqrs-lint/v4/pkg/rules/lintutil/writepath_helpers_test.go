package lintutil_test

import (
	"go/token"
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// writePathFixture is one typed analysis: the context, the sources it was
// built from, and the write paths of every non-test file keyed by file name.
type writePathFixture struct {
	ctx     *analyzer.AnalysisContext
	sources map[string]string
	paths   map[string][]lintutil.WritePath
}

// buildWritePaths analyses the stub packages plus the given application
// files and indexes the result by file name.
func buildWritePaths(t *testing.T, appFiles map[string]string) writePathFixture {
	t.Helper()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":              stubSystemPkg,
		"stub/go-cqrs-lite/metaengine/metaengine.go":       stubMetaenginePkg,
		"stub/go-error-family/errorfamily/errorfamily.go": stubErrorFamilyPkg,
	}
	maps.Copy(sources, appFiles)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	paths := map[string][]lintutil.WritePath{}

	for _, gf := range ctx.GoFiles {
		paths[filepath.Base(gf.Path)] = lintutil.AnalyzeWritePaths(ctx, gf)
	}

	return writePathFixture{ctx: ctx, sources: sources, paths: paths}
}

// path returns the write path of the function (or function literal) with
// the given name.
func (f writePathFixture) path(t *testing.T, name string) lintutil.WritePath {
	t.Helper()

	if path, found := f.findPath(name); found {
		return path
	}

	t.Fatalf("no write path named %q", name)

	return lintutil.WritePath{}
}

// hasPath reports whether a write path with the given name was returned.
func (f writePathFixture) hasPath(name string) bool {
	_, found := f.findPath(name)

	return found
}

func (f writePathFixture) findPath(name string) (lintutil.WritePath, bool) {
	for _, file := range f.paths {
		for _, path := range file {
			if path.Name == name {
				return path, true
			}
		}
	}

	return lintutil.WritePath{}, false
}

// line returns the 1-based number of the first line of file containing substr.
func (f writePathFixture) line(t *testing.T, file, substr string) int {
	t.Helper()

	for i, text := range strings.Split(f.sources[file], "\n") {
		if strings.Contains(text, substr) {
			return i + 1
		}
	}

	t.Fatalf("%s has no line containing %q", file, substr)

	return 0
}

// assertLine fails unless pos sits on the first line of file containing substr.
func (f writePathFixture) assertLine(t *testing.T, what, file, substr string, pos token.Pos) {
	t.Helper()

	got, want := f.ctx.Fset.Position(pos).Line, f.line(t, file, substr)
	if got != want {
		t.Errorf("%s: position is line %d, want line %d (%q)", what, got, want, substr)
	}
}

// The shape types render a WritePath without token positions, so a table
// test can compare a whole path with reflect.DeepEqual.
type (
	useShape      struct{ kind lintutil.ReadUseKind }
	dispatchShape struct {
		callee string
		direct bool
		loop   bool
	}
	readShape struct {
		callee   string
		uses     []useShape
		findArgs lintutil.FindArgs
	}
	pathShape struct {
		name       string
		handler    bool
		dispatches []dispatchShape
		reads      []readShape
	}
)

// assertPath fails the test unless the named function's write path has the
// shape: same name, handler flag, dispatch sites, read sites and uses.
func (f writePathFixture) assertPath(t *testing.T, want pathShape) {
	t.Helper()

	got := shapeOf(f.path(t, want.name))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s:\n got %#v\nwant %#v", want.name, got, want)
	}
}

// shapeOf strips the positions from a write path.
func shapeOf(path lintutil.WritePath) pathShape {
	shape := pathShape{name: path.Name, handler: path.IsHandler}

	for _, site := range path.Dispatches {
		shape.dispatches = append(shape.dispatches, dispatchShape{callee: site.Callee, direct: site.Direct, loop: site.InLoop})
	}

	for _, site := range path.Reads {
		var uses []useShape

		for _, use := range site.Uses {
			uses = append(uses, useShape{kind: use.Kind})
		}

		shape.reads = append(shape.reads, readShape{callee: site.Callee, uses: uses, findArgs: site.FindArgs})
	}

	return shape
}

// assertNoPath fails the test when a write path with the given name exists.
func (f writePathFixture) assertNoPath(t *testing.T, name string) {
	t.Helper()

	if f.hasPath(name) {
		t.Errorf("function %q must yield no write path, got %#v", name, shapeOf(f.path(t, name)))
	}
}
