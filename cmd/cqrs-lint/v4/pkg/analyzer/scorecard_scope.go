package analyzer

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// EvidenceScope is the set of modules whose packages count as the analyzed
// directory's own adoption evidence: the module at that directory plus, when
// it holds a go.work, every workspace member. A nested module that is not a
// workspace member scores alone: it contributes nothing to the enclosing
// scorecard, and its own run sees only its own packages.
//
// When no module can be attributed to the analyzed directory (a plain container
// folder holding several modules and no go.work), every discovered module stays
// in scope: there is no enclosing scorecard to protect, so the historical
// union is kept.
type EvidenceScope struct {
	// root is the analyzed directory.
	root string
	// dirs are the in-scope go.mod directories. Empty when all is true.
	dirs map[string]struct{}
	// discovered are the go.mod directories under root (the loader's discovery
	// set): the test-import walk skips the ones outside dirs.
	discovered map[string]struct{}
	// attribution lists discovered plus the in-scope dirs, longest path first,
	// so the first match names the module that owns a package file.
	attribution []string
	// all is true when nothing is filtered.
	all bool
}

// ScorecardEvidence returns the scorecard's view of ctx: only the packages,
// files and per-module feature profiles of the analyzed module and, when the
// analyzed directory holds a go.work, of its workspace members, plus the
// _test.go import paths of those same modules. A nested module with its own
// go.mod that is not a workspace member scores alone: it contributes nothing
// here and credits only its own run.
func (ctx *AnalysisContext) ScorecardEvidence() (*AnalysisContext, []string, error) {
	scope, err := ResolveEvidenceScope(ctx.ProjectRoot)
	if err != nil {
		return nil, nil, err
	}
	testImports, err := scope.collectTestImportPaths()
	if err != nil {
		return nil, nil, err
	}

	return scope.analysisContext(ctx), testImports, nil
}

// ResolveEvidenceScope determines which modules count as adoption evidence for
// projectRoot: the module at projectRoot itself (the enclosing module for a
// subtree run) plus, when projectRoot holds a go.work, every workspace member.
// Nested modules outside that set score alone. See EvidenceScope for the
// container-directory fallback.
func ResolveEvidenceScope(projectRoot string) (EvidenceScope, error) {
	if projectRoot == "" {
		return EvidenceScope{all: true}, nil
	}

	modDirs, err := findGoModDirs(projectRoot)
	if err != nil {
		return EvidenceScope{}, fmt.Errorf("find modules: %w", err)
	}
	members, err := workspaceMembers(projectRoot)
	if err != nil {
		return EvidenceScope{}, err
	}

	scope := EvidenceScope{root: projectRoot, dirs: map[string]struct{}{}, discovered: toSet(modDirs)}
	scope.addDir(primaryModuleDir(projectRoot, modDirs))
	for _, member := range members {
		scope.addDir(member)
	}
	if len(scope.dirs) == 0 {
		scope.all = true
	}
	scope.attribution = attributionOrder(scope.discovered, scope.dirs)

	return scope, nil
}

// addDir registers an in-scope module directory; an empty one is ignored.
func (s *EvidenceScope) addDir(dir string) {
	if dir != "" {
		s.dirs[dir] = struct{}{}
	}
}

// primaryModuleDir returns the module the loader treats as the analyzed one
// (see buildContext): the go.mod at projectRoot when present, else the module
// enclosing projectRoot when no go.mod sits under it (a subtree run), else none.
func primaryModuleDir(projectRoot string, modDirs []string) string {
	if dirHasGoMod(projectRoot) {
		return projectRoot
	}
	if len(modDirs) == 0 {
		if enclosing, ok := findEnclosingGoModDir(projectRoot); ok {
			return enclosing
		}
	}

	return ""
}

