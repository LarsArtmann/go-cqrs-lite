package lintutil_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

func TestWritePath_Negatives(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "negatives.go": negativesSrc})

	// A read after the dispatch still appears, with its real use, after
	// the dispatch in source order.
	fixture.assertPath(t, pathShape{
		name:       "addThenShow",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
		reads:      []readShape{{"GetContact", []useShape{{lintutil.ReadUseOther}}, lintutil.FindArgs{}}},
	})

	addThenShow := fixture.path(t, "addThenShow")

	if addThenShow.Dispatches[0].Pos >= addThenShow.Reads[0].Pos {
		t.Error("the dispatch must precede the read in source order")
	}

	// A method named Execute on a non-metaengine receiver is not a dispatch.
	fixture.assertNoPath(t, "runJob")

	// A function with neither reads nor dispatches yields no write path.
	fixture.assertNoPath(t, "health")
}

func TestWritePath_WrapperHops(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "wrapper.go": wrapperSrc})

	fixture.assertPath(t, pathShape{
		name:       "send",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
	})
	fixture.assertPath(t, pathShape{
		name:       "submit",
		handler:    true,
		dispatches: []dispatchShape{{"send", false, false}},
	})
	fixture.assertPath(t, pathShape{
		name:       "forward",
		handler:    true,
		dispatches: []dispatchShape{{"submit", false, false}},
	})

	// forward is three wrapper calls below the dispatcher: calling it
	// reaches no dispatch site within two hops.
	fixture.assertNoPath(t, "outermost")

	// A plain same-package function is matched as a wrapper by name too.
	fixture.assertPath(t, pathShape{
		name:       "forwardPlain",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
	})
	fixture.assertPath(t, pathShape{
		name:       "usePlain",
		handler:    true,
		dispatches: []dispatchShape{{"forwardPlain", false, false}},
	})
}

func TestWritePath_ValueGuards(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "guards.go": guardVariantsSrc})

	// A nil row refuses; both command fields come from the row.
	fixture.assertPath(t, pathShape{
		name:       "ensureContact",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
		reads: []readShape{{"GetContact", []useShape{
			{lintutil.ReadUseGuard},
			{lintutil.ReadUseCmdField},
			{lintutil.ReadUseCmdField},
		}, lintutil.FindArgs{}}},
	})

	// An empty scan refuses; the command takes a field of the first row.
	fixture.assertPath(t, pathShape{
		name:       "pickContact",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
		reads: []readShape{{"Find", []useShape{
			{lintutil.ReadUseGuard},
			{lintutil.ReadUseCmdField},
		}, lintutil.FindArgs{}}},
	})
}

func TestWritePath_DirectDispatchSurfaces(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "direct.go": directSrc})

	fixture.assertPath(t, pathShape{
		name:       "fanout",
		handler:    false,
		dispatches: []dispatchShape{{"DispatchTyped", true, false}, {"ExecuteCommand", true, false}, {"Execute", true, false}},
		// metaengine.Execute is a read API too: the spec lists it on both
		// surfaces, so the resolver reports it in both slices.
		reads: []readShape{{"Execute", nil, lintutil.FindArgs{}}},
	})
}

func TestWritePath_Positions(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "guard.go": guardSrc})
	path := fixture.path(t, "addContact")

	fixture.assertLine(t, "function", "guard.go", "func (a *API) addContact(", path.Pos)
	fixture.assertLine(t, "dispatch", "guard.go", `a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})`, path.Dispatches[0].Pos)
	fixture.assertLine(t, "read", "guard.go", "contact, err := a.sys.GetContact(", path.Reads[0].Pos)
	fixture.assertLine(t, "guard use", "guard.go", "if err != nil {", path.Reads[0].Uses[0].Pos)
	fixture.assertLine(t, "other use", "guard.go", "_ = contact", path.Reads[0].Uses[1].Pos)

	// The path carries the function's body, and its sites sit inside it.
	if path.Body == nil {
		t.Fatal("a function with a body must yield a write path that carries it")
	}

	if path.Body.Pos() > path.Reads[0].Pos || path.Reads[0].Pos >= path.Body.End() {
		t.Error("the read site must sit inside the body the path carries")
	}
}

func TestWritePath_TestFileAndNilArgumentsYieldNil(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "guard.go": guardSrc})

	file, err := parser.ParseFile(token.NewFileSet(), "guard_test.go", guardSrc, 0)
	if err != nil {
		t.Fatalf("parse the test file: %v", err)
	}

	testFile := &analyzer.GoFile{
		Path:   "guard_test.go",
		Pkg:    fixture.ctx.GoFiles[0].Pkg,
		AST:    file,
		IsTest: true,
	}

	if paths := lintutil.AnalyzeWritePaths(fixture.ctx, testFile); paths != nil {
		t.Errorf("a test file must yield nil, got %#v", paths)
	}

	if paths := lintutil.AnalyzeWritePaths(nil, testFile); paths != nil {
		t.Errorf("a nil context must yield nil, got %#v", paths)
	}

	if paths := lintutil.AnalyzeWritePaths(fixture.ctx, nil); paths != nil {
		t.Errorf("a nil file must yield nil, got %#v", paths)
	}
}

func TestWritePath_ConcurrentFirstCallsAgree(t *testing.T) {
	t.Parallel()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":              stubSystemPkg,
		"stub/go-cqrs-lite/metaengine/metaengine.go":      stubMetaenginePkg,
		"stub/go-error-family/errorfamily/errorfamily.go": stubErrorFamilyPkg,
		"sys.go":   supportSrc,
		"guard.go": guardSrc,
	}

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	var handlerFile *analyzer.GoFile

	for _, gf := range ctx.GoFiles {
		if filepath.Base(gf.Path) == "guard.go" {
			handlerFile = gf
		}
	}

	if handlerFile == nil {
		t.Fatal("the fixture file guard.go was not loaded")
	}

	// Several detectors ask for the same file at once while the fixpoint
	// indexes are still cold; every caller must see the same picture.
	const callers = 8

	results := make([][]lintutil.WritePath, callers)

	var wg sync.WaitGroup

	for i := range results {
		wg.Add(1)

		go func() {
			defer wg.Done()

			results[i] = lintutil.AnalyzeWritePaths(ctx, handlerFile)
		}()
	}

	wg.Wait()

	for i := 1; i < callers; i++ {
		if !reflect.DeepEqual(results[i], results[0]) {
			t.Fatalf("concurrent call %d disagrees:\n got %#v\nwant %#v", i, results[i], results[0])
		}
	}

	// guard.go holds one write path: the handler (its wrapper lives in sys.go).
	if len(results[0]) != 1 || results[0][0].Name != "addContact" {
		t.Fatalf("expected the handler as the only write path, got %#v", results[0])
	}
}
