package architecture_test

import (
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The package fact of E028, measured on the fleet (2026-12-28): a package
// whose functions only read a request (form helpers), a package that only
// wraps handlers (an auth middleware), and a routing package that mounts
// the handlers of its own subpackage are not two adapters importing each
// other. A real handler holds both parameters, or the function returns a
// handler.

// e028FactorySrc is the machine API adapter whose handler is a factory: it
// returns a handler.
const e028FactorySrc = `package machineapi

import "net/http"

// API serves the machine API.
type API struct{}

// Lookup returns the lookup handler.
func (a *API) Lookup() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

// Render writes the shared rendering.
func Render(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
}`

// e028MiddlewareSrc is an auth middleware package: it wraps handlers and
// only reads the request itself.
const e028MiddlewareSrc = `package identity

import "net/http"

// Gate wraps every route behind the session check.
func Gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if public(r.URL.Path) {
			next.ServeHTTP(w, r)

			return
		}

		w.WriteHeader(http.StatusUnauthorized)
	})
}

// public reports whether the path needs no session.
func public(path string) bool {
	return path == "/login"
}`

// e028RequestReaderImporterSrc is an HTTP adapter file whose only function
// with a request parameter reads the request: it imports the machine API.
const e028RequestReaderImporterSrc = `package httpapi

import (
	"net/http"

	"example.com/crm/internal/machineapi"
)

// Server serves the package's API.
type Server struct{}

// form reads the form values of the request.
func (s *Server) form(r *http.Request) error {
	_ = machineapi.Render

	return r.ParseForm()
}`

// e028PagesSrc is the page handler package of the routing package server.
const e028PagesSrc = `package ui

import "net/http"

// Pages holds the page handlers.
type Pages struct{}

// create renders the creation form.
func (p *Pages) create(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`

// e028RouterSrc is the routing package server: it holds a health handler
// and mounts the page handlers of its own subpackage.
const e028RouterSrc = `package server

import (
	"net/http"

	"example.com/crm/internal/server/ui"
)

// Server serves the application.
type Server struct{}

// health answers the health probe.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// routes mounts the page handlers.
func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /contacts", (&ui.Pages{}).create)

	return mux
}`

// A function that returns a handler is a handler: the package is an
// adapter, and the HTTP adapter importing it is reported.
func TestE028_FiresOnHandlerFactory(t *testing.T) {
	t.Parallel()

	findings := e028Findings(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028FactorySrc,
	}, nil)
	ruletest.AssertRule(t, findings, "E028", 1)
}

// The imported package only reads requests: its functions are helpers, so
// it is no adapter.
func TestE028_SilentWhenTheImportedPackageOnlyReadsRequests(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028MachineAPI),
		"machineapi/api.go": e028RequestOnlySrc,
	}, nil)
}

// The importer only reads requests: a helper package may import an
// adapter.
func TestE028_SilentWhenTheImporterOnlyReadsRequests(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028RequestReaderImporterSrc,
		"machineapi/api.go": e028MachineAPISrc,
	}, nil)
}

// The imported package is middleware: it wraps handlers in a function
// literal and only reads the request itself, so it is infrastructure.
func TestE028_SilentOnAMiddlewarePackage(t *testing.T) {
	t.Parallel()

	e028AssertSilent(t, map[string]string{
		"httpapi/create.go": e028Importer("httpapi", e028Identity),
		"identity/gate.go":  e028MiddlewareSrc,
	}, nil)
}

// The imported package is a subpackage of the importer: the routing
// package mounts the page handlers of its own adapter. The same page
// package imported by a sibling adapter is reported.
func TestE028_SilentOnASubpackageOfTheSameAdapter(t *testing.T) {
	t.Parallel()

	findings := e028FindingsAt(t, map[string][2]string{
		"server/server.go": {e028RouterSrc, e028Router},
		"server/ui/ui.go":  {e028PagesSrc, e028RouterUI},
	})
	ruletest.AssertRule(t, findings, "E028", 0)

	sibling := e028Importer("httpapi", e028RouterUI)
	findings = e028FindingsAt(t, map[string][2]string{
		"httpapi/create.go": {sibling, e028HTTPAPI},
		"server/server.go":  {e028RouterSrc, e028Router},
		"server/ui/ui.go":   {e028PagesSrc, e028RouterUI},
	})
	ruletest.AssertRule(t, findings, "E028", 1)
}

// e028Identity is the middleware package of the fixture application.
const e028Identity = e028PkgPath + "/identity"

// e028Router and e028RouterUI are the routing package and its page
// subpackage.
const (
	e028Router   = e028PkgPath + "/server"
	e028RouterUI = e028PkgPath + "/server/ui"
)

// e028FindingsAt runs the detector over sources whose package path is the
// second element of each entry, not the file's directory name.
func e028FindingsAt(t *testing.T, sources map[string][2]string) []finding.Finding {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, e028SourceOf(sources))

	for _, gf := range ctx.GoFiles {
		gf.Pkg.PkgPath = sources[gf.Path][1]
		gf.ModuleDir = e028Module
	}

	return ruletest.RunDetector(t, architecture.NewE028Detector(ctx))
}

// e028SourceOf strips the package paths from the entries.
func e028SourceOf(sources map[string][2]string) map[string]string {
	bare := map[string]string{}

	for path, entry := range sources {
		bare[path] = entry[0]
	}

	return bare
}
