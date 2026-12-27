package analyzer

// CollectTestImportPaths returns the sorted, deduplicated import paths declared
// in _test.go files of the modules that count as the analyzed root's own
// evidence (ResolveEvidenceScope: the module at root plus its go.work members;
// a nested module that is not a member is not walked). It is the standalone
// form of the test-import half of AnalysisContext.ScorecardEvidence.
//
// The typed package load runs with Tests: false (loader.go), so test files
// appear in neither pkg.Imports nor ctx.GoFiles, so test-only modules
// (systemscenario, scenario, the stack/memory test preset) are structurally
// invisible to DetectUsedModules without this walk, and their scorecard rows
// can never leave "missing" no matter how faithfully the consumer follows
// the ADR-0153 testing pattern. Imports need no type information, so plain
// go/parser with parser.ImportsOnly keeps the walk cheap.
//
// Best effort by design: a _test.go file that does not parse is skipped (the
// heavy loader owns module-graph error reporting; a broken test file must
// not kill the scorecard), while filesystem-level walk errors fail loudly.
func CollectTestImportPaths(root string) ([]string, error) {
	scope, err := ResolveEvidenceScope(root)
	if err != nil {
		return nil, err
	}

	return scope.collectTestImportPaths()
}
