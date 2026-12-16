package docserver

import "github.com/larsartmann/go-cqrs-lite/catalog/v4"

// newCatalogStats derives the index-page counters: the deduplicated message
// counts (a message referenced by several services is counted once), the
// resource counts, and the Event Catalog grouping.
func newCatalogStats(cfg Config, cat *catalog.Catalog) catalogStats {
	seenCommands := map[catalog.MessageID]bool{}
	seenEvents := map[catalog.MessageID]bool{}
	seenQueries := map[catalog.MessageID]bool{}

	for _, svc := range cat.Services {
		countUniqueMessages(seenCommands, svc.Commands)
		countUniqueMessages(seenEvents, svc.Events)
		countUniqueMessages(seenQueries, svc.Queries)
	}

	grouping := newEventCatalogGrouping(cfg, cat)

	return catalogStats{
		Services:   len(cat.Services),
		Commands:   len(seenCommands),
		Events:     len(seenEvents),
		Queries:    len(seenQueries),
		Channels:   len(cat.Channels),
		DataStores: len(cat.DataStores),
		Groups:     grouping.Count,
		GroupLabel: grouping.Label,
	}
}
