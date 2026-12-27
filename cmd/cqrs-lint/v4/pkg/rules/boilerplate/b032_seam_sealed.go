package boilerplate

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// sealedPackages answers, per package, whether it is sealed: every dispatch
// site the write-path resolver finds in it reaches the declared seam,
// directly or through a same-package wrapper that reaches it under the
// wrapper rule. A sealed package hands commands nowhere else, so every
// command.New inside it is skipped wherever it is built. A package with one
// dispatch around the seam is not sealed, and a package without any dispatch
// site is not either: it cannot vouch for where its commands go. A dispatch
// inside the seam's own declaration is the seam at work and reaches it.
type sealedPackages struct {
	ctx      *analyzer.AnalysisContext
	seam     analyzer.DispatchSeam
	wrappers *wrapperAnalyzer
	seamBody *ast.BlockStmt
	verdicts map[string]bool
}

// newSealedPackages returns the sealed-package index of a run.
func newSealedPackages(
	ctx *analyzer.AnalysisContext,
	seam analyzer.DispatchSeam,
	wrappers *wrapperAnalyzer,
) *sealedPackages {
	var seamBody *ast.BlockStmt
	if decl := analyzer.FindSeamDeclaration(ctx, seam); decl != nil {
		seamBody = decl.Body
	}

	return &sealedPackages{
		ctx:      ctx,
		seam:     seam,
		wrappers: wrappers,
		seamBody: seamBody,
		verdicts: map[string]bool{},
	}
}

// sealed reports whether gf's package is sealed (decided once per package).
func (s *sealedPackages) sealed(gf *analyzer.GoFile) bool {
	if gf.Pkg == nil {
		return false
	}

	pkgPath := gf.Pkg.PkgPath
	if verdict, decided := s.verdicts[pkgPath]; decided {
		return verdict
	}

	verdict := s.packageSealed(pkgPath)
	s.verdicts[pkgPath] = verdict

	return verdict
}

// packageSealed walks the dispatch sites of the package's non-test files:
// the first that does not reach the seam unseals it, and a package without
// any site is not sealed.
func (s *sealedPackages) packageSealed(pkgPath string) bool {
	sites := 0

	for _, gf := range s.ctx.GoFiles {
		if gf.IsTest || gf.Pkg == nil || gf.Pkg.PkgPath != pkgPath {
			continue
		}

		for _, path := range lintutil.AnalyzeWritePaths(s.ctx, gf) {
			for _, site := range path.Dispatches {
				sites++
				if !s.siteReachesSeam(pkgPath, gf, path.Body, site.Pos) {
					return false
				}
			}
		}
	}

	return sites > 0
}

// siteReachesSeam classifies one dispatch site of the package at pos: the
// seam's own declaration, a call of the seam, or a call of a same-package
// wrapper that reaches it.
func (s *sealedPackages) siteReachesSeam(
	pkgPath string,
	gf *analyzer.GoFile,
	body *ast.BlockStmt,
	pos token.Pos,
) bool {
	if insideBlock(s.seamBody, pos) {
		return true
	}

	call := callAtPos(body, pos)
	if call == nil {
		return false
	}

	if analyzer.CallTargetsSeam(gf, call, s.seam) {
		return true
	}

	key, ok := analyzer.SamePackageCallee(gf, call)

	return ok && s.wrappers.reachesSeam(pkgPath, key, 1)
}

// insideBlock reports whether pos lies within block (false for nil).
func insideBlock(block *ast.BlockStmt, pos token.Pos) bool {
	return block != nil && block.Pos() <= pos && pos <= block.End()
}
