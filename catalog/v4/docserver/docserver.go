// Package docserver provides framework-agnostic HTTP handlers for serving
// auto-generated API documentation from a catalog.Catalog.
//
// It serves both raw specification documents (OpenAPI JSON/YAML, AsyncAPI JSON/YAML,
// D2 diagram text, catalog JSON) and rendered HTML pages: a documentation index,
// Scalar for OpenAPI, AsyncAPI React for AsyncAPI, and a D2 source view. HTML is
// rendered with templ-components; its stylesheet ships as an embedded static asset.
//
// # Full Docs Server
//
// Use [NewDocsServer] for the complete documentation suite — OpenAPI/AsyncAPI
// JSON+YAML+HTML UI, catalog JSON, and embedded static assets (Scalar, AsyncAPI React).
//
// # Standalone Handlers
//
// For lighter use cases, these package-level functions work without a DocsServer:
//
//   - [D2Handler] — D2 architecture diagram (text/plain)
//   - [HealthCheckHandler] — liveness probe that verifies the catalog has services
//   - [GenerateEventCatalog] — write EventCatalog MDX files at startup (not an HTTP handler)
//
// # D2 Rendering
//
// The architecture page renders its diagram through the `d2` CLI when the
// binary is on PATH ([D2CLI] is installed as [Config.D2SVG] by default);
// without it the page falls back to the D2 source and says why.
// [Config.DisableD2Render] opts out.
//
// All handlers are stdlib net/http compatible — no framework dependency.
// Use with any router: stdlib mux, Gin, Chi, Echo, etc.
package docserver

