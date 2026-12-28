package lintutil_test

import (
	"go/token"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// sitesSrc is the minimal write path with one read and one dispatch: the
// read's error answers a refusal (the guard use), a field of the row is
// copied into the command literal (the command-field use), and the command
// is handed straight to the system.
const sitesSrc = `package main

import (
	"net/http"

	errorfamily "test.example/stub/go-error-family/errorfamily"
)

// guardAndCopy refuses when the contact is missing, copies its id into the
// command and dispatches the command directly.
func (a *API) guardAndCopy(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	if err := a.sys.Dispatch(r.Context(), DealAddContactCmd{DealID: "d1", ContactID: contact.ID}); err != nil {
		a.fail(w, r, err)
	}
}
`

// sitesFixture analyses supportSrc plus sitesSrc.
func sitesFixture(t *testing.T) writePathFixture {
	t.Helper()

	return buildWritePaths(t, map[string]string{"sys.go": supportSrc, "sites.go": sitesSrc})
}

// soleDispatch returns the one dispatch site of the function.
func soleDispatch(t *testing.T, path lintutil.WritePath) lintutil.DispatchSite {
	t.Helper()

	var dispatches []lintutil.DispatchSite = path.Dispatches
	if len(dispatches) != 1 {
		t.Fatalf("%s: Dispatches = %+v, want exactly one site", path.Name, dispatches)
	}

	return dispatches[0]
}

// soleRead returns the one read site of the function.
func soleRead(t *testing.T, path lintutil.WritePath) lintutil.ReadSite {
	t.Helper()

	var reads []lintutil.ReadSite = path.Reads
	if len(reads) != 1 {
		t.Fatalf("%s: Reads = %+v, want exactly one site", path.Name, reads)
	}

	return reads[0]
}

// assertInsideBody fails unless pos lies within the function's body.
func assertInsideBody(t *testing.T, what string, path lintutil.WritePath, pos token.Pos) {
	t.Helper()

	if !(path.Body.Pos() < pos && pos < path.Body.End()) {
		t.Errorf("%s: position %d lies outside the function body [%d, %d]",
			what, pos, path.Body.Pos(), path.Body.End())
	}
}

// TestWritePath_DispatchSite pins one dispatch site as the analyzer reports
// it: the callee's name, the call's own position inside the function body,
// and the classification (a dispatch method is direct; a loop would mark it).
func TestWritePath_DispatchSite(t *testing.T) {
	t.Parallel()

	fixture := sitesFixture(t)
	path := fixture.pathInFile(t, "sites.go", "guardAndCopy")
	site := soleDispatch(t, path)

	if site.Callee != "Dispatch" || !site.Direct || site.InLoop {
		t.Errorf("dispatch site = %+v, want a direct Dispatch outside a loop", site)
	}

	assertInsideBody(t, "dispatch site", path, site.Pos)
	fixture.assertLine(t, "dispatch site", "sites.go",
		"a.sys.Dispatch(r.Context(), DealAddContactCmd{", site.Pos)
}

// dispatchFlagCases are the fixture shapes a dispatch site is classified by:
// a dispatch method, a wrapper call, and a wrapper call inside a loop.
var dispatchFlagCases = []struct { //nolint:gochecknoglobals // constant fixture table
	name, file, src, fn, line string
	callee                    string
	direct, inLoop            bool
}{
	{
		name: "dispatch method", file: "update.go", src: updateSrc, fn: "updateContact",
		line:   "return a.sys.Dispatch(ctx, UpdateContactCmd{Email: view.Email})",
		callee: "Dispatch", direct: true,
	},
	{
		name: "wrapper call", file: "guard.go", src: guardSrc, fn: "addContact",
		line:   `a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})`,
		callee: "dispatch",
	},
	{
		name: "wrapper call in a loop", file: "loop.go", src: loopSrc, fn: "importContacts",
		line:   `a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: id})`,
		callee: "dispatch", inLoop: true,
	},
}

// TestDispatchSite_Flags pins the classification across the fixture shapes:
// only a dispatch method is direct, a wrapper call carries the wrapper's
// name, and a loop marks the site.
func TestDispatchSite_Flags(t *testing.T) {
	t.Parallel()

	for _, tt := range dispatchFlagCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, tt.file: tt.src})
			site := soleDispatch(t, fixture.pathInFile(t, tt.file, tt.fn))

			if site.Callee != tt.callee || site.Direct != tt.direct || site.InLoop != tt.inLoop {
				t.Errorf("dispatch site = %+v, want callee %q, direct %t, in loop %t",
					site, tt.callee, tt.direct, tt.inLoop)
			}

			fixture.assertLine(t, "dispatch site", tt.file, tt.line, site.Pos)
		})
	}
}

