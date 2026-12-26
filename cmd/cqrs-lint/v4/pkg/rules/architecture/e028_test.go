package architecture_test

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E028: a delivery adapter imports another delivery adapter ---

// e028WantMessage and e028WantSuggestion are the rule's fixed texts.
const e028WantMessage = "delivery adapter package %q imports delivery adapter package %q: " +
	"each adapter owns its handlers, shared code belongs in a package without handlers"

// e028WantSuggestion is the rule's fixed suggestion.
const e028WantSuggestion = "Move the shared code into a package without request handlers " +
	"(the application system, a views package), or let one adapter call the other through the application layer"

// e028Findings runs the detector over a syntax-only analysis of the
// sources. A file's directory names its package (e028PkgPath/<dir>), and
// every file belongs to the e028Module module unless modules lists the
// file under another one.
func e028Findings(t *testing.T, sources map[string]string, modules map[string]string) []finding.Finding {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, sources)

	// BuildContextFromSource fabricates one package path per file and no
	// module; the rule reads both, so the tests set them.
	for _, gf := range ctx.GoFiles {
		gf.Pkg.PkgPath = e028PkgPath + "/" + filepath.Base(filepath.Dir(gf.Path))
		gf.ModuleDir = e028Module

		if module, ok := modules[gf.Path]; ok {
			gf.ModuleDir = module
		}
	}

	return ruletest.RunDetector(t, architecture.NewE028Detector(ctx))
}

// e028AssertSilent asserts that the sources report nothing and, so the
// check is not vacuous, that the control pair beside them in the same run
// reports exactly once.
func e028AssertSilent(t *testing.T, sources map[string]string, modules map[string]string) {
	t.Helper()

	ruletest.AssertRule(t, e028Findings(t, sources, modules), "E028", 0)

	withControl := maps.Clone(sources)
	maps.Copy(withControl, e028ControlFiles())

	ruletest.AssertRule(t, e028Findings(t, withControl, modules), "E028", 1)
}

// e028AssertAnchor fails when the finding is not anchored at the first
// character of site in the source of file (file, line and column).
func e028AssertAnchor(t *testing.T, f finding.Finding, file, src, site string) {
	t.Helper()

	offset := strings.Index(src, site)
	if offset < 0 {
		t.Fatalf("the fixture %s does not contain %q", file, site)
	}

	line := strings.Count(src[:offset], "\n") + 1
	column := offset - strings.LastIndex(src[:offset], "\n")

	if f.Position.File != finding.FilePath(file) || f.Position.Line != line || f.Position.Column != column {
		t.Errorf("the finding is anchored at %s:%d:%d, want the import at %s:%d:%d",
			f.Position.File, f.Position.Line, f.Position.Column, file, line, column)
	}
}

// e028AssertShape fails when the finding does not carry the rule's fixed
// metadata: warning severity, high confidence, the exact message naming
// both packages, the exact suggestion.
func e028AssertShape(t *testing.T, f finding.Finding, importer, imported string) {
	t.Helper()

	if f.Severity != finding.SeverityWarning {
		t.Errorf("severity is %s, want warning", f.Severity)
	}

	if f.Confidence != finding.ConfidenceHigh {
		t.Errorf("confidence is %s, want high", f.Confidence)
	}

	want := fmt.Sprintf(e028WantMessage, importer, imported)
	if f.Message != want {
		t.Errorf("message is %q, want %q", f.Message, want)
	}

	if f.Suggestion != e028WantSuggestion {
		t.Errorf("suggestion is %q, want %q", f.Suggestion, e028WantSuggestion)
	}
}

// The canonical shape: the HTTP adapter imports the machine API adapter,
// both hold handlers and both are packages of one module. One finding, at
// the import spec.
func TestE028_FiresOnHandlerPackageImportingHandlerPackage(t *testing.T) {
	t.Parallel()

	src := e028Importer("httpapi", e028MachineAPI)
	findings := e028Findings(t, map[string]string{
		"httpapi/create.go": src,
		"machineapi/api.go": e028MachineAPISrc,
	}, nil)
	ruletest.AssertRule(t, findings, "E028", 1)

	if len(findings) != 1 {
		return
	}

	e028AssertAnchor(t, findings[0], "httpapi/create.go", src, `"`+e028MachineAPI+`"`)
	e028AssertShape(t, findings[0], e028HTTPAPI, e028MachineAPI)
}

// A handler that takes only the request counts: no writer is needed.
func TestE028_FiresOnRequestOnlyHandler(t *testing.T) {
	t.Parallel()

	findings := e028Findings(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028RequestOnlySrc,
	}, nil)
	ruletest.AssertRule(t, findings, "E028", 1)
}

// The imported package holds views only: a struct and a render function
// without request parameters.
func TestE028_SilentWhenImportedPackageHoldsViewsOnly(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028Views),
		"views/views.go":    e028ViewsSrc,
	}, nil)
}

// The importer holds no handler: a library package may import an adapter.
func TestE028_SilentWhenImporterHoldsNoHandler(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"client/pull.go":    e028LibrarySrc,
		"machineapi/api.go": e028MachineAPISrc,
	}, nil)
}

