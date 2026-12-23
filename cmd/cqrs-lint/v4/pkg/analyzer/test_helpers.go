package analyzer

import (
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// scanSources parses sources in sorted filename order into a fresh
// AnalysisContext and scans each non-test file. pkgPath assigns the
// package path of one file. No resolve pass runs.
func scanSources(t *testing.T, sources map[string]string, pkgPath func(filename string) string) *AnalysisContext {
	t.Helper()

	fset := token.NewFileSet()
	ctx := &AnalysisContext{
		Fset:     fset,
		Registry: NewCQRSRegistry(),
	}

	for _, filename := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filename, sources[filename], parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", filename, err)
		}

		gf := &GoFile{
			Path:   filename,
			AST:    file,
			IsTest: strings.HasSuffix(filename, "_test.go"),
		}

		// Create a minimal packages.Package for type info (nil TypesInfo for AST-only rules).
		gf.Pkg = &packages.Package{
			PkgPath:   pkgPath(filename),
			TypesInfo: &types.Info{},
		}

		ctx.GoFiles = append(ctx.GoFiles, gf)
		if !gf.IsTest {
			scanFile(ctx, gf)
		}
	}

	return ctx
}

// BuildContextFromSource creates an AnalysisContext from Go source code strings.
// Each source is a map of filename → content. This is for unit testing rules
// without needing real Go module infrastructure.
func BuildContextFromSource(t *testing.T, sources map[string]string) *AnalysisContext {
	t.Helper()

	ctx := scanSources(t, sources, func(filename string) string {
		return "test.example/" + strings.TrimSuffix(filename, ".go")
	})

	ctx.FeatureProfile = detectFeaturesForTest(ctx)
	ResolveRegisteredTypeConsts(ctx.Registry)
	ResolveConverterRoutedEventIDs(ctx)
	ResolveHelperEmitCalls(ctx)
	ResolveCatalogHelperCalls(ctx)
	ResolveEmittedEventTypeConsts(ctx.Registry)
	ResolveMetaengineFoldArms(ctx.Registry)
	ResolveFoldTombstoneCases(ctx.Registry)
	ResolveHandlerMethods(ctx)
	ResolveGenericTypeParamRegistrations(ctx)
	ResolveTransportAdapters(ctx)

	return ctx
}

// BuildContextFromTempFiles creates an AnalysisContext from Go source code
// strings written to real temp files. Unlike BuildContextFromSource, the
// files exist on disk so SourceLine() and the suppression filter can read
// them — necessary for testing inline //cqrs-lint:ignore suppression.
func BuildContextFromTempFiles(
	t *testing.T,
	sources map[string]string,
) (*AnalysisContext, func()) {
	t.Helper()

	dir := t.TempDir()

	fset := token.NewFileSet()
	ctx := &AnalysisContext{
		Fset:     fset,
		Registry: NewCQRSRegistry(),
	}

	for filename, content := range sources {
		fullPath := dir + "/" + filename
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", fullPath, err)
		}

		file, err := parser.ParseFile(fset, fullPath, content, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", fullPath, err)
		}

		gf := &GoFile{
			Path:   fullPath,
			AST:    file,
			IsTest: strings.HasSuffix(filename, "_test.go"),
		}

		gf.Pkg = &packages.Package{
			PkgPath:   "test.example/" + strings.TrimSuffix(filename, ".go"),
			TypesInfo: &types.Info{},
		}

		ctx.GoFiles = append(ctx.GoFiles, gf)
		if !gf.IsTest {
			scanFile(ctx, gf)
		}
	}

	ctx.FeatureProfile = detectFeaturesForTest(ctx)
	ResolveRegisteredTypeConsts(ctx.Registry)
	ResolveConverterRoutedEventIDs(ctx)
	ResolveEmittedEventTypeConsts(ctx.Registry)
	ResolveMetaengineFoldArms(ctx.Registry)
	ResolveHandlerMethods(ctx)
	ResolveGenericTypeParamRegistrations(ctx)
	ResolveTransportAdapters(ctx)

	return ctx, func() {}
}

// detectFeaturesForTest resolves the applied pushdown reads and then detects
// features: the pushdown credit reads Registry.AppliedPushdownKeys, so that
// post-pass must run first. The real loader resolves everything before
// detection; the test builders detect before the other post-passes for legacy
// reasons, so ResolveAppliedPushdownReads cannot sit next to
// ResolveMetaengineFoldArms here.
func detectFeaturesForTest(ctx *AnalysisContext) FeatureProfile {
	ResolveAppliedPushdownReads(ctx.Registry)

	return DetectFeatures(ctx)
}

// BuildContextWithTypes creates an AnalysisContext with REAL type information.
// It writes sources to temp files and runs go/packages.Load with NeedTypes |
// NeedTypesInfo, producing fully populated TypesInfo maps. Use this instead of
// BuildContextFromSource when testing type-aware rules (C023, F010, etc.)
// that check gf.Pkg.TypesInfo.Types, .Defs, .Uses, .Selections.
//
// The returned cleanup function removes the temp directory.
func BuildContextWithTypes(
	t *testing.T,
	goVersion string,
	sources map[string]string,
) (*AnalysisContext, func()) {
	t.Helper()

	dir := t.TempDir()

	// Write a minimal go.mod so go/packages can resolve the module.
	if goVersion == "" {
		goVersion = "1.26"
	}

	modContent := "module test.example\n\ngo " + goVersion + "\n"
	if err := os.WriteFile(dir+"/go.mod", []byte(modContent), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	for filename, content := range sources {
		fullPath := dir + "/" + filename
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(fullPath), err)
		}

		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", fullPath, err)
		}
	}

	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedSyntax | packages.NeedFiles,
		Dir: dir,
	}

	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		t.Fatalf("packages.Load: %v", err)
	}

	// Use the FileSet the loaded packages were parsed into — a fresh empty
	// FileSet resolves every position to zero, silently breaking
	// position-based finding builders in tests.
	fset := token.NewFileSet()
	if len(pkgs) > 0 && pkgs[0].Fset != nil {
		fset = pkgs[0].Fset
	}

	ctx := &AnalysisContext{
		Fset:     fset,
		Registry: NewCQRSRegistry(),
	}

	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			t.Fatalf("package %s has errors: %v", pkg.PkgPath, pkg.Errors[0])
		}

		for _, file := range pkg.Syntax {
			pos := fset.Position(file.Pos())
			filename := pos.Filename

			gf := &GoFile{
				Path:   filename,
				Pkg:    pkg,
				AST:    file,
				IsTest: strings.HasSuffix(filename, "_test.go"),
			}

			ctx.GoFiles = append(ctx.GoFiles, gf)
			if !gf.IsTest {
				scanFile(ctx, gf)
			}
		}
	}

	ctx.FeatureProfile = detectFeaturesForTest(ctx)
	ResolveRegisteredTypeConsts(ctx.Registry)
	ResolveConverterRoutedEventIDs(ctx)
	ResolveEmittedEventTypeConsts(ctx.Registry)
	ResolveMetaengineFoldArms(ctx.Registry)
	ResolveHandlerMethods(ctx)
	ResolveGenericTypeParamRegistrations(ctx)
	ResolveTransportAdapters(ctx)

	return ctx, func() {}
}
