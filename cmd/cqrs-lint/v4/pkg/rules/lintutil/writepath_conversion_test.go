package lintutil_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

func TestWritePath_ConversionIsNotAnAccessorCall(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, conversionSources())

	// The accessor is app.Sys.Verdict; the parser only converts to the type
	// of the same name, so it is no accessor and reads nothing itself.
	fixture.assertPathIn(t, "app.go", pathShape{
		name:  "Verdict",
		reads: []readShape{{"Get", nil, lintutil.FindArgs{}}},
	})
	fixture.assertNoPathIn(t, "evidence.go", "Parse")

	// The handler's call to evidence.Parse is no read site: the path has no
	// Reads entry at all, so none with Callee "Parse".
	fixture.assertPath(t, pathShape{
		name:       "decideFromEvidence",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
	})
}

func TestWritePath_TypeParameterConversionIsNoEdge(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, conversionSources())

	// An accessor is named T, as the type parameter parseAs converts to.
	fixture.assertPathIn(t, "decoy.go", pathShape{
		name:  "T",
		reads: []readShape{{"Find", nil, lintutil.FindArgs{}}},
	})

	// The conversion is no call to it: the helper is no accessor.
	fixture.assertNoPath(t, "parseAs")
	fixture.assertPath(t, pathShape{
		name:       "decideFromText",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
	})
}

func TestWritePath_BuiltinsAreNoEdge(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, conversionSources())

	// Accessors carry the names of the builtins tally calls. A method may
	// be named len, append or make: predeclared identifiers are not
	// reserved, so the stub compiles as written.
	for _, name := range []string{"len", "append", "make"} {
		fixture.assertPathIn(t, "decoy.go", pathShape{
			name:  name,
			reads: []readShape{{"Get", nil, lintutil.FindArgs{}}},
		})
	}

	// The builtins are no calls to them: tally is no accessor.
	fixture.assertNoPath(t, "tally")
	fixture.assertPath(t, pathShape{
		name:       "decideByTally",
		handler:    true,
		dispatches: []dispatchShape{{"dispatch", false, false}},
	})
}

func TestWritePath_CallThroughValueIsUntracked(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, conversionSources())

	// A projection reader and a dispatch wrapper both carry the name of the
	// field and of the closure.
	fixture.assertPathIn(t, "decoy.go", pathShape{
		name:  "lookup",
		reads: []readShape{{"Get", nil, lintutil.FindArgs{}}},
	})
	fixture.assertPath(t, pathShape{
		name:       "renameViaWrapper",
		dispatches: []dispatchShape{{"lookup", false, false}},
	})

	// The call through the field, and the one through the closure, are
	// neither a read site nor a dispatch site: only the direct dispatch is
	// left in each path.
	for _, name := range []string{"renameField", "renameByClosure"} {
		fixture.assertPath(t, pathShape{
			name:       name,
			dispatches: []dispatchShape{{"Dispatch", true, false}},
		})
	}
}
