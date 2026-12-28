package architecture_test

// Delivery-adapter fixtures of the E028 tests, in the style of a consumer
// application with two delivery adapters: an HTTP API (httpapi) and a
// machine API (machineapi), each holding request handlers. A file's
// directory names its package (e028PkgPath/<dir>), and every file belongs to
// the e028Module module unless a test lists it under another one. The
// silent shapes: a views package, a library package, a handler that sits
// only inside a function literal, a lookalike Request type of the
// application's own web package, a dependency outside the run, generated
// code, and test files (as the importer, and as the only handler holder).

import (
	"fmt"
	"strings"
)

// e028PkgPath is the import path prefix of the fixture packages.
const e028PkgPath = "example.com/crm/internal"

// e028HTTPAPI is the HTTP adapter, the importing package of most fixtures.
const e028HTTPAPI = e028PkgPath + "/httpapi"

// e028MachineAPI is the machine API adapter, the imported package of most
// fixtures.
const e028MachineAPI = e028PkgPath + "/machineapi"

// e028ReportAPI is the imported package of the control pair.
const e028ReportAPI = e028PkgPath + "/reportapi"

// e028Views is the views package: no request handler.
const e028Views = e028PkgPath + "/views"

// e028Module is the go.mod directory of every fixture file unless a test
// lists the file under another module.
const e028Module = "/repo/crm"

// e028ImporterFmt renders a delivery adapter file of the package named by
// the first verb: a handler that imports the package at the second verb and
// delegates its rendering to it under the qualifier of the third verb.
const e028ImporterFmt = `package %s

import (
	"net/http"

	%s
)

// Server serves the package's API.
type Server struct{}

// create renders the creation form.
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	%s.Render(w)
}`

// e028Importer is a delivery adapter file of the package pkg: its handler
// imports the package at path and delegates its rendering to it.
func e028Importer(pkg, path string) string {
	qualifier := path[strings.LastIndex(path, "/")+1:]

	return fmt.Sprintf(e028ImporterFmt, pkg, `"`+path+`"`, qualifier)
}

// e028MachineAPISrc is the machine API adapter: a handler beside the
// rendering the HTTP adapter wants to reuse.
const e028MachineAPISrc = `package machineapi

import "net/http"

// API serves the machine API.
type API struct{}

// list answers a lookup.
func (a *API) list(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// Render writes the shared rendering.
func Render(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
}`

// e028RequestOnlySrc is the machine API package whose only function with
// a request parameter reads the request: a helper, so no delivery adapter.
const e028RequestOnlySrc = `package machineapi

import "net/http"

// API serves the machine API.
type API struct{}

// parse reads the lookup parameters of the request.
func (a *API) parse(r *http.Request) error {
	return r.ParseForm()
}`

// e028ViewsSrc holds views only: a struct and a render function without
// request parameters, so it is no delivery adapter.
const e028ViewsSrc = `package views

// Page is one rendered page.
type Page struct {
	Title string
}

// Render renders the page.
func Render(page Page) (string, error) {
	return "<h1>" + page.Title + "</h1>", nil
}`

// e028LibrarySrc is a library package with no handler that imports the
// machine API adapter.
const e028LibrarySrc = `package client

import "example.com/crm/internal/machineapi"

// Pull keeps the adapter linked in.
func Pull() {
	_ = machineapi.Render
}`

// e028PlainHTTPAPISrc is the HTTP adapter without a cross-adapter import:
// the handler holder of the packages whose importing file is another one.
const e028PlainHTTPAPISrc = `package httpapi

import "net/http"

// Server serves the HTML API.
type Server struct{}

// show renders a page.
func (s *Server) show(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`

// e028LiteralHandlerSrc is the HTTP adapter whose only handler sits inside
// a function literal: the package declares none.
const e028LiteralHandlerSrc = `package httpapi

import (
	"net/http"

	"example.com/crm/internal/machineapi"
)

// handle is installed by the router.
var handle = func(w http.ResponseWriter, r *http.Request) {
	machineapi.Render(w)
}`

