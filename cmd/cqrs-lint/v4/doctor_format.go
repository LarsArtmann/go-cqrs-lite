package main

import (
	"maps"
	"slices"
	"strings"
)

// formatSeverityOverrides renders a severity-override map as sorted
// "ID→severity" pairs for deterministic doctor output.
func formatSeverityOverrides(overrides map[string]string) string {
	ids := slices.Sorted(maps.Keys(overrides))

	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id+"→"+overrides[id])
	}

	return strings.Join(parts, ", ")
}
