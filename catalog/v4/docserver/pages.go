package docserver

import (
	"cmp"

	"github.com/larsartmann/templ-components/icons"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// eventCatalogTitle is the display name of the Event Catalog surface; used by
// the index card, the nav entry, and every catalog page breadcrumb.
const eventCatalogTitle = "Event Catalog"

// catalogStats aggregates deduplicated message counts for the docs index page.
// Messages referenced by several services are counted once.
type catalogStats struct {
	Services   int
	Commands   int
	Events     int
	Queries    int
	Channels   int
	DataStores int
	// Groups is how many groups the Event Catalog page divides its messages
	// into (declared domains, else Config.GroupByLabel groups); zero means
	// nothing is declared. GroupLabel names that axis on the stat.
	Groups     int
	GroupLabel string
}

// serviceCard is the index-page summary of one catalog service.
type serviceCard struct {
	ID       string
	Name     string
	Version  string
	Summary  string
	Commands int
	Events   int
	Queries  int
}

// rawLink is a secondary raw-artifact link (JSON/YAML/D2 text) on a spec card.
type rawLink struct {
	Href  string
	Label string
}

// specLink is one documentation artifact card on the index page.
type specLink struct {
	Title    string
	Subtitle string
	Icon     icons.Name
	PageHref string
	Raw      []rawLink
}

// indexPageData carries everything the documentation index page renders.
type indexPageData struct {
	Brand        string
	CatalogTitle string
	Version      string
	Description  string
	DocsPath     string
	Stats        catalogStats
	Specs        []specLink
	Services     []serviceCard
	// theme carries the consumer chrome overrides (Config.CSSPath, Shell,
	// NavLinks, BrandHref, HomeHref); the zero value keeps the built-in
	// chrome byte-identical.
	theme pageTheme
}

// newIndexPageData derives the index-page view model from server config and
// the current catalog snapshot.
func newIndexPageData(cfg Config, cat *catalog.Catalog) indexPageData {
	return indexPageData{
		Brand:        cmp.Or(cfg.ServiceName, string(cat.Title)),
		CatalogTitle: cmp.Or(string(cat.Title), cfg.ServiceName),
		Version:      cmp.Or(string(cat.Version), cfg.Version),
		Description:  cfg.Description,
		DocsPath:     cfg.DocsPath,
		Stats:        newCatalogStats(cfg, cat),
		Specs:        indexSpecLinks(cfg.DocsPath),
		Services:     indexServiceCards(cat),
		theme:        newPageTheme(cfg),
	}
}

// indexServiceCards builds the per-service summary cards. Their counts use
// local sets so a message shared across services still appears on every
// card; the deduplicated catalog totals live in newCatalogStats.
func indexServiceCards(cat *catalog.Catalog) []serviceCard {
	services := make([]serviceCard, 0, len(cat.Services))
	for _, svc := range cat.Services {
		localCommands := map[catalog.MessageID]bool{}
		localEvents := map[catalog.MessageID]bool{}
		localQueries := map[catalog.MessageID]bool{}

		services = append(services, serviceCard{
			ID:       string(svc.ID),
			Name:     cmp.Or(string(svc.Name), string(svc.ID)),
			Version:  string(svc.Version),
			Summary:  string(svc.Summary),
			Commands: countUniqueMessages(localCommands, svc.Commands),
			Events:   countUniqueMessages(localEvents, svc.Events),
			Queries:  countUniqueMessages(localQueries, svc.Queries),
		})
	}

	return services
}

// indexSpecLinks builds the documentation artifact cards for the index page.
func indexSpecLinks(docsPath string) []specLink {
	return []specLink{
		{
			Title:    eventCatalogTitle,
			Subtitle: "Browse services, channels, and every message with schema and examples",
			Icon:     icons.Book,
			PageHref: docsPath + "/eventcatalog",
		},
		{
			Title:    "OpenAPI reference",
			Subtitle: "Interactive REST API documentation with a built-in test console (Scalar)",
			Icon:     icons.CodeBracket,
			PageHref: docsPath + "/openapi",
			Raw: []rawLink{
				{Href: docsPath + "/openapi.json", Label: "JSON"},
				{Href: docsPath + "/openapi.yaml", Label: "YAML"},
			},
		},
		{
			Title:    "AsyncAPI reference",
			Subtitle: "Interactive event documentation rendered from the AsyncAPI spec",
			Icon:     icons.Bolt,
			PageHref: docsPath + "/asyncapi",
			Raw: []rawLink{
				{Href: docsPath + "/asyncapi.json", Label: "JSON"},
				{Href: docsPath + "/asyncapi.yaml", Label: "YAML"},
			},
		},
		{
			Title:    "Architecture diagram",
			Subtitle: "D2 diagram generated from the catalog",
			Icon:     icons.Cube,
			PageHref: docsPath + "/d2",
			Raw: []rawLink{
				{Href: docsPath + "/d2.txt", Label: "D2 text"},
			},
		},
		{
			Title:    "Catalog JSON",
			Subtitle: "The raw catalog snapshot this documentation is built from",
			Icon:     icons.CircleStack,
			PageHref: docsPath + "/catalog.json",
		},
	}
}

// countUniqueMessages counts messages whose key has not been seen yet,
// mutating the seen set.
func countUniqueMessages(seen map[catalog.MessageID]bool, msgs []catalog.Message) int {
	added := 0

	for _, msg := range msgs {
		if key := catalog.Key(msg); !seen[key] {
			seen[key] = true
			added++
		}
	}

	return added
}
