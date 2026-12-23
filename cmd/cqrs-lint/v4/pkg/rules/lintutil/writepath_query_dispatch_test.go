package lintutil_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// A dispatch on a query dispatcher is a read: it is no dispatch site,
// neither directly nor through a wrapper. The shapes below are the ones
// that made a read handler (a page and its total) look like a process.

func TestWritePath_QueryDispatchIsNoDispatchSite(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, queryDispatchSources())

	// (a) A page and its total through *query.Dispatcher: a handler with
	// zero dispatch sites. The direct system.Get only gives the function
	// a write path: a function without any site yields none.
	fixture.assertPath(t, pathShape{
		name:    "ListItems",
		handler: true,
		reads:   []readShape{{"Get", nil, lintutil.FindArgs{}}},
	})
}

func TestWritePath_CommandDispatchIsUnchanged(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, queryDispatchSources())

	// (b) The same shape on *command.Dispatcher: two dispatch sites.
	fixture.assertPath(t, pathShape{
		name:       "AddItems",
		handler:    true,
		dispatches: []dispatchShape{{"Dispatch", true, false}, {"Dispatch", true, false}},
	})
}

func TestWritePath_QueryHelperIsNoWrapper(t *testing.T) {
	t.Parallel()

	fixture := buildWritePaths(t, queryDispatchSources())

	// (c) itemPage's only call is q.Dispatch on *query.Dispatcher: it is
	// no wrapper, so the handler calling it twice has zero dispatch sites.
	fixture.assertNoPath(t, "itemPage")
	fixture.assertPath(t, pathShape{
		name:    "ShowItems",
		handler: true,
		reads:   []readShape{{"Get", nil, lintutil.FindArgs{}}},
	})
}

func TestWritePath_QueryDispatchWithoutTypeInformation(t *testing.T) {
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
			t.Parallel()

			// (d) Syntax-only: the receiver's name decides. qryDisp is a
			// query dispatcher, cmdDisp is not.
			sources := map[string]string{"query_untyped.go": queryUntypedSrc}
			ctx := analyzer.BuildContextFromSource(t, sources)
			tc.drop(ctx)

			fixture := indexWritePaths(ctx, sources)

			fixture.assertNoPath(t, "ListItems")
			fixture.assertPath(t, pathShape{
				name:       "AddItems",
				handler:    true,
				dispatches: []dispatchShape{{"Dispatch", true, false}, {"Dispatch", true, false}},
			})
			fixture.assertNoPath(t, "itemPage")
			fixture.assertNoPath(t, "ShowItems")
		})
	}
}

// queryDispatchSources is the typed module of the query-dispatch tests:
// the dispatcher stubs and the handlers that use them.
func queryDispatchSources() map[string]string {
	return map[string]string{
		"stub/go-cqrs-lite/query/query.go":     stubQueryPkg,
		"stub/go-cqrs-lite/command/command.go": stubCommandPkg,
		"queryhandler.go":                      queryHandlerSrc,
	}
}
