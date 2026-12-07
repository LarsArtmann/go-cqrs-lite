package docserver

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// Tests for the consumer chrome seams of issue #179: Config.CSSPath (the
// palette seam), Config.Shell (the chrome seam), and the nav fields
// (Config.NavLinks, Config.BrandHref, Config.HomeHref). Byte identity of
// the default path lives in theming_golden_test.go.

// shellMarker is the only markup the test shell emits before the page body.
const shellMarker = `<div data-consumer-shell="kith"></div>`

// themingConfig is the base config for the seam tests; DisableD2Render
// keeps the D2 page hermetic (no d2 CLI lookup).
func themingConfig(mutate func(*Config)) Config {
	cfg := Config{
		ServiceName:     "Test Service",
		Version:         "1.0.0",
		DisableD2Render: true,
	}
	if mutate != nil {
		mutate(&cfg)
	}

	return cfg
}

// docsPage is one layout-using page: its name, a body marker the page
// renders when the shell passed content through, and its handler call.
type docsPage struct {
	name          string
	bodyMarker    string
	renderHandler func(t *testing.T, srv *DocsServer) string
}

func renderWithID(
	handler func(w http.ResponseWriter, r *http.Request),
	id string,
) func(t *testing.T, srv *DocsServer) string {
	return func(t *testing.T, srv *DocsServer) string {
		t.Helper()

		recorder := httptest.NewRecorder()
		req := newTestRequest("/docs")
		req.SetPathValue("id", id)
		handler(recorder, req)

		if recorder.Code != http.StatusOK && recorder.Code != http.StatusNotFound {
			t.Fatalf("expected 200 or 404, got %d", recorder.Code)
		}

		return recorder.Body.String()
	}
}

func renderSimple(handler func(w http.ResponseWriter, r *http.Request)) func(t *testing.T, srv *DocsServer) string {
	return func(t *testing.T, srv *DocsServer) string {
		t.Helper()

		recorder := httptest.NewRecorder()
		handler(recorder, newTestRequest("/docs"))

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", recorder.Code)
		}

		return recorder.Body.String()
	}
}

// docsPagesWith enumerates every shell-seam page for one server.
func docsPagesWith(srv *DocsServer) []docsPage {
	return []docsPage{
		{"index", ">Overview</a>", renderSimple(srv.serveIndex)},
		{"eventcatalog", "Catalog channels", renderSimple(srv.serveEventCatalog)},
		{"message", "Raw JSON schema", renderWithID(srv.serveEventCatalogMessage, "order-created")},
		{"channel", "Messages on this channel", renderWithID(srv.serveEventCatalogChannel, "orders-channel")},
		{"service", "Writes to", renderWithID(srv.serveEventCatalogService, "orders")},
		{"errors", "No error surface attached", renderSimple(srv.serveEventCatalogErrors)},
		{"data product", "Unknown data product", renderWithID(srv.serveEventCatalogDataProduct, "nope")},
		{"openapi", "data-tc-spec-url", renderSimple(srv.serveOpenAPIHTML)},
		{"asyncapi", `id="asyncapi"`, renderSimple(srv.serveAsyncAPIHTML)},
		{"d2", "D2 source", renderSimple(srv.serveD2View)},
		{"not-found", "Unknown message", renderWithID(srv.serveEventCatalogMessage, "missing")},
	}
}

func TestDocsServer_Theming_CSSPathRendersAfterDefaultStylesheet(t *testing.T) {
	cfg := themingConfig(func(c *Config) { c.CSSPath = "/kith/app.css" })
	srv := NewDocsServer(catalogTestProvider, cfg)

	for _, page := range docsPagesWith(srv) {
		t.Run(page.name, func(t *testing.T) {
			body := page.renderHandler(t, srv)

			if !strings.Contains(body, `href="/docs/static/docs-ui.css"`) {
				t.Error("expected the default docs-ui.css stylesheet to stay")
			}

			if !strings.Contains(body, `href="/kith/app.css"`) {
				t.Fatal("expected the consumer stylesheet link to render")
			}

			if strings.Index(body, `href="/kith/app.css"`) <= strings.Index(body, `href="/docs/static/docs-ui.css"`) {
				t.Error("expected the consumer stylesheet link AFTER the docs-ui.css link")
			}
		})
	}
}

