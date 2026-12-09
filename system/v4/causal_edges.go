package system

import (
	"cmp"
	"slices"
)

// CausalEdgeKind names the kind of a [CausalEdge].
type CausalEdgeKind string

// CausalEdge is one causal edge the composition root wired: From causes To.
type CausalEdge struct {
	Kind CausalEdgeKind
	From string // command type
	To   string // event type
}

// CausalEmits is the edge kind for "command emits event".
const CausalEmits CausalEdgeKind = "emits"

// CausalEdges returns every causal edge declared through [RegisterCommand],
// deduplicated and sorted by kind, then From, then To. The returned slice is a copy.
func (s *System) CausalEdges() []CausalEdge {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var out []CausalEdge

	for cmdType, decl := range s.cmdDecl {
		for _, evtType := range decl.emits {
			out = append(out, CausalEdge{Kind: CausalEmits, From: string(cmdType), To: string(evtType)})
		}
	}

	slices.SortFunc(out, func(a, b CausalEdge) int {
		return cmp.Or(
			cmp.Compare(a.Kind, b.Kind),
			cmp.Compare(a.From, b.From),
			cmp.Compare(a.To, b.To),
		)
	})

	return slices.Compact(out)
}
