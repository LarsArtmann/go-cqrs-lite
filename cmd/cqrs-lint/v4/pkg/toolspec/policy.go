package toolspec

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// checkPolicyWithoutLint holds a module that has nothing to lint, because
// it imports no go-cqrs-lite, to the owner policy anyway: its own config
// and every ancestor config. The CLI fails the same files, so the embedded
// path must too; before 2026-12-01 a host silently honored a locked disable
// in a non-consumer project (found by the BuildFlow end-to-end run).
func checkPolicyWithoutLint(dir string) error {
	if _, _, err := analyzer.LoadProjectPolicy(dir); err != nil {
		return errorfamily.WrapRejection(err, "cqrs_lint.tool_policy_load_project_policy", "cqrs-lint")
	}

	if _, err := analyzer.LoadParentRulesConfig(dir); err != nil {
		return errorfamily.WrapRejection(err, "cqrs_lint.tool_policy_load_parent_configs", "cqrs-lint: parent configs")
	}

	return nil
}