func TestDocsServer_Theming_CSSPathEmptyKeepsSingleStylesheet(t *testing.T) {
	srv := NewDocsServer(catalogTestProvider, themingConfig(nil))
	body := serveIndexPage(t, srv)

	if strings.Contains(body, `href="/kith/app.css"`) {
		t.Error("expected no consumer stylesheet when CSSPath is unset")
	}

	if strings.Count(body, "rel=\"stylesheet\"") != 1 {
		t.Errorf("expected exactly one stylesheet link, got %d", strings.Count(body, "rel=\"stylesheet\""))
	}
}

// shellOnce wraps page content with the marker and counts invocations.
func shellOnce(invocations *int) func(templ.Component) templ.Component {
	return func(content templ.Component) templ.Component {
		*invocations++

		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, shellMarker); err != nil {
				return err
			}

			return content.Render(ctx, w)
		})
	}
}

// assertShellPage asserts one page rendered through the consumer shell: no
// built-in chrome, shell output wrapping the intact page body.
func assertShellPage(t *testing.T, body string, page docsPage) {
	t.Helper()

	if strings.Contains(body, `href="/docs/static/docs-ui.css"`) {
		t.Error("expected the built-in chrome (docs-ui.css head) to be replaced")
	}

	if strings.Contains(body, "Skip to main content") {
		t.Error("expected the built-in Base skeleton to be replaced")
	}

	if !strings.Contains(body, shellMarker) {
		t.Fatal("expected the consumer shell output to render")
	}

	if !strings.Contains(body, page.bodyMarker) {
		t.Fatalf("expected the page body to survive the shell: missing %q", page.bodyMarker)
	}

	if strings.Index(body, shellMarker) > strings.Index(body, page.bodyMarker) {
		t.Error("expected the shell output to wrap the page body (marker first)")
	}
}

func TestDocsServer_Theming_ShellReplacesChromeOnEveryPage(t *testing.T) {
	invocations := 0
	cfg := themingConfig(func(c *Config) { c.Shell = shellOnce(&invocations) })
	srv := NewDocsServer(catalogTestProvider, cfg)

	pages := docsPagesWith(srv)

	for _, page := range pages {
		t.Run(page.name, func(t *testing.T) {
			assertShellPage(t, page.renderHandler(t, srv), page)
		})
	}

	if invocations != len(pages) {
		t.Errorf("expected the shell to be invoked once per page (%d), got %d", len(pages), invocations)
	}
}

func TestDocsServer_Theming_NavDefaultsWhenUnset(t *testing.T) {
	srv := NewDocsServer(catalogTestProvider, themingConfig(nil))
	body := serveIndexPage(t, srv)

	assertPageContains(t, body, []string{
		`href="/docs" class="text-xl font-bold`,
		">Overview</a>",
		">Event Catalog</a>",
		">OpenAPI</a>",
		">AsyncAPI</a>",
		">Architecture</a>",
	})

	if strings.Contains(body, ">Home</a>") {
		t.Error("expected no Home link when HomeHref is unset")
	}
}

func TestDocsServer_Theming_NavOverridesReplaceDefaults(t *testing.T) {
	cfg := themingConfig(func(c *Config) {
		c.BrandHref = "/app"
		c.HomeHref = "/home"
		c.NavLinks = []NavLink{{Href: "/alpha", Text: "Alpha"}, {Href: "/beta", Text: "Beta"}}
	})

	// The event catalog page is the nav probe: unlike the index, its body
	// carries no /docs/openapi content links of its own.
	body := renderEventCatalog(t, catalogTestProvider(), cfg)

	assertPageContains(t, body, []string{
		`href="/app" class="text-xl font-bold`,
		">Home</a>",
		">Alpha</a>",
		">Beta</a>",
	})

	if strings.Contains(body, ">Overview</a>") || strings.Contains(body, `href="/docs/openapi"`) {
		t.Error("expected NavLinks to replace the default five docs links")
	}

	if strings.Index(body, ">Home</a>") > strings.Index(body, ">Alpha</a>") {
		t.Error("expected the Home link to render before the consumer nav links")
	}
}

