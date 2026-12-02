package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// errPolicyViolations makes the policy command exit non-zero, like a gate.
var errPolicyViolations = errors.New("owner policy violations")

// setupPolicyCommand registers `cqrs-lint policy`: the owner-policy check
// on its own, listing every violation of the lint target and its ancestor
// configs instead of failing at the first. It loads no package, so a fleet
// census can run it per repository cheaply.
func setupPolicyCommand(cli *cmdguard.CLI[AppConfig]) error {
	cmd, err := cmdguard.NewCommand(
		"policy",
		cmdguard.NoFlags{},
		func(_ context.Context, cfg *AppConfig, _ cmdguard.NoFlags) error {
			if err := validateFormatFlag(cfg.Format, formatsPolicy...); err != nil {
				return err
			}

			// The normalization a lint run applies to the configuration,
			// minus the package load: the config rebound to --path, preset
			// defaults, rule-key validation and the ancestor merge.
			applyConfigOverrides(cfg, &analyzer.AnalysisContext{})

			violations, err := policyViolations(cfg)
			if err != nil {
				return err
			}

			if strings.EqualFold(strings.TrimSpace(cfg.Format), "json") {
				err = renderPolicyJSON(os.Stdout, violations)
			} else {
				renderPolicyText(os.Stdout, cfg.Path, violations)
			}
			if err != nil {
				return err
			}

			if len(violations) > 0 {
				return fmt.Errorf("%w: %d in %s", errPolicyViolations, len(violations), cfg.Path)
			}

			return nil
		},
		cmdguard.WithShort(withFormatsSuffix(
			"Check the project config against the owner policy and list every violation",
			formatsPolicy,
		)),
		cmdguard.WithNoArgs(),
	)

	return registerCommand(cli, "policy", cmd, err)
}

// renderPolicyText prints one line per violation, the clean case included.
func renderPolicyText(w io.Writer, path string, violations []policyViolation) {
	if len(violations) == 0 {
		fmt.Fprintf(w, "owner policy: no violations in %s\n", path)

		return
	}

	fmt.Fprintf(w, "owner policy: %d violation(s) in %s\n", len(violations), path)
	for _, v := range violations {
		fmt.Fprintf(w, "  [%s] %s: %s\n", v.Scope, v.Path, v.Message)
	}
}

// renderPolicyJSON prints the violations as one deterministic JSON array;
// a clean target prints an empty array, never null.
func renderPolicyJSON(w io.Writer, violations []policyViolation) error {
	if violations == nil {
		violations = []policyViolation{}
	}

	data, err := json.Marshal(violations, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("render policy json: %w", err)
	}

	_, err = fmt.Fprintln(w, string(data))

	return err
}
