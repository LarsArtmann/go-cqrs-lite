package docserver

import (
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// groupingNoteHTML is the exact wrapper the landing page renders around the
// "no grouping declared" note; tests strip it to compare the rest of the
// page against the pre-grouping golden.
const groupingNoteHTML = `<p class="mt-3 text-xs text-gray-500 dark:text-gray-400">`

// cspNoncePattern matches the per-request CSP nonce stamped on inline
// scripts; the golden comparison normalizes it away (it is random).
var cspNoncePattern = regexp.MustCompile(
	`nonce="[A-Za-z0-9+/=]{16,}"`,
) //nolint:gochecknoglobals // static normalization

func normalizeNonce(page string) string {
	return cspNoncePattern.ReplaceAllString(page, `nonce="NONCE"`)
}

func renderEventCatalog(t *testing.T, cat *catalog.Catalog, cfg Config) string {
	t.Helper()

	srv := NewDocsServer(func() *catalog.Catalog { return cat }, cfg)
	recorder := httptest.NewRecorder()
	srv.serveEventCatalog(recorder, newTestRequest("/docs/eventcatalog"))

	if recorder.Code != 200 {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	return recorder.Body.String()
}

// groupTitles returns the h3 headings in page order: the grouping order.
func groupTitles(page string) []string {
	const open, closeTag = `<h3 class="mb-3 mt-8 text-base font-semibold text-gray-900 dark:text-gray-100">`, `</h3>`

	titles := []string{}
	for {
		at := strings.Index(page, open)
		if at < 0 {
			return titles
		}

		rest := page[at+len(open):]
		titles = append(titles, rest[:strings.Index(rest, closeTag)])
		page = rest
	}
}

// rowsOf counts the table rows of the table with the given aria-label.
func rowsOf(page, ariaLabel string) int {
	at := strings.Index(page, `aria-label="`+ariaLabel+`"`)
	if at < 0 {
		return -1
	}

	table := page[at:]
	table = table[:strings.Index(table, "</table>")]

	return strings.Count(table, "<tr")
}

func assertPageContains(t *testing.T, page string, expected []string) {
	t.Helper()

	for _, want := range expected {
		if !strings.Contains(page, want) {
			t.Errorf("expected page to contain %q", want)
		}
	}
}

func assertGroupRows(t *testing.T, page string, want map[string]int) {
	t.Helper()

	for label, rows := range want {
		if got := rowsOf(page, label); got != rows {
			t.Errorf("%s: expected %d table rows, got %d", label, rows, got)
		}
	}
}

func msg(id string, producers, consumers []catalog.ServiceID, labels map[string]string) catalog.Message {
	return catalog.Message{
		Kind:      catalog.EventMessage,
		ID:        catalog.MessageID(id),
		Name:      catalog.Name(id),
		Producers: producers,
		Consumers: consumers,
		Labels:    labels,
	}
}

func svc(id string, messages ...catalog.Message) catalog.Service {
	return catalog.Service{ID: catalog.ServiceID(id), Name: catalog.Name(id), Events: messages}
}

func domain(id, summary string, services ...string) catalog.Domain {
	ids := make([]catalog.ServiceID, 0, len(services))
	for _, s := range services {
		ids = append(ids, catalog.ServiceID(s))
	}

	return catalog.Domain{
		ID:       catalog.DomainID(id),
		Name:     catalog.Name(id),
		Summary:  catalog.Summary(summary),
		Services: ids,
	}
}

// groupedCatalog declares two domains (zeta before alpha on purpose: the
// page must keep declaration order, not sort) and one ungrouped service.
func groupedCatalog() *catalog.Catalog {
	shared := msg("shared", []catalog.ServiceID{"alpha-svc"}, []catalog.ServiceID{"zeta-svc"}, nil)

	return &catalog.Catalog{
		Title:   "Grouped API",
		Version: "1.0.0",
		Services: []catalog.Service{
			svc("zeta-svc", msg("zeta-event", []catalog.ServiceID{"zeta-svc"}, nil, nil)),
			svc("alpha-svc", shared, msg("empty", nil, nil, nil)),
			svc("loose-svc", msg("loose-event", []catalog.ServiceID{"loose-svc"}, nil, nil)),
		},
		Domains: []catalog.Domain{
			domain("zeta", "Zeta summary", "zeta-svc"),
			domain("alpha", "", "alpha-svc"),
			domain("quiet", "", "ghost-svc"),
		},
	}
}

func TestDocsServer_EventCatalog_GroupsByDomain(t *testing.T) {
	page := renderEventCatalog(t, groupedCatalog(), Config{})

	if got, want := strings.Count(page, `>Messages by domain</h2>`), 1; got != want {
		t.Errorf("expected %d domain section heading, got %d", want, got)
	}

	if want := []string{"zeta", "alpha", "quiet", "Ungrouped"}; !slices.Equal(groupTitles(page), want) {
		t.Errorf("expected groups in declaration order %v, got %v", want, groupTitles(page))
	}

	// header <tr> plus one <tr> per message. "empty" sits in alpha although
	// nothing declares a producer or consumer for it: alpha-svc lists it, and
	// a service's own message list is the edge (a registry-built catalog
	// carries no explicit producers or consumers).
	assertGroupRows(t, page, map[string]int{
		"Catalog messages":                    5,
		"Catalog messages: zeta":              3,
		"Catalog messages: alpha":             3,
		"Catalog messages: " + ungroupedTitle: 2,
	})
	assertPageContains(t, page, []string{
		`>All messages</h2>`,
		"Zeta summary",
		"No message is produced or consumed by this group.",
		"no service of a declared domain produces or consumes it.",
	})

	if strings.Contains(page, "No grouping declared") {
		t.Error("expected no undeclared-grouping note when domains are declared")
	}
}

func TestDocsServer_EventCatalog_GroupsByLabelWithoutDomains(t *testing.T) {
	contact := map[string]string{"aggregate": "contact"}
	company := map[string]string{"aggregate": "company"}
	cat := &catalog.Catalog{
		Title: "Labelled API",
		Services: []catalog.Service{
			svc("a", msg("company-created", []catalog.ServiceID{"a"}, nil, company)),
			svc("b", msg("contact-created", []catalog.ServiceID{"b"}, nil, contact)),
			svc("c", msg("loose", []catalog.ServiceID{"c"}, nil, nil)),
		},
	}

	page := renderEventCatalog(t, cat, Config{})

	if want := []string{"company", "contact", ungroupedTitle}; !slices.Equal(groupTitles(page), want) {
		t.Errorf("expected label groups %v, got %v", want, groupTitles(page))
	}

	assertPageContains(
		t,
		page,
		[]string{`>Messages by aggregate label</h2>`, `aria-label="Catalog messages: contact"`, `>All messages</h2>`},
	)
}

func TestDocsServer_EventCatalog_GroupByLabelConfig(t *testing.T) {
	teamA := map[string]string{"team": "A", "aggregate": "ignored"}
	cat := &catalog.Catalog{
		Title: "Team API",
		Services: []catalog.Service{
			svc("a", msg("a-event", []catalog.ServiceID{"a"}, nil, teamA)),
		},
	}

	page := renderEventCatalog(t, cat, Config{GroupByLabel: "team"})

	if want := []string{"A"}; !slices.Equal(groupTitles(page), want) {
		t.Errorf("expected groups %v, got %v", want, groupTitles(page))
	}

	if !strings.Contains(page, `>Messages by team label</h2>`) {
		t.Error("expected the heading to name the configured label key")
	}
}

// TestDocsServer_EventCatalog_NoGroupingKeepsFlatPage pins the undeclared
// state to the pre-grouping golden: today's page plus the visible note.
func TestDocsServer_EventCatalog_NoGroupingKeepsFlatPage(t *testing.T) {
	// Same config as catalogTestServer: the golden was captured from it.
	page := renderEventCatalog(t, catalogTestProvider(), Config{ServiceName: "Test Service", Version: "1.0.0"})

	if !strings.Contains(page, groupingNoteHTML+"No grouping declared") {
		t.Fatal("expected a visible no-grouping-declared note")
	}

	if strings.Contains(page, "<h3") || strings.Contains(page, "All messages") {
		t.Error("expected no grouped sections when nothing is declared")
	}

	start := strings.Index(page, groupingNoteHTML)
	end := strings.Index(page[start:], "</p>")
	flat := page[:start] + page[start+end+len("</p>"):]

	golden, err := os.ReadFile("testdata/eventcatalog_overview.golden.html")
	if err != nil {
		t.Fatal(err)
	}

	if normalizeNonce(flat) != normalizeNonce(string(golden)) {
		t.Error("page without the note must stay byte-identical to the pre-grouping golden")
	}
}

func TestMessageGroups_Membership(t *testing.T) {
	cat := groupedCatalog()
	rows := newEventCatalogOverview(Config{}, cat).Messages

	if len(rows) != 4 {
		t.Fatalf("expected 4 message rows, got %d", len(rows))
	}

	groups := domainGroups(cat, rows)

	member := func(group, id string) bool {
		for _, g := range groups {
			if g.Title == group {
				return slices.ContainsFunc(g.Messages, func(r eventCatalogMessageRow) bool { return r.ID == id })
			}
		}

		return false
	}

	if !member("zeta", "shared") || !member("alpha", "shared") {
		t.Error("a message consumed in one domain and produced in another belongs to both")
	}

	if member("zeta", "loose-event") || member("alpha", "loose-event") {
		t.Error("a message without a domain service must stay out of every domain group")
	}

	if !member("alpha", "empty") {
		t.Error("a message a domain service lists belongs to the domain without declared producers or consumers")
	}
}
