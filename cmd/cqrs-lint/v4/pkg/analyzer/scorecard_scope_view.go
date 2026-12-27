package analyzer

import (
	"golang.org/x/tools/go/packages"
)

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

