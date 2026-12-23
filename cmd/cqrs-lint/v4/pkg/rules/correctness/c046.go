package correctness

import (
	"context"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// NewC046Detector is a temporary skeleton used once to prove the C046 tests
// are not vacuous; it reports nothing.
//
//nolint:ireturn // factory returns public interface
func NewC046Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	_ = ctx

	return finding.NamedDetectorFunc(
		"C046-memory-only-replay-guard",
		func(context.Context) ([]finding.Finding, error) {
			return nil, nil
		},
	)
}