// workspaceMembers returns the directories named by the use directives of the
// go.work at projectRoot, resolved against it; nil when the directory holds no
// go.work. A go.work that cannot be read or parsed is an error: guessing the
// member set would silently move scorecard rows.
func workspaceMembers(projectRoot string) ([]string, error) {
	path := filepath.Join(projectRoot, "go.work")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return goWorkUseDirs(string(data), projectRoot)
}

// goWorkUseDirs extracts the use directives of a go.work file and resolves each
// against workspaceDir (a relative path starts at the go.work directory, an
// absolute one is kept). Line-oriented like the go.mod format: a use directive
// is one path or a parenthesized block.
func goWorkUseDirs(content, workspaceDir string) ([]string, error) {
	var dirs []string
	inBlock := false
	for _, line := range goWorkCodeLines(content) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if inBlock {
			if fields[0] == ")" {
				inBlock = false
				continue
			}
			if len(fields) != 1 {
				return nil, fmt.Errorf("go.work: malformed use block entry %q", strings.TrimSpace(line))
			}
			dirs = append(dirs, resolveUsePath(fields[0], workspaceDir))
			continue
		}
		if fields[0] != "use" {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("go.work: malformed use directive %q", strings.TrimSpace(line))
		}
		if fields[1] == "(" {
			inBlock = true
			continue
		}
		dirs = append(dirs, resolveUsePath(fields[1], workspaceDir))
	}
	if inBlock {
		return nil, fmt.Errorf("go.work: unterminated use block")
	}

	return dirs, nil
}