// e028AliasedImporterSrc imports the machine API adapter under an alias:
// the import path is what the rule reads.
const e028AliasedImporterSrc = `package httpapi

import (
	"net/http"

	api "example.com/crm/internal/machineapi"
)

// Server serves the HTML API.
type Server struct{}

// create renders the creation form.
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	api.Render(w)
}`

// e028GeneratedImporterSrc carries the generated-code header above an
// import of the machine API adapter.
const e028GeneratedImporterSrc = `// Code generated by crm-routes. DO NOT EDIT.

package httpapi

import "example.com/crm/internal/machineapi"

// Routes wires the generated routes.
func Routes() {
	_ = machineapi.Render
}`

// e028TestImporterSrc is a test file of the HTTP adapter that imports the
// machine API adapter.
const e028TestImporterSrc = `package httpapi_test

import (
	"testing"

	"example.com/crm/internal/machineapi"
)

// TestRoutes checks the routes.
func TestRoutes(t *testing.T) {
	_ = machineapi.Render
}`

// e028GeneratedHandlerSrc carries the generated-code header above a
// handler: the only one of its package.
const e028GeneratedHandlerSrc = `// Code generated by crm-api. DO NOT EDIT.

package machineapi

import "net/http"

// List answers a lookup.
func List(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`

// e028TestHandlerSrc is a test file holding the only handler of its
// package.
const e028TestHandlerSrc = `package machineapi

import (
	"net/http"
	"testing"
)

// TestList answers a lookup from the test server.
func TestList(t *testing.T) {
	http.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}`

// e028AliasedHTTPSrc imports net/http under another name: the handler
// still counts, by the qualified name of its parameter types.
const e028AliasedHTTPSrc = `package machineapi

import gohttp "net/http"

// API serves the machine API.
type API struct{}

// list answers a lookup.
func (a *API) list(w gohttp.ResponseWriter, r *gohttp.Request) {
	w.WriteHeader(gohttp.StatusOK)
}`

// e028LookalikeSrc takes the application's own web.Request type: a name
// that merely shares net/http's is no request handler.
const e028LookalikeSrc = `package machineapi

import "example.com/crm/internal/web"

// API serves the machine API.
type API struct{}

// list answers a lookup from the application's own request type.
func (a *API) list(w web.Writer, r *web.Request) {
	w.WriteHeader(web.StatusOK)
}`

// e028AliasedRequestSrc declares its request type through a local alias
// of net/http's: only the type checker sees through the alias.
const e028AliasedRequestSrc = `package machineapi

import "net/http"

// Request is the machine API's name for net/http's request.
type Request = http.Request

// API serves the machine API.
type API struct{}

// list answers a lookup.
func (a *API) list(w http.ResponseWriter, r *Request) {
	w.WriteHeader(http.StatusOK)
}`

// e028TypedImporterSrc is the HTTP adapter of the typed fixture: it
// imports test.example/machineapi, the module path of BuildContextWithTypes.
const e028TypedImporterSrc = `package httpapi

import (
	"net/http"

	"test.example/machineapi"
)

// create delegates its lookup to the machine API adapter.
func create(w http.ResponseWriter, r *http.Request) {
	_ = machineapi.API{}
}`

// e028ReportAPISrc is the second adapter of the control pair.
const e028ReportAPISrc = `package reportapi

import "net/http"

// Report serves the report API.
type Report struct{}

// show answers a report request.
func (rep *Report) show(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`

// e028ControlFiles are the files of the control pair every silent test
// runs beside its fixture: two adapters of the default module, which must
// report exactly once, so the silence is the shape under test and not a
// detector that never looked at the run.
func e028ControlFiles() map[string]string {
	return map[string]string{
		"auditapi/audit.go":   e028Importer("auditapi", e028ReportAPI),
		"reportapi/report.go": e028ReportAPISrc,
	}
}
