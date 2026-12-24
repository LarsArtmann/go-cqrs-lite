package correctness

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// C038: Event-type string typo detection.
//
// Cross-references event type strings emitted via event.New/NewEvent against
// the handled set: the case labels in fold/apply functions and the fold arms
// of a metaengine.Query declaration. If an emitted type does NOT match
// any handled type but is within edit distance 1-2 of one that does, the event
// is likely a typo: it will be silently dropped by the fold because the switch
// arm never matches.
//
// A metaengine fold arm is a handler exactly like a switch case. A string arm
// (metaengine.OnTyped("task.done", ...)) handles the event type it names. A
// struct-sample arm (metaengine.OnRecord(TaskDone{}, ...)) handles the event
// type that equals the sample's Go type name, which is what metaengine.On and
// OnRecord derive from the sample, so a sample-based API emits under that
// name. A handled type is skipped here and is a near-miss candidate for every
// other emission, exactly like a case label.
//
// This catches one of the most insidious event-sourcing bugs: the decider
// emits "user.creted" (typo) but the fold handles "user.created". The event
// is persisted to the store, replayed on every load, but never applied to
// state: the aggregate silently loses data.
//
//nolint:ireturn // factory returns public interface
func NewC038Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"C038-event-type-typo",
		func(_ context.Context) ([]finding.Finding, error) {
			handled := c038HandledTypes(ctx)
			if len(handled) == 0 || len(ctx.Registry.EventTypesEmitted) == 0 {
				return nil, nil
			}

			return c038NearMissFindings(ctx, handled), nil
		},
	)
}

// c038HandledTypes returns every event type a handler consumes, without
// duplicates: the switch fold cases, the event types of the metaengine fold
// arms and the type names of their struct samples. A sample lives on its
// Query declaration (QueryDeclInfo.SampleTypes), apart from the event types
// the published projection carries.
func c038HandledTypes(ctx *analyzer.AnalysisContext) []string {
	handled := ctx.CollectFoldCaseStrings()
	for _, proj := range ctx.Registry.MetaengineProjections {
		handled = c038AppendUnseen(handled, proj.EventTypes)
	}

	for _, query := range ctx.Registry.MetaengineQueries {
		handled = c038AppendUnseen(handled, query.SampleTypes)
	}

	return handled
}

// c038AppendUnseen appends the candidates handled does not carry yet, in
// order.
func c038AppendUnseen(handled, candidates []string) []string {
	for _, eventType := range candidates {
		if !slices.Contains(handled, eventType) {
			handled = append(handled, eventType)
		}
	}

	return handled
}

// c038NearMissFindings reports every emitted type that no handler consumes
// but that sits within edit distance 2 of a handled one.
func c038NearMissFindings(
	ctx *analyzer.AnalysisContext,
	handled []string,
) []finding.Finding {
	handledSet := make(map[string]bool, len(handled))
	for _, eventType := range handled {
		handledSet[eventType] = true
	}

	var findings []finding.Finding

	for eventType, emission := range ctx.Registry.EventTypesEmitted {
		if handledSet[eventType] {
			continue
		}

		closest, dist := nearestMatch(eventType, handled)
		if closest == "" || dist > 2 {
			continue
		}

		f, err := c038Finding(ctx, eventType, emission, closest, dist)
		lintutil.AppendBuild(&findings, f, err)
	}

	return findings
}

// c038Finding builds the finding for one near-miss emission, anchored at its
// emission site.
func c038Finding(
	ctx *analyzer.AnalysisContext,
	eventType string,
	emission analyzer.EventEmission,
	closest string,
	dist int,
) (finding.Finding, error) {
	return findingTemplate.Builder(
		"C038",
		fmt.Sprintf(
			"event type %q is emitted but no fold handles it, "+
				"did you mean %q? (edit distance %d); "+
				"events emitted but not handled are silently dropped during replay",
			eventType, closest, dist,
		),
		finding.SeverityError,
		finding.Pos(finding.FilePath(emission.File), emission.Line, 1),
	).
		WithConfidence(finding.ConfidenceHigh).
		WithFixStrategy(finding.FixStrategySuggest).
		WithSuggestion(fmt.Sprintf("Change the event type string from %q to %q", eventType, closest)).
		WithSnippet(ctx.SourceLine(emission.File, emission.Line)).
		Build()
}

// nearestMatch returns the closest string from candidates to target, along
// with its edit distance. Returns "" if candidates is empty.
//
// Two-tier matching:
//  1. Normalized match: if target and candidate differ only in case and
//     separators (., _, -), return distance 0 (certain match).
//  2. Levenshtein distance: catches character-level typos.
func nearestMatch(target string, candidates []string) (string, int) {
	normTarget := normalizeEventType(target)
	for _, c := range candidates {
		if normalizeEventType(c) == normTarget {
			return c, 0
		}
	}

	best := ""
	bestDist := -1

	for _, c := range candidates {
		d := editDistance(target, c)
		if bestDist == -1 || d < bestDist {
			best = c
			bestDist = d
		}
	}

	return best, bestDist
}

// normalizeEventType lowercases the string and removes common separators
// (., _, -). Two event types that normalize to the same string are almost
// certainly the same event with different naming conventions (PascalCase
// vs dot.notation vs snake_case).
func normalizeEventType(s string) string {
	s = strings.ToLower(s)
	for _, sep := range []string{".", "_", "-"} {
		s = strings.ReplaceAll(s, sep, "")
	}

	return s
}

// editDistance computes the Levenshtein distance between two strings.
// Used for typo detection: a distance of 1-2 indicates a likely typo.
func editDistance(a, b string) int {
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}

	if lb == 0 {
		return la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)

	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i

		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			curr[j] = min3(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}

		prev, curr = curr, prev
	}

	return prev[lb]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}

	if c < a {
		return c
	}

	return a
}
