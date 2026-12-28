package analyzer

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

// evidenceScopeFieldCase is one directory shape and the fields a resolved
// EvidenceScope must carry for it.
type evidenceScopeFieldCase struct {
	name       string
	files      map[string]string
	wantAll    bool
	inScope    []string
	discovered []string
	attributed map[string]string
}

// evidenceScopeFieldCases are directory shapes and the fields a resolved
// EvidenceScope must carry. Paths are relative to the analyzed root: the
// in-scope module directories, every discovered go.mod directory, and the
// module a package file is attributed to ("" when none owns it).
var evidenceScopeFieldCases = []evidenceScopeFieldCase{ //nolint:gochecknoglobals // constant fixture table
	{
		name: "workspace root keeps the member and drops the sibling",
		files: map[string]string{
			"go.mod":         "module a\n",
			"go.work":        "go 1.26\n\nuse (\n\t.\n\t./member\n)\n",
			"member/go.mod":  "module b\n",
			"sibling/go.mod": "module c\n",
			"plain/x.go":     "package plain\n",
		},
		inScope:    []string{".", "member"},
		discovered: []string{".", "member", "sibling"},
		attributed: map[string]string{
			"main.go":        ".",
			"plain/x.go":     ".",
			"member/p/p.go":  "member",
			"sibling/p/p.go": "sibling",
		},
	},
	{
		name:       "nested module without go.work scores alone",
		files:      map[string]string{"go.mod": "module a\n", "nested/go.mod": "module b\n"},
		inScope:    []string{"."},
		discovered: []string{".", "nested"},
		attributed: map[string]string{"main.go": ".", "nested/p/p.go": "nested"},
	},
	{
		name:       "container without module or go.work keeps everything",
		files:      map[string]string{"a/go.mod": "module a\n", "b/go.mod": "module b\n", "plain/x.go": "package plain\n"},
		wantAll:    true,
		discovered: []string{"a", "b"},
		attributed: map[string]string{
			"a/p/p.go":   "a",
			"b/p/p.go":   "b",
			"plain/x.go": "",
		},
	},
}

// TestEvidenceScope_ResolvedFields pins the fields of a scope built through
// ResolveEvidenceScope: the root it was resolved for, the in-scope module
// directories (the root module plus the go.work members, never a sibling),
// every discovered go.mod directory with the deepest one owning a package
// file, the walk's skip rule, and the fallback that filters nothing.
func TestEvidenceScope_ResolvedFields(t *testing.T) {
	t.Parallel()

	for _, tt := range evidenceScopeFieldCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeTestTree(t, root, tt.files)

			var scope EvidenceScope
			scope, err := ResolveEvidenceScope(root)
			if err != nil {
				t.Fatalf("ResolveEvidenceScope: %v", err)
			}

			if scope.root != root || scope.all != tt.wantAll {
				t.Errorf("root = %q, all = %t; want %q, %t", scope.root, scope.all, root, tt.wantAll)
			}

			assertDirSet(t, "dirs", scope.dirs, resolvedDirs(root, tt.inScope))
			assertDirSet(t, "discovered", scope.discovered, resolvedDirs(root, tt.discovered))

			var attributed []string

			for _, dir := range tt.discovered {
				attributed = append(attributed, filepath.Join(root, dir))
			}

			assertDirSet(t, "attribution", toSet(scope.attribution), toSet(attributed))
			if !slices.IsSortedFunc(scope.attribution, func(a, b string) int { return len(b) - len(a) }) {
				t.Errorf("attribution %v is not longest path first", scope.attribution)
			}

			for file, want := range tt.attributed {
				assertAttributed(t, scope, filepath.Join(root, file), resolvedDir(root, want))
			}

			// A file outside every discovered module belongs to none.
			outside := filepath.Join(filepath.Dir(root), "elsewhere", "p", "p.go")
			assertAttributed(t, scope, outside, "")

			assertSkipsOutsiders(t, scope, root, tt)
		})
	}
}

// assertDirSet fails unless got holds exactly the directories of want.
func assertDirSet(t *testing.T, what string, got, want map[string]struct{}) {
	t.Helper()

	if !maps.Equal(got, want) {
		t.Errorf("%s = %v, want exactly %v", what,
			slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
}

// assertAttributed fails unless path is attributed to want ("" for none).
func assertAttributed(t *testing.T, scope EvidenceScope, path, want string) {
	t.Helper()

	if dir := scope.moduleDirForPath(path); dir != want {
		t.Errorf("moduleDirForPath(%s) = %q, want %q", path, dir, want)
	}
}

// assertSkipsOutsiders pins the test-import walk's rule on every discovered
// module: a module outside the scope is skipped, an in-scope one never, and
// nothing is skipped by the unfiltered fallback.
func assertSkipsOutsiders(t *testing.T, scope EvidenceScope, root string, tt evidenceScopeFieldCase) {
	t.Helper()

	inScope := resolvedDirs(root, tt.inScope)

	for _, dir := range tt.discovered {
		full := filepath.Join(root, dir)
		_, inside := inScope[full]

		if want := !tt.wantAll && !inside; scope.skipsModule(full) != want {
			t.Errorf("skipsModule(%s) = %t, want %t", dir, scope.skipsModule(full), want)
		}
	}
}

// TestEvidenceScope_EmptyRootFiltersNothing pins the scope of a hand-built
// context (no project root): nothing is filtered, no module is attributed,
// and every module stays in scope.
func TestEvidenceScope_EmptyRootFiltersNothing(t *testing.T) {
	t.Parallel()

	var scope EvidenceScope
	scope, err := ResolveEvidenceScope("")
	if err != nil {
		t.Fatalf("ResolveEvidenceScope(\"\"): %v", err)
	}

	if !scope.all || scope.root != "" || len(scope.dirs) != 0 || len(scope.attribution) != 0 {
		t.Errorf("ResolveEvidenceScope(\"\") = %+v, want the unfiltered scope without a root", scope)
	}

	if dir := scope.moduleDirForPath("/elsewhere/pkg/x.go"); dir != "" {
		t.Errorf("moduleDirForPath = %q, want no module without a root", dir)
	}
}

// resolvedDirs resolves every relative module directory against root.
func resolvedDirs(root string, rels []string) map[string]struct{} {
	dirs := make(map[string]struct{}, len(rels))
	for _, rel := range rels {
		dirs[resolvedDir(root, rel)] = struct{}{}
	}

	return dirs
}

// resolvedDir resolves the relative module directory rel against root;
// "" stays no directory at all.
func resolvedDir(root, rel string) string {
	if rel == "" {
		return ""
	}

	return filepath.Join(root, rel)
}
