package lintutil_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

func TestWritePath_GuardShape(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "guard.go": guardSrc})

	// The handler reads through the accessor, answers a refusal on the
	// read's error, and dispatches through the one-hop wrapper defined in
	// another file of the package.
	fixture.assertPath(t, pathShape{
		name:       "addContact",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
		reads: []readShape{{
			"GetContact",
			[]useShape{{lintutil.ReadUseGuard}, {lintutil.ReadUseOther}},
			lintutil.FindArgs{},
		}},
	})

	// The wrapper itself dispatches directly; the accessor only reads.
	fixture.assertPath(t, pathShape{
		name:       "dispatch",
		handler:    true,
		dispatches: []dispatchShape{{"Dispatch", true, false}},
	})
	fixture.assertPath(t, pathShape{
		name:  "GetContact",
		reads: []readShape{{"ExecuteTyped", nil, lintutil.FindArgs{}}},
	})

	// The error helper neither dispatches nor reads.
	fixture.assertNoPath(t, "fail")
}

func TestWritePath_ReadModifyWrite(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "update.go": updateSrc})

	// Plain error propagation (return err) is not a guard; copying a field
	// of the row into the command literal is the command-field use.
	fixture.assertPath(t, pathShape{
		name:       "updateContact",
		handler:    false,
		dispatches: []dispatchShape{{"Dispatch", true, false}},
		reads:      []readShape{{"GetContact", []useShape{{lintutil.ReadUseCmdField}}, lintutil.FindArgs{}}},
	})

	// Handing the whole row to a command field counts the same way.
	fixture.assertPath(t, pathShape{
		name:       "replaceDeal",
		handler:    false,
		dispatches: []dispatchShape{{"Dispatch", true, false}},
		reads:      []readShape{{"GetContact", []useShape{{lintutil.ReadUseCmdField}}, lintutil.FindArgs{}}},
	})
}

func TestWritePath_AccessorFixpoint(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "accessor.go": accessorSrc})

	// companyByID reaches system.Find through FindCompanies (two hops), so
	// a call to it is a read site. Its result is ranged over, the loop
	// variable picks a row in an if that returns, and a row is returned.
	fixture.assertPath(t, pathShape{
		name: "companyByID",
		reads: []readShape{{"FindCompanies", []useShape{
			{lintutil.ReadUseOther},
			{lintutil.ReadUseGuard},
			{lintutil.ReadUseOther},
		}, lintutil.FindArgs{}}},
	})

	fixture.assertPath(t, pathShape{
		name:  "FindCompanies",
		reads: []readShape{{"Find", nil, lintutil.FindArgs{Where: true}}},
	})

	// Two accessors deep, the read's error still answers a refusal.
	fixture.assertPath(t, pathShape{
		name:    "showCompany",
		handler: true,
		reads: []readShape{{
			"companyByID",
			[]useShape{{lintutil.ReadUseGuard}, {lintutil.ReadUseOther}},
			lintutil.FindArgs{},
		}},
	})
}

func TestWritePath_FindArgs(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "findargs.go": findArgsSrc})

	// Only Limit is passed; OrderBy and the others stay unset.
	fixture.assertPath(t, pathShape{
		name:  "recentTasks",
		reads: []readShape{{"Find", []useShape{{lintutil.ReadUseOther}}, lintutil.FindArgs{Limit: true}}},
	})

	// An opts... spread makes no option certain.
	fixture.assertPath(t, pathShape{
		name:  "allTasks",
		reads: []readShape{{"Find", []useShape{{lintutil.ReadUseOther}}, lintutil.FindArgs{}}},
	})
}

func TestWritePath_DispatchInLoop(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "loop.go": loopSrc})

	fixture.assertPath(t, pathShape{
		name:       "importContacts",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, true}},
	})
}

func TestWritePath_IsHandler(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "handler.go": handlerSrc})

	if plain := fixture.path(t, "lookupPlain"); plain.IsHandler {
		t.Error("a context.Context parameter must not mark a function as handler")
	}

	if handler := fixture.path(t, "lookupHandler"); !handler.IsHandler {
		t.Error("(w http.ResponseWriter, r *http.Request) must mark a function as handler")
	}
}

func TestWritePath_TopLevelFunctionLiteral(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "literal.go": literalSrc})

	// A package-level function literal is a write path of its own, with an
	// empty name; a bare return on the read's error is no refusal.
	fixture.assertPath(t, pathShape{
		name:    "",
		handler: true,
		reads:   []readShape{{"GetContact", []useShape{{lintutil.ReadUseOther}}, lintutil.FindArgs{}}},
	})

	// The closure mounted by register() belongs to no walked function, so
	// register reaches neither a read nor a dispatch.
	fixture.assertNoPath(t, "register")
}