// resolveUsePath resolves one use directive path against the go.work directory.
func resolveUsePath(path, workspaceDir string) string {
	if unquoted, err := strconv.Unquote(path); err == nil {
		path = unquoted
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(workspaceDir, path)
}

// goWorkCodeLines splits content into lines with comments removed, so a use
// path is never read out of a comment. Line comments end at the newline, block
// comments may span lines (a newline still ends the line), and quoted paths
// keep their comment look-alikes.
func goWorkCodeLines(content string) []string {
	sc := &goWorkScanner{}
	for i := 0; i < len(content); i++ {
		next := byte(0)
		if i+1 < len(content) {
			next = content[i+1]
		}
		i += sc.step(content[i], next)
	}
	sc.newline()

	return sc.lines
}

// goWorkScanner carries the comment-stripping state of goWorkCodeLines.
type goWorkScanner struct {
	lines       []string
	current     strings.Builder
	block       bool // inside /* */
	lineComment bool // inside // until the newline
	quote       byte // opening quote of a quoted path
}

// newline ends the current line; a line comment never survives it.
func (sc *goWorkScanner) newline() {
	sc.lines = append(sc.lines, sc.current.String())
	sc.current.Reset()
	sc.lineComment = false
}

// step consumes one byte and reports whether it consumed the next byte too
// (the second byte of a comment opener or closer).
func (sc *goWorkScanner) step(r, next byte) int {
	switch {
	case r == '\n':
		sc.newline()
	case sc.lineComment: // the rest of the line is a comment
	case sc.block:
		if r == '*' && next == '/' {
			sc.block = false
			return 1
		}
	case sc.quote != 0:
		sc.current.WriteByte(r)
		if r == sc.quote {
			sc.quote = 0
		}
	case r == '/' && next == '/':
		sc.lineComment = true
		return 1
	case r == '/' && next == '*':
		sc.block = true
		return 1
	case r == '"' || r == '`' || r == '\'':
		sc.quote = r
		sc.current.WriteByte(r)
	default:
		sc.current.WriteByte(r)
	}

	return 0
}

// includes reports whether moduleDir (the go.mod directory GoFile.ModuleDir
// carries) belongs to the scope. An empty directory means the module is unknown
// (hand-built contexts) and stays in scope: nothing is dropped on a guess.
func (s EvidenceScope) includes(moduleDir string) bool {
	if s.all || moduleDir == "" {
		return true
	}
	_, ok := s.dirs[moduleDir]

	return ok
}

// moduleDirForPath attributes a path to the deepest known go.mod directory
// containing it; "" when none does.
func (s EvidenceScope) moduleDirForPath(path string) string {
	for _, dir := range s.attribution {
		if isUnderDir(path, dir) {
			return dir
		}
	}

	return ""
}

// analysisContext returns the scorecard's view of ctx: the in-scope packages,
// files and per-module feature profiles only. The registry, the primary
// profile and every other field are shared, so nothing in the lint run changes;
// the scorecard just reads a narrower evidence set.
func (s EvidenceScope) analysisContext(ctx *AnalysisContext) *AnalysisContext {
	if s.all {
		return ctx
	}
	view := &AnalysisContext{
		Fset:            ctx.Fset,
		Registry:        ctx.Registry,
		ProjectRoot:     ctx.ProjectRoot,
		ModulePath:      ctx.ModulePath,
		FeatureProfile:  ctx.FeatureProfile,
		FeatureProfiles: scopedProfiles(ctx.FeatureProfiles, s),
		RulesConfig:     ctx.RulesConfig,
		TypedInfoMode:   ctx.TypedInfoMode,
		LoadErrors:      ctx.LoadErrors,
	}
	view.Packages = s.scopedPackages(ctx)
	view.GoFiles = s.scopedGoFiles(ctx)

	return view
}

// scopedPackages keeps the packages loaded from in-scope modules. The loader
// attributes files, not packages: a package's module is the one any of its
// GoFiles records (GoFile.ModuleDir) or, for a package without GoFiles (no
// go-cqrs-lite import, so only the non-prefixed catalog hints can match it),
// the module owning its first file path.
func (s EvidenceScope) scopedPackages(ctx *AnalysisContext) []*packages.Package {
	byPointer := packageModuleDirs(ctx)
	scoped := make([]*packages.Package, 0, len(ctx.Packages))
	for _, pkg := range ctx.Packages {
		if pkg == nil {
			scoped = append(scoped, pkg)
			continue
		}
		dir, known := byPointer[pkg]
		if !known && len(pkg.GoFiles) > 0 {
			dir = s.moduleDirForPath(pkg.GoFiles[0])
		}
		if s.includes(dir) {
			scoped = append(scoped, pkg)
		}
	}

	return scoped
}

// packageModuleDirs indexes the loader's attribution: every GoFile carries the
// go.mod directory it was loaded from, so any file of a package names that
// package's module.
func packageModuleDirs(ctx *AnalysisContext) map[*packages.Package]string {
	out := make(map[*packages.Package]string, len(ctx.Packages))
	for _, gf := range ctx.GoFiles {
		if gf == nil || gf.Pkg == nil || gf.ModuleDir == "" {
			continue
		}
		if _, seen := out[gf.Pkg]; !seen {
			out[gf.Pkg] = gf.ModuleDir
		}
	}

	return out
}

// scopedGoFiles keeps the files of in-scope modules. A file without a recorded
// module directory (hand-built contexts) is attributed by its path.
func (s EvidenceScope) scopedGoFiles(ctx *AnalysisContext) []*GoFile {
	scoped := make([]*GoFile, 0, len(ctx.GoFiles))
	for _, gf := range ctx.GoFiles {
		if gf == nil {
			continue
		}
		dir := gf.ModuleDir
		if dir == "" {
			dir = s.moduleDirForPath(gf.Path)
		}
		if s.includes(dir) {
			scoped = append(scoped, gf)
		}
	}

	return scoped
}

// scopedProfiles keeps the per-module profiles of in-scope modules (the map
// is keyed by module directory).
func scopedProfiles(profiles map[string]FeatureProfile, s EvidenceScope) map[string]FeatureProfile {
	if profiles == nil {
		return nil
	}
	scoped := make(map[string]FeatureProfile, len(profiles))
	for dir, profile := range profiles {
		if s.includes(dir) {
			scoped[dir] = profile
		}
	}

	return scoped
}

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