// The imported package belongs to another module (a nested module of the
// repository): adapters are compared within a module only. The same
// sources report once when both packages share the module.
func TestE028_SilentAcrossModules(t *testing.T) {
	t.Parallel()

	sources := map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028MachineAPISrc,
	}

	e028AssertSilent(t, sources, map[string]string{"machineapi/api.go": e028Module + "/machineapi"})
	ruletest.AssertRule(t, e028Findings(t, sources, nil), "E028", 1)
}

// A test file is the importer: only production files carry an adapter's
// imports.
func TestE028_SilentOnTestFileImporter(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go":      e028PlainHTTPAPISrc,
		"httpapi/routes_test.go": e028TestImporterSrc,
		"machineapi/api.go":      e028MachineAPISrc,
	}, nil)
}

// A generated file is the importer: its imports are fixed in the
// generator, not in place.
func TestE028_SilentOnGeneratedImporter(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go":     e028PlainHTTPAPISrc,
		"httpapi/routes_gen.go": e028GeneratedImporterSrc,
		"machineapi/api.go":     e028MachineAPISrc,
	}, nil)
}

// e028IgnoredHandlerFiles are the files that hold the imported package's
// only handler without making it an adapter.
var e028IgnoredHandlerFiles = map[string]struct {
	file string
	src  string
}{
	"test file":      {"machineapi/handlers_test.go", e028TestHandlerSrc},
	"generated file": {"machineapi/api_gen.go", e028GeneratedHandlerSrc},
}

// Test files and generated files never make a package an adapter, even
// when they hold its only handler.
func TestE028_SilentWhenHandlersSitOnlyInTestOrGeneratedFiles(t *testing.T) {
	t.Parallel()

	for name, tc := range e028IgnoredHandlerFiles {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e028AssertSilent(t, map[string]string{
				"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
				tc.file:             tc.src,
			}, nil)
		})
	}
}

// The importing file's only handler sits inside a function literal: a
// literal is no handler declaration, so its package holds none.
func TestE028_SilentWhenOnlyHandlerIsAFunctionLiteral(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028LiteralHandlerSrc,
		"machineapi/api.go": e028MachineAPISrc,
	}, nil)
}

// The imported package is not part of the run (a dependency): the rule
// compares the packages of the analyzed target only.
func TestE028_SilentWhenImportedPackageIsOutsideTheRun(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", "github.com/fleet/machineapi"),
	}, nil)
}

// A parameter type that merely shares net/http's names (the application's
// own web.Request) is no request handler.
func TestE028_SilentOnLookalikeRequestType(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028LookalikeSrc,
	}, nil)
}

// Without type information the source form is read: an alias of net/http's
// request type is not seen, so the package is no adapter.
func TestE028_SilentOnAliasedRequestTypeWithoutTypeInformation(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028AliasedRequestSrc,
	}, nil)
}

// Two adapters in one run, each importing the other: one finding per
// import spec, each in its own file.
func TestE028_ReportsEachImportOfTwoMutualAdapters(t *testing.T) {
	t.Parallel()

	sources := map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028Importer("machineapi", e028HTTPAPI),
	}
	findings := e028Findings(t, sources, nil)
	ruletest.AssertRule(t, findings, "E028", 2)

	if len(findings) != 2 {
		return
	}

	e028AssertAnchor(t, findings[0], "httpapi/create.go", sources["httpapi/create.go"], `"`+e028MachineAPI+`"`)
	e028AssertAnchor(t, findings[1], "machineapi/api.go", sources["machineapi/api.go"], `"`+e028HTTPAPI+`"`)
	e028AssertShape(t, findings[1], e028MachineAPI, e028HTTPAPI)
}

// The adapter imports net/http under another name: the handler counts by
// the qualified name of its parameter types.
func TestE028_FiresThroughAliasedNetHTTPImport(t *testing.T) {
	t.Parallel()

	findings := e028Findings(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028AliasedHTTPSrc,
	}, nil)
	ruletest.AssertRule(t, findings, "E028", 1)
}

// The adapter imports the other under an alias: the import path is what
// the rule reads, and the finding sits at the start of the import spec.
func TestE028_FiresOnAliasedAdapterImport(t *testing.T) {
	t.Parallel()

	findings := e028Findings(t, map[string]string{
		"httpapi/create.go": e028AliasedImporterSrc,
		"machineapi/api.go": e028MachineAPISrc,
	}, nil)
	ruletest.AssertRule(t, findings, "E028", 1)

	if len(findings) != 1 {
		return
	}

	e028AssertAnchor(t, findings[0], "httpapi/create.go", e028AliasedImporterSrc, `api "`+e028MachineAPI+`"`)
}

// With type information the string form is the type checker's: a request
// type declared through a local alias of net/http's still counts.
func TestE028_FiresOnAliasedRequestTypeWithTypeInformation(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"httpapi/create.go": e028TypedImporterSrc,
		"machineapi/api.go": e028AliasedRequestSrc,
	})

	t.Cleanup(cleanup)

	for _, gf := range ctx.GoFiles {
		gf.ModuleDir = e028Module
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE028Detector(ctx)), "E028", 1)
}
