package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// errPolicyViolations makes the policy command exit non-zero, like a gate.
var errPolicyViolations error = errorfamily.NewRejection(
	"cqrs_lint.policy_command_violations",
	"owner policy violations",
)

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

			// The lint target's own config is the whole subject here, so it is
			// read from --path directly. A lint run binds the config from the
			// process cwd and only rebinds when that cwd carries a config of
			// its own; run from a config-less directory, this command would
			// judge tag defaults and report a false clean.
			target, found, err := readPolicyTarget(cfg.Path)
			if err != nil {
				return err
			}
			if found {
				target.Format = cfg.Format
				target.Color = cfg.Color
				*cfg = target
			}

			// The normalization a lint run applies to an already-bound
			// config: preset defaults, rule-key validation and the ancestor
			// merge.
			normalizeConfig(cfg, &analyzer.AnalysisContext{})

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
				return errorfamily.WrapRejectionf(
					errPolicyViolations, "cqrs_lint.policy_command_violation_count",
					"%d in %s", len(violations), cfg.Path,
				)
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

// readPolicyTarget reads the config of the directory --path names into an
// AppConfig, the way a lint run started inside that directory would have
// bound it. found is false when the target has no config file; its
// ancestors are read by policyViolations, not here.
func readPolicyTarget(path string) (AppConfig, bool, error) {
	data := loadConfigFileBytes(filepath.Join(path, analyzer.ConfigFileName))
	if data == nil {
		return AppConfig{}, false, nil
	}

	var cfg AppConfig
	if _, err := (JSONCLoader{}).Load(data, &cfg); err != nil {
		return AppConfig{}, true, errorfamily.WrapInfrastructuref(
			err, "cqrs_lint.policy_command_load_config",
			"cqrs-lint: %s", filepath.Join(path, analyzer.ConfigFileName),
		)
	}
	cfg.Path = path

	return cfg, true, nil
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
		return errorfamily.WrapInfrastructuref(err, "cqrs_lint.policy_command_render_json", "render policy json")
	}

	_, err = fmt.Fprintln(w, string(data))

	return err
}
