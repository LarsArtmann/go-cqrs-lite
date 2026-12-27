package analyzer

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// collectTestImportPaths returns the sorted, deduplicated import paths declared
// in _test.go files of the in-scope modules. The walk skips every directory
// holding a go.mod outside the scope, so a nested module's tests never credit
// the enclosing scorecard. Best effort like the historical walk: a _test.go
// file that does not parse is skipped, filesystem-level walk errors fail.
func (s EvidenceScope) collectTestImportPaths() ([]string, error) {
	seen := make(map[string]struct{})
	fset := token.NewFileSet()
	for _, dir := range s.testImportRoots() {
		if err := s.walkTestImports(dir, fset, seen); err != nil {
			return nil, fmt.Errorf("walk %s: %w", dir, err)
		}
	}

	return slices.Sorted(maps.Keys(seen)), nil
}

// testImportRoots lists the directories the test-import walk starts from. An
// unfiltered scope keeps the historical per-module walks (every discovered
// go.mod directory, else root). A filtered scope walks root only: the skip
// rule in walkTestImports keeps non-member modules out and the members below
// root are reached by descending into them.
func (s EvidenceScope) testImportRoots() []string {
	if s.all {
		if roots := slices.Sorted(maps.Keys(s.discovered)); len(roots) > 0 {
			return roots
		}
	}

	return []string{s.root}
}

// walkTestImports records the import paths of every _test.go file under dir.
func (s EvidenceScope) walkTestImports(dir string, fset *token.FileSet, seen map[string]struct{}) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // skip inaccessible paths, continue walking
		}
		if d.IsDir() {
			if analysisSkipDir(d.Name()) || s.skipsModule(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			recordTestImports(path, fset, seen)
		}

		return nil
	})
}

// recordTestImports parses one _test.go file's import block (a nil src reads
// the file from disk; ImportsOnly stops after the imports, so even large test
// files parse in microseconds). A file that does not parse is skipped: the
// heavy loader owns module-graph error reporting, a broken test file must not
// kill the scorecard.
func recordTestImports(path string, fset *token.FileSet, seen map[string]struct{}) {
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return
	}
	for _, imp := range file.Imports {
		if imp.Path != nil {
			seen[strings.Trim(imp.Path.Value, `"`)] = struct{}{}
		}
	}
}

// skipsModule reports whether the walk must not descend into path: the
// discovery found a go.mod there and the module is not in scope (a nested
// module that is not a workspace member).
func (s EvidenceScope) skipsModule(path string) bool {
	if s.all {
		return false
	}
	_, discovered := s.discovered[path]

	return discovered && !s.includes(path)
}

// attributionOrder lists every go.mod directory a path can be attributed to,
// longest path first so the deepest module wins.
func attributionOrder(sets ...map[string]struct{}) []string {
	seen := map[string]struct{}{}
	for _, set := range sets {
		maps.Copy(seen, set)
	}
	dirs := slices.Sorted(maps.Keys(seen))
	slices.SortStableFunc(dirs, func(a, b string) int {
		return len(b) - len(a)
	})

	return dirs
}

func toSet(dirs []string) map[string]struct{} {
	set := make(map[string]struct{}, len(dirs))
	for _, dir := range dirs {
		set[dir] = struct{}{}
	}

	return set
}

// dirHasGoMod mirrors the loader's own check for a module at dir.
func dirHasGoMod(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "go.mod"))

	return err == nil
}
