package docserver

import (
	"slices"
	"sort"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// This file decides how the Event Catalog landing page groups messages:
// by declared domain (the messages its services produce or consume, plus its
// own declared sends/receives), or, when no domain is declared, by one
// message label (Config.GroupByLabel).

// defaultGroupByLabel is the label key the landing page groups by when the
// catalog declares no domains (Config.GroupByLabel, empty means this).
const defaultGroupByLabel = "aggregate"

// ungroupedTitle titles the trailing group of messages that no domain or
// label claims, so that grouping never hides a message.
const ungroupedTitle = "Ungrouped"

// ungroupedDomainSummary explains the trailing group when domains are
// declared.
const ungroupedDomainSummary = "No declared domain lists this message, and no " +
	"service of a declared domain produces or consumes it."

// eventCatalogMessageGroup is one grouped table of the landing page.
type eventCatalogMessageGroup struct {
	Title    string
	Summary  string
	Messages []eventCatalogMessageRow
	// Ungrouped marks the trailing group of messages that no domain or label
	// claims. The page shows it, but it is not a declared group.
	Ungrouped bool
}

// domainsStatLabel names the index-page stat of declared domains; the label
// fallback appends the grouping label key to domainsGroupsStatSuffix instead.
const (
	domainsStatLabel        = "Domains"
	domainsGroupsStatSuffix = " groups"
)

func groupingLabelKey(configured string) string {
	return cmpOr(configured, defaultGroupByLabel)
}

// messageGroups returns the message groups of the landing page, the word
// naming the grouping axis ("domain" or "<label> label"), and a note. The
// note is non-empty only when the catalog declares neither domains nor the
// grouping label, in which case the groups are nil and the page is flat.
func messageGroups(
	labelKey string,
	cat *catalog.Catalog,
	rows []eventCatalogMessageRow,
) ([]eventCatalogMessageGroup, string, string) {
	switch {
	case len(cat.Domains) > 0:
		return domainGroups(cat, rows), "domain", ""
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

// domainGroups puts a message in every domain it belongs to, in
// catalog.Domains order (the declaration order; note that Registry.Build
// sorts domains by ID). Membership is catalog.Catalog.MessagesByDomain, the
// definition the docs pages and the EventCatalog exporter share: every
// message a service of the domain produces or consumes, plus the domain's
// own declared Sends/Receives. A message can sit in two domains. A declared
// domain without messages still gets a (visible) empty group.
func domainGroups(cat *catalog.Catalog, rows []eventCatalogMessageRow) []eventCatalogMessageGroup {
	membership := cat.MessagesByDomain()
	groups := make([]eventCatalogMessageGroup, 0, len(cat.Domains)+1)
	claimed := make([]bool, len(rows))

	for i, domain := range cat.Domains {
		group := eventCatalogMessageGroup{
			Title:   cmpOr(string(domain.Name), string(domain.ID)),
			Summary: string(domain.Summary),
		}
		members := messageKeySet(membership[i])

		for j, row := range rows {
			if members[row.ID] {
				group.Messages = append(group.Messages, row)
				claimed[j] = true
			}
		}

		groups = append(groups, group)
	}

	return appendUngrouped(groups, rows, claimed, ungroupedDomainSummary)
}

// messageKeySet returns the keys of every message the domain membership
// lists, for matching against message row IDs.
func messageKeySet(membership catalog.DomainMessages) map[string]bool {
	keys := make(map[string]bool, len(membership.Sends)+len(membership.Receives))

	for _, ref := range membership.Sends {
		keys[string(ref.ID)] = true
	}

	for _, ref := range membership.Receives {
		keys[string(ref.ID)] = true
	}

	return keys
}

// eventCatalogGrouping is the docs index stat of the Event Catalog
// grouping: how many groups the landing page divides its messages into, and
// the label naming that axis.
type eventCatalogGrouping struct {
	Count int
	Label string
}

// newEventCatalogGrouping summarizes how the Event Catalog page groups its
// messages: declared domains, else the Config.GroupByLabel groups. The
// trailing ungrouped group does not count, so a zero Count means nothing is
// declared and the index says so instead of staying silent.
func newEventCatalogGrouping(cfg Config, cat *catalog.Catalog) eventCatalogGrouping {
	labelKey := groupingLabelKey(cfg.GroupByLabel)
	groups, _, _ := messageGroups(labelKey, cat, eventCatalogMessageRows(cfg, cat))

	count := declaredGroupCount(groups)
	if count == 0 {
		return eventCatalogGrouping{}
	}

	if len(cat.Domains) > 0 {
		return eventCatalogGrouping{Count: count, Label: domainsStatLabel}
	}

	return eventCatalogGrouping{Count: count, Label: labelKey + domainsGroupsStatSuffix}
}

// declaredGroupCount counts the groups a domain or label declared, leaving
// out the trailing ungrouped group.
func declaredGroupCount(groups []eventCatalogMessageGroup) int {
	count := 0

	for _, group := range groups {
		if !group.Ungrouped {
			count++
		}
	}

	return count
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
			Title:     ungroupedTitle,
			Summary:   summary,
			Messages:  rest,
			Ungrouped: true,
		})
	}

	return groups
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
