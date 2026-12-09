package catalog

import (
	"slices"
	"strings"
)

// WithTriggers declares the events a received message causes this message to
// emit: each [Ref] names a message in the catalog, forming causal edges.
// The refs are stored as a copy, sorted by ID then Version, and deduplicated.
// An empty result means undeclared, not "none".
func WithTriggers(refs ...Ref) MessageOption {
	return func(m *messageBuilder) {
		m.triggers = copySortedUniqueRefs(refs)
	}
}

func copySortedUniqueRefs(refs []Ref) []Ref {
	if len(refs) == 0 {
		return nil
	}

	out := copySlice(refs)

	slices.SortFunc(out, func(a, b Ref) int {
		if c := strings.Compare(string(a.ID), string(b.ID)); c != 0 {
			return c
		}

		return strings.Compare(string(a.Version), string(b.Version))
	})

	return slices.CompactFunc(out, func(a, b Ref) bool {
		return a.ID == b.ID && a.Version == b.Version
	})
}