import (
	"cmp"
	"io/fs"
	"net/http"

	"github.com/a-h/templ"
	etag "github.com/larsartmann/go-etag/server"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

const yamlContentType = "text/yaml; charset=utf-8"

// CatalogProvider returns a fresh catalog on each call.
// Typically wraps catalog.Builder.Build().
//
// Stability is load-bearing for the architecture route: the rendered
// reference is cached per *catalog.Catalog instance, so a provider that
// returns the SAME instance renders once, while a provider that rebuilds
// per call pays a full re-render per request (the honest price of
// freshness — see the README's docserver section).
type CatalogProvider func() *catalog.Catalog

// Config holds all configuration for the docs server.
type Config struct {
	// ServiceName is used as the title in generated specs.
	ServiceName string

	// Version is the API version.
	Version string

	// Description is an optional description for the specs.
	Description string

	// BasePath is the URL prefix for OpenAPI endpoint paths (default "/api").
	BasePath string

	// AsyncAPIServer configures the AsyncAPI server entry.
	AsyncAPIServer AsyncAPIServerConfig

	// DocsPath is the URL prefix where docs are served (default "/docs").
	DocsPath string

	// EnableCSP sends a Content-Security-Policy header on the HTML pages,
	// gating scripts to self-hosted bundles plus the per-request nonce that
	// every docserver script tag already carries. Off by default so existing
	// deployments see byte-identical responses until they opt in.
	EnableCSP bool

	// D2SVG optionally renders the D2 diagram source to SVG so the
	// architecture page shows a real diagram instead of only the source.
	// It is called with the generated D2 source and returns the SVG markup;
	// an error makes the page fall back to the source view with the reason
	// shown. When nil, [NewDocsServer] installs [D2CLI], which renders
	// through the `d2` CLI found on PATH — set [Config.DisableD2Render] to
	// keep the source-only page. The library itself stays dependency-free;
	// the binary is a deployment dependency.
	D2SVG func(d2Source string) (string, error)

	// DisableD2Render turns the architecture page into the source-only
	// view: the default [D2CLI] hook is not installed, so no process is
	// ever executed. A D2 page that names no cause otherwise reports why
	// rendering did not happen (binary missing, render failed).
	DisableD2Render bool

	// ArchitectureReference serves the self-contained architecture reference
	// (catalog/architecture, ADR-0159) at /docs/architecture. Off by
	// default: existing deployments see byte-identical route tables until
	// they opt in. The rendered file is cached per catalog instance, so a
	// provider that returns a stable *catalog.Catalog renders once.
	ArchitectureReference bool

	// EventCatalogErrorsFile optionally points at an erraudit errorflow
	// export (JSON, schemaVersion 1 — `erraudit errorflow ./... --type-aware`)
	// rendered at /docs/eventcatalog/errors: every named error of the
	// analyzed module with its referenced/unreferenced status. Unset leaves
	// the page in its explicit "not attached" state; an unreadable or
	// schema-mismatched file renders as a visible error, never an empty
	// table. The file is re-read per request, so regenerated exports show
	// up on refresh.
	EventCatalogErrorsFile string

	// GroupByLabel is the message label key the Event Catalog page groups
	// messages by when the catalog declares no domains. Empty means
	// "aggregate". A message carrying that label is listed under a heading
	// per label value; when neither domains nor that label exist, the page
	// lists messages flat and says that no grouping is declared. The docs
	// index page counts the groups in its Domains stat.
	GroupByLabel string

	// SkipIndexRoute leaves `GET <DocsPath>` (and the `/<DocsPath>/{$}`
	// redirect) to the consumer when the consumer's own landing page owns
	// that exact route. Without this, mounting on the root mux either
	// shadows the consumer's page or panics on the duplicate exact pattern;
	// consumers wanting the generated index can still mount [DocsServer.Index]
	// themselves. Off by default: existing deployments keep their routes.
	SkipIndexRoute bool

	// CSSPath optionally loads a consumer stylesheet on every HTML page
	// AFTER the built-in <DocsPath>/static/docs-ui.css link (the default
	// stylesheet stays). That ordering is the palette seam: the pages are
	// built from the library's semantic custom properties (--color-blue-*,
	// --color-green-*, --color-gray-*, ...), so a stylesheet that overrides
	// those variables re-skins the docs with no markup change. The emitted
	// custom property names are a public contract, pinned by a golden test
	// against the compiled static/docs-ui.css. Empty keeps today's pages
	// byte-identical. Ignored when Shell is set: the shell owns the head.
	CSSPath string

	// BrandHref optionally repoints the nav brand link. Empty keeps the
	// brand linked to the docs index (DocsPath). Rendered only by the
	// built-in chrome; ignored when Shell is set.
	BrandHref string

	// HomeHref optionally prepends a "Home" link to the nav, so /docs stops
	// being a dead end. Empty emits no home link. Applies together with
	// NavLinks (Home renders first); ignored when Shell is set.
	HomeHref string

	// NavLinks optionally replaces the default five docs links (Overview,
	// Event Catalog, OpenAPI, AsyncAPI, Architecture) with consumer links.
	// Empty keeps the defaults. Ignored when Shell is set.
	NavLinks []NavLink

	// Shell optionally replaces the built-in page chrome (the layout.Base
	// document: html, head, stylesheets) around every docs page. Each page
	// hands its body (the docs nav plus the page content, exactly what
	// layout.Base would wrap in <main>) to Shell instead, and the consumer
	// renders its own chrome around it, exactly as it does for its own
	// pages. Per-request CSP nonces still travel on the request context
	// (templ.WithNonce), so nonce-stamped scripts inside the body keep
	// working. Nil keeps the built-in chrome byte-identically. When set,
	// CSSPath and the nav fields are ignored: the shell owns the whole
	// document.
	Shell func(content templ.Component) templ.Component
}

// AsyncAPIServerConfig configures the AsyncAPI server entry.
type AsyncAPIServerConfig struct {
	Name     string
	Host     string
	Protocol string
}

// DocsServer serves auto-generated API documentation from a catalog.
type DocsServer struct {
	config       Config
	provider     CatalogProvider
	architecture architectureCache
}

// NewDocsServer creates a new docs server.
func NewDocsServer(provider CatalogProvider, cfg Config) *DocsServer {
	cfg.BasePath = cmp.Or(cfg.BasePath, "/api")
	cfg.DocsPath = cmp.Or(cfg.DocsPath, "/docs")

	if cfg.AsyncAPIServer.Protocol == "" {
		cfg.AsyncAPIServer = AsyncAPIServerConfig{
			Name:     "development",
			Host:     "localhost:8080",
			Protocol: "http",
		}
	}

	if cfg.D2SVG == nil && !cfg.DisableD2Render {
		cfg.D2SVG = D2CLI()
	}

	return &DocsServer{
		config:   cfg,
		provider: provider,
	}
}

// OpenAPISpec returns the raw OpenAPI JSON handler.
func (ds *DocsServer) OpenAPISpec() http.HandlerFunc {
	return ds.serveOpenAPIJSON
}

// OpenAPISpecYAML returns the raw OpenAPI YAML handler.
func (ds *DocsServer) OpenAPISpecYAML() http.HandlerFunc {
	return ds.serveOpenAPIYAML
}

// OpenAPIUI returns the rendered OpenAPI documentation (Scalar) handler.
func (ds *DocsServer) OpenAPIUI() http.HandlerFunc {
	return ds.serveOpenAPIHTML
}

// AsyncAPISpec returns the raw AsyncAPI JSON handler.
func (ds *DocsServer) AsyncAPISpec() http.HandlerFunc {
	return ds.serveAsyncAPIJSON
}

// AsyncAPISpecYAML returns the raw AsyncAPI YAML handler.
func (ds *DocsServer) AsyncAPISpecYAML() http.HandlerFunc {
	return ds.serveAsyncAPIYAML
}

// AsyncAPIUI returns the rendered AsyncAPI documentation handler.
func (ds *DocsServer) AsyncAPIUI() http.HandlerFunc {
	return ds.serveAsyncAPIHTML
}

// Index returns the documentation landing page handler. It links to every
// generated artifact (specs, diagram, catalog JSON) and summarizes the
// services in the catalog.
func (ds *DocsServer) Index() http.HandlerFunc {
	return ds.serveIndex
}

// D2View returns the HTML page that shows the generated D2 diagram source
// with copy and download affordances.
func (ds *DocsServer) D2View() http.HandlerFunc {
	return ds.serveD2View
}

// D2Diagram returns the raw D2 diagram (text/plain) handler.
func (ds *DocsServer) D2Diagram() http.HandlerFunc {
	return ds.serveD2Text
}

// CatalogJSON returns the raw catalog JSON handler.
func (ds *DocsServer) CatalogJSON() http.HandlerFunc {
	return ds.serveCatalogJSON
}

// StaticFS returns an http.FileSystem for the embedded static assets
// (Scalar JS, AsyncAPI React JS/CSS) from the binary.
// The FS is rooted at the "static" subdirectory, so files are accessible
// as "asyncapi-react.js", "scalar.js", etc. (no "static/" prefix needed).
// staticFilesystem caches the sub-filesystem for embedded static assets.
// Computed once at init; falls back to root embed if the "static" subdir
// is missing (which only happens if the //go:embed directive is wrong).
var staticFilesystem = func() http.FileSystem { //nolint:gochecknoglobals // cached once at init
	sub, err := fs.Sub(staticAssets, "static")
	if err != nil {
		return http.FS(staticAssets)
	}

	return http.FS(sub)
}()

func (ds *DocsServer) StaticFS() http.FileSystem {
	return staticFilesystem
}

// RegisterRoutes registers all documentation routes on the given mux.
// Uses the DocsPath prefix from config.
func (ds *DocsServer) RegisterRoutes(mux *http.ServeMux) {
	prefix := ds.config.DocsPath

	// Conditional-request (304) semantics on the DETERMINISTIC docs routes:
	// the machine-consumed spec/data payloads (JSON/YAML/text) are
	// content-hash ETagged, so revisits and CI fetches revalidate instead of
	// re-downloading. The templ-rendered HTML pages are deliberately NOT
	// wrapped: they embed a per-request CSP nonce (csp.go), so their bytes
	// legitimately differ every render and an ETag could never match —
	// trading HTML revalidation for nonce freshness is the wrong direction
	// (the pages are small; the spec payloads are the big artifacts).
	cache := etag.New(etag.DefaultETagConfig())
	cached := func(h http.HandlerFunc) http.HandlerFunc {
		return cache(h).ServeHTTP
	}

	if !ds.config.SkipIndexRoute {
		mux.HandleFunc("GET "+prefix, ds.serveIndex)
		// Exact trailing-slash convenience only: "/docs/" redirects to "/docs".
		// No subtree catch-all, so unknown /docs/* paths 404 instead of serving
		// the index with a wrong relative-asset base.
		mux.HandleFunc("GET "+prefix+"/{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, prefix, http.StatusPermanentRedirect)
		})
	}

	mux.HandleFunc("GET "+prefix+"/openapi", ds.serveOpenAPIHTML)
	mux.HandleFunc("GET "+prefix+"/openapi.json", cached(ds.serveOpenAPIJSON))
	mux.HandleFunc("GET "+prefix+"/openapi.yaml", cached(ds.serveOpenAPIYAML))
	mux.HandleFunc("GET "+prefix+"/asyncapi", ds.serveAsyncAPIHTML)
	mux.HandleFunc("GET "+prefix+"/asyncapi.json", cached(ds.serveAsyncAPIJSON))
	mux.HandleFunc("GET "+prefix+"/asyncapi.yaml", cached(ds.serveAsyncAPIYAML))
	mux.HandleFunc("GET "+prefix+"/catalog.json", cached(ds.serveCatalogJSON))
	mux.HandleFunc("GET "+prefix+"/eventcatalog", ds.serveEventCatalog)
	mux.HandleFunc("GET "+prefix+"/eventcatalog/messages/{id}", ds.serveEventCatalogMessage)
	mux.HandleFunc("GET "+prefix+"/eventcatalog/channels/{id}", ds.serveEventCatalogChannel)
	mux.HandleFunc("GET "+prefix+"/eventcatalog/services/{id}", ds.serveEventCatalogService)
	mux.HandleFunc("GET "+prefix+"/eventcatalog/errors", ds.serveEventCatalogErrors)
	mux.HandleFunc(
		"GET "+prefix+"/eventcatalog/data-products/{id}",
		ds.serveEventCatalogDataProduct,
	)
	mux.HandleFunc("GET "+prefix+"/d2", ds.serveD2View)
	mux.HandleFunc("GET "+prefix+"/d2.txt", cached(ds.serveD2Text))

	if ds.config.ArchitectureReference {
		mux.HandleFunc("GET "+prefix+"/architecture", cached(ds.serveArchitecture))
	}

	// Scalar's bundle hardcodes its @font-face URLs to Scalar's CDN; serve a
	// rewritten copy so the fonts load from this server (font-src 'self')
	// instead of being denied as third-party requests.
	mux.Handle("GET "+prefix+"/static/scalar.js", ds.scalarJSHandler(prefix))

	// Serve embedded static assets (Scalar JS, AsyncAPI React JS/CSS)
	mux.Handle(
		"GET "+prefix+"/static/",
		http.StripPrefix(prefix+"/static/", http.FileServer(ds.StaticFS())),
	)
}
