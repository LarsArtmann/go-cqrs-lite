package adoption_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// F005 must accept the shipped schema API: system.SchemaEvent[T] is the
// package-level declaration builder (Go forbids type parameters on methods),
// and a project declaring every event through it has the migration seam
// without schema.NewUpcaster. Regression pin for issue #175.
func TestF005_NoFindingWithSchemaEventDeclaration(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

func leadSchemas(set *system.SchemaSet) *system.SchemaSet {
	event.New("user.created", sid, st, v, p, event.WithSchemaVersion(2))

	return system.SchemaEvent[UserCreated](set, "user.created", 2)
}
`,
	})

	ruletest.AssertRule(t, ruletest.RunDetector(t, adoption.NewF005Detector(ctx)), "F005", 0)
}

func TestF005_StillFiresWithoutUpcasterOrSchemaEvent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

func _() {
	event.New("user.created", sid, st, v, p, event.WithSchemaVersion(2))
}
`,
	})

	ruletest.AssertRule(t, ruletest.RunDetector(t, adoption.NewF005Detector(ctx)), "F005", 1)
}

// A named-constant version cannot be proven to be beyond the first, so it
// does not fire on its own.
func TestF005_ConstantVersionDoesNotFireAlone(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

const leadSchemaVersion = 1

func _() {
	event.New("user.created", sid, st, v, p, event.WithSchemaVersion(leadSchemaVersion))
}
`,
	})

	ruletest.AssertRule(t, ruletest.RunDetector(t, adoption.NewF005Detector(ctx)), "F005", 0)
}
