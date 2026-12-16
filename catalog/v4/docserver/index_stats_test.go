package docserver

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// statCardHTML is the rendered label/value pair of one index stat card.
func statCardHTML(label, value string) string {
	return ">" + label + `</dt><dd class="text-2xl font-semibold text-gray-900 dark:text-white">` +
		value + " </dd>"
}

// TestIndexPage_DomainsTile pins the domain axis of the docs index page: the
// stat beside Services counts the groups the Event Catalog page shows
// (declared domains, else the Config.GroupByLabel groups) and says "None"
// instead of staying silent when nothing is declared, like the data stores
// tile does (#173).
func TestIndexPage_DomainsTile(t *testing.T) {
	t.Parallel()

	cfg := Config{ServiceName: "Test", DocsPath: "/docs"}

	t.Run("none declared", func(t *testing.T) {
		t.Parallel()

		body := renderIndexPage(t, newIndexPageData(cfg, &catalog.Catalog{Title: "T", Version: "1"}))
		if !strings.Contains(body, statCardHTML("Domains declared", "None")) {
			t.Errorf("expected 'None / Domains declared' when no domain and no label is declared")
		}
	})

	t.Run("declared domains are counted", func(t *testing.T) {
		t.Parallel()

		body := renderIndexPage(t, newIndexPageData(cfg, groupedCatalog()))
		if !strings.Contains(body, statCardHTML(domainsStatLabel, "3")) {
			t.Errorf("expected the stat to count the three declared domains")
		}

		if strings.Contains(body, "Domains declared") {
			t.Errorf("'None / Domains declared' must not render when domains are declared")
		}
	})

	t.Run("label groups are counted and named", func(t *testing.T) {
		t.Parallel()

		company := map[string]string{"aggregate": "company"}
		contact := map[string]string{"aggregate": "contact"}
		cat := &catalog.Catalog{
			Title: "Labelled",
			Services: []catalog.Service{
				svc("a", msg("company-created", []catalog.ServiceID{"a"}, nil, company)),
				svc("b", msg("contact-created", []catalog.ServiceID{"b"}, nil, contact)),
				svc("c", msg("loose", []catalog.ServiceID{"c"}, nil, nil)),
			},
		}

		body := renderIndexPage(t, newIndexPageData(cfg, cat))
		if !strings.Contains(body, statCardHTML("aggregate groups", "2")) {
			t.Errorf("expected the stat to count the two aggregate groups, not the ungrouped rest")
		}

		if strings.Contains(body, "Domains declared") {
			t.Errorf("'None / Domains declared' must not render when a label groups the messages")
		}
	})
}
