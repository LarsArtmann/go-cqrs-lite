package lintutil_test

import (
	"maps"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

func TestWritePath_AccessorResolvedByPackage(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, precisionSources())

	// Package a's New reads the thing projection and package b's New is a
	// constructor: of the two calls in assemble only a.New is a read site,
	// and its row reaches the command literal.
	fixture.assertPath(t, pathShape{
		name:       "assemble",
		handler:    false,
		dispatches: []dispatchShape{{"Dispatch", true, false}},
		reads:      []readShape{{"New", []useShape{{lintutil.ReadUseCmdField}}, lintutil.FindArgs{}}},
	})

	read := fixture.path(t, "assemble").Reads[0]
	fixture.assertLine(t, "read", "assemble.go", `thing, err := a.New(ctx, sys, "t1")`, read.Pos)

	// The accessor's own path reads system.Get; the constructor yields none.
	fixture.assertPathIn(t, "a.go", pathShape{
		name:  "New",
		reads: []readShape{{"Get", nil, lintutil.FindArgs{}}},
	})

	if paths := fixture.paths["b.go"]; len(paths) != 0 {
		t.Errorf("package b's constructor must yield no write path, got %#v", paths)
	}
}

func TestWritePath_SameNameElsewhereIsNotARead(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, precisionSources())

	// The decoy package reads projections under the very names the root
	// package uses to hand a command over, to fold the journal and to parse
	// a line. None of those calls is a read site.
	fixture.assertPath(t, pathShape{
		name:       "handOver",
		dispatches: []dispatchShape{{"Dispatch", true, false}},
	})
	fixture.assertPath(t, pathShape{
		name:       "renameDeal",
		dispatches: []dispatchShape{{"Dispatch", true, false}},
	})
	fixture.assertPath(t, pathShape{
		name:       "parseThenDispatch",
		dispatches: []dispatchShape{{"Dispatch", true, false}},
	})

	// The journal fold reaches no projection read API: it is no accessor,
	// so its call is no read and it yields no write path of its own.
	fixture.assertNoPathIn(t, "handover.go", "dealState")

	// Even a Dispatch that reads a projection before it hands over is no
	// read at the call site: the read is the facade's own, and the facade
	// is an accessor like any other.
	fixture.assertPathIn(t, "checked.go", pathShape{
		name:       "Dispatch",
		dispatches: []dispatchShape{{"Dispatch", true, false}},
		reads:      []readShape{{"Load", nil, lintutil.FindArgs{}}},
	})
	fixture.assertPath(t, pathShape{
		name:       "handOverChecked",
		dispatches: []dispatchShape{{"Dispatch", true, false}},
	})

	// The decoys themselves do read: matched by name alone, they would
	// have turned every call above into a read site.
	for _, decoy := range []struct{ name, read string }{
		{"Dispatch", "Find"},
		{"dealState", "Get"},
		{"ParseVerdict", "Get"},
	} {
		fixture.assertPathIn(t, "decoy.go", pathShape{
			name:  decoy.name,
			reads: []readShape{{decoy.read, nil, lintutil.FindArgs{}}},
		})
	}
}

func TestWritePath_AccessorResolvedByReceiver(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, precisionSources())

	// Sys.GetContact reads and Cache.GetContact does not: the cache call in
	// readThrough is no read site. The call through the Contacts interface
	// is one: the checker names the interface, and its package declares the
	// accessor (the residual ambiguity of interface selections).
	fixture.assertPath(t, pathShape{
		name:  "readThrough",
		reads: []readShape{{"GetContact", nil, lintutil.FindArgs{}}},
	})

	read := fixture.path(t, "readThrough").Reads[0]
	fixture.assertLine(t, "read", "handover.go", `_, err = contacts.GetContact(ctx, "c1")`, read.Pos)
}

func TestWritePath_FallbackWithoutTypeInformation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		drop func(*analyzer.AnalysisContext)
	}{
		{name: "empty type maps", drop: func(*analyzer.AnalysisContext) {}},
		{name: "no type information", drop: dropTypeInformation},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := buildWritePathsUntyped(t, tc.drop, map[string]string{
				"untyped.go":         untypedSrc,
				"pkg/decoy/decoy.go": decoyPkg,
			})

			// The deals value cannot be placed: the accessor's name still
			// reads, the constructor's name never does, and the same-file
			// wrapper is still found by name.
			fixture.assertPath(t, pathShape{
				name:       "importDeal",
				handler:    false,
				dispatches: []dispatchShape{{"dispatch", false, false}},
				reads:      []readShape{{"GetContact", nil, lintutil.FindArgs{}}},
			})

			// A New and a Dispatch in another package do read: the exclusions
			// are what keep deals.New and deals.Dispatch non-reads.
			fixture.assertPath(t, pathShape{
				name:       "handOverDeals",
				handler:    false,
				dispatches: []dispatchShape{{"Dispatch", true, false}},
			})

			fixture.assertPathIn(t, "decoy.go", pathShape{
				name:  "New",
				reads: []readShape{{"Get", nil, lintutil.FindArgs{}}},
			})
			fixture.assertPathIn(t, "decoy.go", pathShape{
				name:  "Dispatch",
				reads: []readShape{{"Find", nil, lintutil.FindArgs{}}},
			})
		})
	}
}

// buildWritePathsUntyped analyses the stub packages plus the given files
// without type information: BuildContextFromSource gives every file empty
// type maps, and drop can take even those away.
func buildWritePathsUntyped(
	t *testing.T,
	drop func(*analyzer.AnalysisContext),
	appFiles map[string]string,
) writePathFixture {
	t.Helper()

	sources := stubSources()
	maps.Copy(sources, appFiles)

	ctx := analyzer.BuildContextFromSource(t, sources)
	drop(ctx)

	return indexWritePaths(ctx, sources)
}

// dropTypeInformation leaves every file without any type information.
func dropTypeInformation(ctx *analyzer.AnalysisContext) {
	for _, gf := range ctx.GoFiles {
		gf.Pkg.TypesInfo = nil
	}
}
