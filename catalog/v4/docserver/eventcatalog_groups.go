package docserver

import (
	"slices"
	"sort"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// This file decides how the Event Catalog landing page groups messages:
// by declared domain, derived from the producer/consumer services, or, when
// no domain is declared, by one message label (Config.GroupByLabel).

// defaultGroupByLabel is the label key the landing page groups by when the
// catalog declares no domains (Config.GroupByLabel, empty means this).
const defaultGroupByLabel = "aggregate"

// ungroupedTitle titles the trailing group of messages that no domain or
// label claims, so that grouping never hides a message.
const ungroupedTitle = "Ungrouped"

// eventCatalogMessageGroup is one grouped table of the landing page.
type eventCatalogMessageGroup struct {
	Title    string
	Summary  string
	Messages []eventCatalogMessageRow
}

func groupingLabelKey(configured string) string {
	return cmpOr(configured, defaultGroupByLabel)
}

// messageGroups returns the message groups of the landing page, the word
// naming the grouping axis ("domain" or "<label> label"), and a note. The
// note is non-empty only when the catalog declares neither domains nor the
// grouping label, in which case the groups are nil and the page is flat.
func messageGroups(
	labelKey string,
	domains []catalog.Domain,
	rows []eventCatalogMessageRow,
) ([]eventCatalogMessageGroup, string, string) {
	switch {
	case len(domains) > 0:
		return domainGroups(domains, rows), "domain", ""
	case hasGroupingLabel(labelKey, rows):
		return labelGroups(labelKey, rows), labelKey + " label", ""
	}

	return nil, "", "No grouping declared: this catalog declares no domains and no message carries a \"" +
		labelKey + "\" label, so every message is listed flat. Declare domains or label messages to group them."
}

// hasGroupingLabel reports whether at least one message carries the key.
func hasGroupingLabel(labelKey string, rows []eventCatalogMessageRow) bool {
	return slices.ContainsFunc(rows, func(row eventCatalogMessageRow) bool {
		return row.Labels[labelKey] != ""
	})
}

// domainGroups puts a message in every domain whose Services produce or
// consume it, in catalog.Domains order (the declaration order; note that
// Registry.Build sorts domains by ID). A message can sit in two domains.
// A declared domain without messages still gets a (visible) empty group.
func domainGroups(domains []catalog.Domain, rows []eventCatalogMessageRow) []eventCatalogMessageGroup {
	groups := make([]eventCatalogMessageGroup, 0, len(domains)+1)
	claimed := make([]bool, len(rows))

	for _, domain := range domains {
		group := eventCatalogMessageGroup{
			Title:   cmpOr(string(domain.Name), string(domain.ID)),
			Summary: string(domain.Summary),
		}

		for i, row := range rows {
			if touchesDomain(domain.Services, row.ServiceIDs) {
				group.Messages = append(group.Messages, row)
				claimed[i] = true
			}
		}

		groups = append(groups, group)
	}

	return appendUngrouped(groups, rows, claimed, "No producing or consuming service belongs to a declared domain.")
}

// appendUngrouped closes every grouping with the trailing group of messages
// nothing claimed, so grouping never hides a message.
func appendUngrouped(
	groups []eventCatalogMessageGroup,
	rows []eventCatalogMessageRow,
	claimed []bool,
	summary string,
) []eventCatalogMessageGroup {
	if rest := unclaimedRows(rows, claimed); len(rest) > 0 {
		return append(groups, eventCatalogMessageGroup{
			Title:    ungroupedTitle,
			Summary:  summary,
			Messages: rest,
		})
	}

	return groups
}

func touchesDomain(domainServices, messageServices []catalog.ServiceID) bool {
	for _, id := range messageServices {
		if slices.Contains(domainServices, id) {
			return true
		}
	}

	return false
}

// labelGroups puts a message under the value of the grouping label, one
// group per value in alphabetical order, and leaves messages without the
// label in the trailing ungrouped group.
func labelGroups(labelKey string, rows []eventCatalogMessageRow) []eventCatalogMessageGroup {
	indexByLabel := map[string]int{}
	groups := []eventCatalogMessageGroup{}
	claimed := make([]bool, len(rows))

	for i, row := range rows {
		label := row.Labels[labelKey]
		if label == "" {
			continue
		}

		var at int

		groups, at = labelGroup(groups, indexByLabel, label)
		groups[at].Messages = append(groups[at].Messages, row)
		claimed[i] = true
	}

	sort.Slice(groups, func(i, j int) bool { return groups[i].Title < groups[j].Title })

	return appendUngrouped(groups, rows, claimed, "No \""+labelKey+"\" label.")
}

// labelGroup returns the index of the group for label, creating it at the
// end of groups when the label first appears.
func labelGroup(
	groups []eventCatalogMessageGroup,
	indexByLabel map[string]int,
	label string,
) ([]eventCatalogMessageGroup, int) {
	if at, ok := indexByLabel[label]; ok {
		return groups, at
	}

	indexByLabel[label] = len(groups)

	return append(groups, eventCatalogMessageGroup{Title: label}), len(groups)
}

func unclaimedRows(rows []eventCatalogMessageRow, claimed []bool) []eventCatalogMessageRow {
	rest := []eventCatalogMessageRow{}

	for i, row := range rows {
		if !claimed[i] {
			rest = append(rest, row)
		}
	}

	return rest
}
