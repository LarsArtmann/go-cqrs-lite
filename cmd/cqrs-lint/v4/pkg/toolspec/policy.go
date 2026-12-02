package toolspec

import (
	"fmt"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// checkPolicyWithoutLint holds a module that has nothing to lint, because
// it imports no go-cqrs-lite, to the owner policy anyway: its own config
// and every ancestor config. The CLI fails the same files, so the embedded
// path must too; before 2026-12-01 a host silently honored a locked disable
// in a non-consumer project (found by the BuildFlow end-to-end run).
func checkPolicyWithoutLint(dir string) error {
	if _, _, err := analyzer.LoadProjectPolicy(dir); err != nil {
		return fmt.Errorf("cqrs-lint: %w", err)
	}

	if _, err := analyzer.LoadParentRulesConfig(dir); err != nil {
		return fmt.Errorf("cqrs-lint: parent configs: %w", err)
	}

	return nil
}
