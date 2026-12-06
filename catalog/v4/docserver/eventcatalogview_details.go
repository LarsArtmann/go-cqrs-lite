package docserver

import (
	"sort"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// Detail-page view models and builders for the messages, channels, and
// services of the embedded event catalog.

// eventCatalogMessageDetail is the view model of the message detail page.
type eventCatalogMessageDetail struct {
	Brand      string
	DocsPath   string
	CatalogRef string
	Kind       string
	Name       string
	ID         string
	Version    string
	Summary    string
	Deprecated bool
	Producers  []string
	Consumers  []string
	Channels   []eventCatalogLink
	Properties []eventCatalogProperty
	SchemaJSON string
	Examples   []string
	Changelog  []catalog.Change
	// theme carries the consumer chrome overrides (Config.CSSPath, Shell,
	// NavLinks, BrandHref, HomeHref); the zero value keeps the built-in
	// chrome byte-identical.
	theme pageTheme
}

// newEventCatalogMessageDetail builds the message detail view model. The
// second return value is false when no message with the given key exists.
func newEventCatalogMessageDetail(
	cfg Config,
	cat *catalog.Catalog,
	id string,
) (eventCatalogMessageDetail, bool) {
	msg, ok := findMessage(cat, id)
	if !ok {
		return eventCatalogMessageDetail{}, false
	}

	detail := eventCatalogMessageDetail{
		Brand:      cmpOr(cfg.ServiceName, string(cat.Title)),
		DocsPath:   cfg.DocsPath,
		CatalogRef: cfg.DocsPath + "/catalog.json",
		Kind:       string(msg.Kind),
		Name:       cmpOr(string(msg.Name), string(msg.ID)),
		ID:         string(catalog.Key(msg)),
		Version:    string(msg.Version),
		Summary:    string(msg.Summary),
		Deprecated: msg.Deprecated,
		Channels:   channelLinks(cat, cfg.DocsPath, msg.Channels),
		Producers:  serviceNames(cat, msg.Producers),
		Consumers:  serviceNames(cat, msg.Consumers),
		SchemaJSON: prettySchema(msg.Schema),
		Examples:   prettyExamples(msg.Examples),
		Changelog:  msg.Changelog,
		theme:      newPageTheme(cfg),
	}

	if msg.Schema != nil {
		detail.Properties = schemaProperties(msg.Schema)
	}

	return detail, true
}

// eventCatalogChannelDetail is the view model of the channel detail page.
type eventCatalogChannelDetail struct {
	Brand      string
	DocsPath   string
	CatalogRef string
	Name       string
	ID         string
	Version    string
	Summary    string
	Address    string
	Protocols  []string
	Guarantee  string
	Parameters map[string]catalog.ChannelParam
	Messages   []eventCatalogLink
	// theme carries the consumer chrome overrides; zero value keeps the
	// built-in chrome byte-identical.
	theme pageTheme
}

// eventCatalogServiceDetail is the view model of the service detail page.
type eventCatalogServiceDetail struct {
	Brand       string
	DocsPath    string
	CatalogRef  string
	Name        string
	ID          string
	Version     string
	Summary     string
	Owners      []string
	External    bool
	WritesTo    []string
	ReadsFrom   []string
	Repository  string
	CommandRefs []eventCatalogLink
	EventRefs   []eventCatalogLink
	QueryRefs   []eventCatalogLink
	// theme carries the consumer chrome overrides; zero value keeps the
	// built-in chrome byte-identical.
	theme pageTheme
}

func newEventCatalogChannelDetail(
	cfg Config,
	cat *catalog.Catalog,
	ch catalog.Channel,
) eventCatalogChannelDetail {
	links := make([]eventCatalogLink, 0, len(ch.Messages))
	for _, msgID := range ch.Messages {
		label := string(msgID)
		if msg, ok := findMessage(cat, string(msgID)); ok && msg.Name != "" {
			label = string(msg.Name)
		}

		links = append(
			links,
			eventCatalogLink{Label: label, Href: eventCatalogMessageHref(cfg.DocsPath, msgID)},
		)
	}

	sort.Slice(links, func(i, j int) bool { return links[i].Label < links[j].Label })

	return eventCatalogChannelDetail{
		Brand:      cmpOr(cfg.ServiceName, string(cat.Title)),
		DocsPath:   cfg.DocsPath,
		CatalogRef: cfg.DocsPath + "/catalog.json",
		Name:       cmpOr(string(ch.Name), string(ch.ID)),
		ID:         string(ch.ID),
		Version:    string(ch.Version),
		Summary:    string(ch.Summary),
		Address:    string(ch.Address),
		Protocols:  protocolsOf(ch),
		Guarantee:  string(ch.DeliveryGuarantee),
		Parameters: ch.Parameters,
		Messages:   links,
		theme:      newPageTheme(cfg),
	}
}

func newEventCatalogServiceDetail(cfg Config, svc catalog.Service) eventCatalogServiceDetail {
	group := func(msgs []catalog.Message) []eventCatalogLink {
		links := make([]eventCatalogLink, 0, len(msgs))
		for _, msg := range msgs {
			links = append(links, eventCatalogLink{
				Label: cmpOr(string(msg.Name), string(msg.ID)),
				Href:  eventCatalogMessageHref(cfg.DocsPath, catalog.Key(msg)),
			})
		}

		sort.Slice(links, func(i, j int) bool { return links[i].Label < links[j].Label })

		return links
	}

	repo := ""
	if svc.Repository != nil {
		repo = string(svc.Repository.URL)
	}

	stores := func(ids []catalog.DataStoreID) []string {
		names := make([]string, 0, len(ids))
		for _, id := range ids {
			names = append(names, string(id))
		}

		return names
	}

	return eventCatalogServiceDetail{
		Brand:       cmpOr(cfg.ServiceName, string(svc.Name)),
		DocsPath:    cfg.DocsPath,
		CatalogRef:  cfg.DocsPath + "/catalog.json",
		Name:        cmpOr(string(svc.Name), string(svc.ID)),
		ID:          string(svc.ID),
		Version:     string(svc.Version),
		Summary:     string(svc.Summary),
		Owners:      svc.Owners,
		External:    svc.ExternalSystem,
		WritesTo:    stores(svc.WritesTo),
		ReadsFrom:   stores(svc.ReadsFrom),
		Repository:  repo,
		CommandRefs: group(svc.Commands),
		EventRefs:   group(svc.Events),
		QueryRefs:   group(svc.Queries),
		theme:       newPageTheme(cfg),
	}
}

// joinOr returns the comma-joined strings, or a fallback dash when empty.
func joinOr(values []string) string {
	if len(values) == 0 {
		return "—"
	}

	return strings.Join(values, ", ")
}
