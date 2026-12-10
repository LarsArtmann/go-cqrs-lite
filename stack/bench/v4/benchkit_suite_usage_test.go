package bench

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/benchkit/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
	"github.com/larsartmann/go-cqrs-lite/stack/v4"
)

// TestRunSuite_ReportsUsageMetrics pins the go test -bench surface: the
// custom units that say what a run was bound by reach the benchmark line.
func TestRunSuite_ReportsUsageMetrics(t *testing.T) {
	t.Parallel()

	br := testing.Benchmark(func(b *testing.B) {
		benchkit.RunSuite(b, benchkit.Config{
			Profile:     benchkit.ProfileDev,
			PayloadSize: 64,
		}, func() (*stack.Bundle, error) {
			return memory.New()
		})
	})

	for _, unit := range []string{"cpu-share", "sys-share", "B/peak-rss"} {
		if _, ok := br.Extra[unit]; !ok {
			t.Errorf("benchmark line lacks the %q unit; got %q", unit, br.String())
		}
	}
}