// TestWritePath_ReadSite pins one read site: the accessor's name, the call's
// own position inside the function body, and no Find options, since the read
// reaches the projection through the accessor. A direct system.Find names
// the read API itself and records the options it passes.
func TestWritePath_ReadSite(t *testing.T) {
	t.Parallel()

	fixture := sitesFixture(t)
	path := fixture.pathInFile(t, "sites.go", "guardAndCopy")
	read := soleRead(t, path)

	if read.Callee != "GetContact" || read.FindArgs != (lintutil.FindArgs{}) {
		t.Errorf("read site = %+v, want GetContact without Find options", read)
	}

	assertInsideBody(t, "read site", path, read.Pos)
	fixture.assertLine(t, "read site", "sites.go", `contact, err := a.sys.GetContact(r.Context(), "c1")`, read.Pos)

	direct := buildWritePaths(t, map[string]string{"sys.go": supportSrc, "findargs.go": findArgsSrc})
	var finds []lintutil.ReadSite = direct.pathInFile(t, "findargs.go", "recentTasks").Reads
	if len(finds) != 1 || finds[0].Callee != "Find" || finds[0].FindArgs != (lintutil.FindArgs{Limit: true}) {
		t.Fatalf("direct Find read = %+v, want one Find site with Limit", finds)
	}

	direct.assertLine(t, "direct read site", "findargs.go",
		`tasks, err := system.Find[TaskView](ctx, sys, "tasks", system.Limit(10))`, finds[0].Pos)
}

// TestWritePath_ReadUse pins the uses of one read's result, in source order:
// the refusal on the read's error is a guard positioned at the if statement,
// and the field copied into the command literal is the command-field use at
// the occurrence itself.
func TestWritePath_ReadUse(t *testing.T) {
	t.Parallel()

	fixture := sitesFixture(t)
	path := fixture.pathInFile(t, "sites.go", "guardAndCopy")

	var uses []lintutil.ReadUse = soleRead(t, path).Uses
	want := []lintutil.ReadUseKind{lintutil.ReadUseGuard, lintutil.ReadUseCmdField}
	if len(uses) != len(want) {
		t.Fatalf("uses = %+v, want kinds %v", uses, want)
	}

	for i, use := range uses {
		if use.Kind != want[i] {
			t.Errorf("use %d = %+v, want kind %v", i, use, want[i])
		}

		assertInsideBody(t, "use", path, use.Pos)
	}

	if !(uses[0].Pos < uses[1].Pos) {
		t.Errorf("uses %v are not in source order", uses)
	}

	fixture.assertLine(t, "guard use", "sites.go", "if err != nil {", uses[0].Pos)
	fixture.assertLine(t, "command-field use", "sites.go", "ContactID: contact.ID", uses[1].Pos)
}

// readUseCases are the fixture shapes a read's result is consumed by, with
// the kinds they yield in source order.
var readUseCases = []struct { //nolint:gochecknoglobals // constant fixture table
	name, file, src, fn string
	want                []lintutil.ReadUseKind
}{
	{
		name: "plain error propagation is no guard", file: "update.go", src: updateSrc, fn: "updateContact",
		want: []lintutil.ReadUseKind{lintutil.ReadUseCmdField},
	},
	{
		name: "refusal on the read's error", file: "guard.go", src: guardSrc, fn: "addContact",
		want: []lintutil.ReadUseKind{lintutil.ReadUseGuard, lintutil.ReadUseOther},
	},
	{
		name: "a row merely rendered", file: "accessor.go", src: accessorSrc, fn: "showCompany",
		want: []lintutil.ReadUseKind{lintutil.ReadUseGuard, lintutil.ReadUseOther},
	},
}

// TestReadUse_Kinds pins the use kinds across the fixture shapes: a field
// copied into a command, a refusal on the error, and a result that reaches
// neither.
func TestReadUse_Kinds(t *testing.T) {
	t.Parallel()

	for _, tt := range readUseCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixture := buildWritePaths(t, map[string]string{"sys.go": supportSrc, tt.file: tt.src})
			var uses []lintutil.ReadUse = soleRead(t, fixture.pathInFile(t, tt.file, tt.fn)).Uses

			kinds := make([]lintutil.ReadUseKind, len(uses))
			for i, use := range uses {
				kinds[i] = use.Kind
			}

			if len(kinds) != len(tt.want) {
				t.Fatalf("use kinds = %v, want %v", kinds, tt.want)
			}

			for i, kind := range kinds {
				if kind != tt.want[i] {
					t.Errorf("use %d kind = %v, want %v", i, kind, tt.want[i])
				}
			}
		})
	}
}
