// Register filters and rule listing helpers for the rule registry.
package rules

import (
	"fmt"
	"strings"
	"sync"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
)

// RegisterCritical returns only Critical/High severity correctness rules (for --fast mode).
func RegisterCritical(ctx *analyzer.AnalysisContext) []finding.Detector {
	return []finding.Detector{
		correctness.NewC001Detector(ctx),
		correctness.NewC002Detector(ctx),
		correctness.NewC003Detector(ctx),
		correctness.NewC005Detector(ctx),
		correctness.NewC012Detector(ctx),
	}
}

// FilterByCategory returns only detectors matching the given categories.
func FilterByCategory(all []finding.Detector, categories []string) []finding.Detector {
	if len(categories) == 0 {
		return all
	}

	catSet := make(map[string]bool)
	for _, c := range categories {
		catSet[strings.TrimSpace(c)] = true
	}

	var result []finding.Detector

	for _, d := range all {
		if catSet[detectorCategory(d.Name())] {
			result = append(result, d)
		}
	}

	return result
}

// FilterByRuleIDs returns only detectors whose name starts with one of the given rule IDs.
// Rule IDs are case-insensitive and matched as prefixes (e.g., "C001" matches "C001-broken-command-id").
func FilterByRuleIDs(all []finding.Detector, ruleIDs []string) []finding.Detector {
	if len(ruleIDs) == 0 {
		return all
	}

	idSet := make(map[string]bool)
	for _, id := range ruleIDs {
		idSet[strings.ToUpper(strings.TrimSpace(id))] = true
	}

	var result []finding.Detector
	for _, d := range all {
		for id := range idSet {
			if strings.HasPrefix(d.Name(), id) {
				result = append(result, d)

				break
			}
		}
	}

	return result
}

// IsRuleID returns true if s looks like a rule ID (uppercase letter + 3 digits, e.g., "C001").
func IsRuleID(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) < 4 {
		return false
	}
	if s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

// ruleCategoryCache maps rule ID → category, built once from AllRules.
// Eliminates the O(N) linear scan that detectorCategory used to do per detector.
//
//nolint:gochecknoglobals // intentional memoized cache
var ruleCategoryCache = sync.OnceValue(func() map[string]string {
	m := make(map[string]string, len(AllRules()))
	for _, r := range AllRules() {
		if r.ID != "" {
			m[r.ID] = r.Category
		}
	}
	return m
})

// detectorCategory returns the category for a detector by its rule ID prefix.
// Uses a cached O(1) map lookup instead of a per-call linear scan.
func detectorCategory(name string) string {
	cats := ruleCategoryCache()
	for id, cat := range cats {
		if len(name) >= len(id) && name[:len(id)] == id {
			return cat
		}
	}
	return ""
}

// ListRules prints all available rules.
func ListRules() string {
	var sb strings.Builder
	sb.WriteString("Available cqrs-lint rules:\n\n")

	for _, r := range AllRules() {
		fixStr := ""
		if r.AutoFix {
			fixStr = " [auto-fixable]"
		}

		fmt.Fprintf(
			&sb,
			"  %s  %-35s  [%s]  %s%s\n",
			r.ID,
			r.Name,
			r.Severity,
			r.Description,
			fixStr,
		)
	}

	return sb.String()
}