func TestDocsServer_Theming_HomeHrefAlonePrependsToDefaults(t *testing.T) {
	cfg := themingConfig(func(c *Config) { c.HomeHref = "/home" })
	srv := NewDocsServer(catalogTestProvider, cfg)
	body := serveIndexPage(t, srv)

	assertPageContains(t, body, []string{">Home</a>", ">Overview</a>", ">Architecture</a>"})

	if strings.Index(body, ">Home</a>") > strings.Index(body, ">Overview</a>") {
		t.Error("expected the Home link to render before the default links")
	}
}

func TestDocsServer_Theming_BrandHrefAloneRepointsBrand(t *testing.T) {
	cfg := themingConfig(func(c *Config) { c.BrandHref = "/app" })
	srv := NewDocsServer(catalogTestProvider, cfg)
	body := serveIndexPage(t, srv)

	assertPageContains(t, body, []string{`href="/app" class="text-xl font-bold`, ">Overview</a>"})

	if strings.Contains(body, ">Home</a>") {
		t.Error("expected no Home link when HomeHref is unset")
	}
}

func TestDocsServer_Theming_NotFoundPageCarriesNavTheme(t *testing.T) {
	cfg := themingConfig(func(c *Config) {
		c.BrandHref = "/app"
		c.NavLinks = []NavLink{{Href: "/alpha", Text: "Alpha"}}
	})
	srv := NewDocsServer(catalogTestProvider, cfg)

	recorder := httptest.NewRecorder()
	req := newTestRequest("/docs/eventcatalog/messages/missing")
	req.SetPathValue("id", "missing")
	srv.serveEventCatalogMessage(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}

	assertPageContains(t, recorder.Body.String(), []string{
		`href="/app" class="text-xl font-bold`,
		">Alpha</a>",
		"Unknown message",
	})
}

// cssCustomPropPattern matches every custom property name in the stylesheet
// (declarations and var() references).
var cssCustomPropPattern = regexp.MustCompile(`--[A-Za-z0-9-]+`) //nolint:gochecknoglobals // static pattern

func cssCustomPropertyNames(css []byte) []string {
	seen := map[string]bool{}
	for _, name := range cssCustomPropPattern.FindAllString(string(css), -1) {
		seen[name] = true
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// missingContractProperties returns golden custom property names the
// compiled stylesheet no longer emits.
func missingContractProperties(t *testing.T, css, golden []byte) []string {
	emitted := map[string]bool{}
	for _, name := range cssCustomPropertyNames(css) {
		emitted[name] = true
	}

	missing := []string{}
	for name := range strings.SplitSeq(strings.TrimSpace(string(golden)), "\n") {
		if name == "" {
			continue
		}

		if !emitted[name] {
			missing = append(missing, name)
		}
	}

	return missing
}

// TestDocsServer_Theming_CSSCustomPropertiesContract pins the palette
// seam's public contract: the set of CSS custom properties emitted by the
// compiled static/docs-ui.css must still contain every name of the golden
// list read off the originally committed artifact. A consumer stylesheet
// (Config.CSSPath) overrides exactly these variables; dropping one breaks
// every re-skin without a markup change.
func TestDocsServer_Theming_CSSCustomPropertiesContract(t *testing.T) {
	css, err := os.ReadFile("static/docs-ui.css")
	if err != nil {
		t.Fatal(err)
	}

	golden, err := os.ReadFile("testdata/docs_ui_custom_properties.golden.txt")
	if err != nil {
		t.Fatal(err)
	}

	missing := missingContractProperties(t, css, golden)
	if len(missing) > 0 {
		t.Errorf("docs-ui.css dropped %d custom properties the contract pins: %v", len(missing), missing)
	}
}
