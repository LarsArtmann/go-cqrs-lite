package docserver

import (
	"encoding/json/jsontext"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// The theming goldens are byte snapshots of the default-config pages taken
// BEFORE the consumer chrome seams (Config.CSSPath, NavLinks, BrandHref,
// HomeHref, Shell, issue #179) existed. They pin the default path: a zero
// Config must keep rendering byte-identical HTML. The per-request CSP nonce
// is normalized away exactly like the event catalog golden test does.
// Re-capture with UPDATE_DOCSERVER_GOLDENS=1 only after verifying a drift
// is intended.
//
// The message fixture pins a SINGLE schema property on purpose: the raw
// JSON schema block marshals a map, and encoding/json/v2 emits map entries
// in randomized order, so a multi-property schema is not byte-stable across
// test runs. That ordering noise predates the seams and lives outside them;
// the single property keeps the page byte-stable while still rendering the
// schema table, raw JSON block, example, and changelog.

const updateDocserverGoldensEnv = "UPDATE_DOCSERVER_GOLDENS"

// goldenTestConfig is the exact config every theming golden was captured
// with; changing it re-captures every golden.
func goldenTestConfig() Config {
	return Config{ServiceName: "Test Service", Version: "1.0.0"}
}

// goldenMessageCatalog builds a catalog whose message page is byte-stable
// across runs (one schema property, one example, one changelog entry).
func goldenMessageCatalog() *catalog.Catalog {
	reg := catalog.NewRegistry("Golden API", "2.0.0")
	reg.AddService(catalog.Service{
		ID:      "orders",
		Name:    "Order Service",
		Version: "1.1.0",
		Summary: "Handles orders",
		Events: []catalog.Message{
			{
				Kind:      catalog.EventMessage,
				ID:        "order-created",
				Name:      "OrderCreated",
				Version:   "1.2.0",
				Summary:   "An order was created",
				Direction: catalog.Sends,
				Schema: &catalog.Schema{
					Type: "object",
					Properties: map[string]catalog.Property{
						"orderID": {
							Type:        "string",
							Description: "Order identifier",
							Format:      "uuid",
						},
					},
					Required: []string{"orderID"},
				},
				Producers: []catalog.ServiceID{"orders"},
				Consumers: []catalog.ServiceID{"billing"},
				Examples:  []jsontext.Value{jsontext.Value(`{"orderID":"f47ac10b-58cc-0372-8567-0e02b2c3d479"}`)},
				Changelog: []catalog.Change{{Version: "1.2.0", Summary: "Added the orderID property"}},
			},
		},
	})

	return reg.Build()
}

// compareWithGolden compares a rendered page against its golden snapshot,
// or re-captures the snapshot when UPDATE_DOCSERVER_GOLDENS is set.
func compareWithGolden(t *testing.T, name, page string) {
	t.Helper()

	path := "testdata/" + name
	if os.Getenv(updateDocserverGoldensEnv) != "" {
		if err := os.WriteFile(path, []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}

		return
	}

	golden, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if normalizeNonce(page) != normalizeNonce(string(golden)) {
		t.Errorf("page drifted from golden %s", name)
	}
}

func serveIndexPage(t *testing.T, srv *DocsServer) string {
	t.Helper()

	recorder := httptest.NewRecorder()
	srv.serveIndex(recorder, newTestRequest("/docs"))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	return recorder.Body.String()
}

func TestDocsServer_Theming_DefaultIndexIsByteIdentical(t *testing.T) {
	srv := NewDocsServer(testProvider, goldenTestConfig())

	compareWithGolden(t, "theming_index.golden.html", serveIndexPage(t, srv))
}

func TestDocsServer_Theming_DefaultMessagePageIsByteIdentical(t *testing.T) {
	srv := NewDocsServer(goldenMessageCatalog, goldenTestConfig())

	recorder := httptest.NewRecorder()
	req := newTestRequest("/docs/eventcatalog/messages/order-created")
	req.SetPathValue("id", "order-created")
	srv.serveEventCatalogMessage(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	compareWithGolden(t, "theming_message.golden.html", recorder.Body.String())
}

func TestDocsServer_Theming_DefaultEventCatalogIsByteIdentical(t *testing.T) {
	srv := NewDocsServer(catalogTestProvider, goldenTestConfig())

	recorder := httptest.NewRecorder()
	srv.serveEventCatalog(recorder, newTestRequest("/docs/eventcatalog"))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	compareWithGolden(t, "theming_eventcatalog.golden.html", recorder.Body.String())
}
