package main

import (
	"errors"
	"path/filepath"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// The scopes an owner-policy violation can sit in: an ancestor config judged
// on its own, or the effective configuration the lint runs with.
const (
	scopeAncestor  = "ancestor"
	scopeEffective = "effective"
)

// policyViolation is one owner-policy violation with the place it was found,
// so a report can name the file without parsing the message.
type policyViolation struct {
	Scope   string      `json:"scope"`
	Path    string      `json:"path"`
	Kind    policy.Kind `json:"kind"`
	Rule    string      `json:"rule,omitempty"`
	Where   string      `json:"where"`
	Reason  string      `json:"reason,omitempty"`
	Class   string      `json:"class,omitempty"`
	Message string      `json:"message"`

	source policy.Violation
}

// newPolicyViolation places v, a violation of the config at path, in scope.
func newPolicyViolation(scope, path string, v policy.Violation) policyViolation {
	return policyViolation{
		Scope:   scope,
		Path:    path,
		Kind:    v.Kind,
		Rule:    v.Rule,
		Where:   v.Where,
		Reason:  v.Reason,
		Class:   v.Class,
		Message: violationText(v),
		source:  v,
	}
}

// violationText renders a violation as the sentence the CLI prints: the
// message, preceded by the plain text of the cause chain, without the
// error-family prefix.
func violationText(err error) string {
	e, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		return err.Error()
	}

	if cause := e.Cause(); cause != nil {
		return plainText(cause) + " " + e.Message()
	}

	return e.Message()
}

// plainText renders err without the error-family prefix, cause first.
func plainText(err error) string {
	e, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		return err.Error()
	}

	if cause := e.Cause(); cause != nil {
		return plainText(cause) + " " + e.Message()
	}

	return e.Message()
}

// err returns the violation as the error the lint run fails with. An
// ancestor's names its file and the linter, like a load error does.
func (v policyViolation) err() error {
	if v.Scope == scopeAncestor {
		return errorfamily.WrapRejectionf(
			v.source,
			"cqrs_lint.policy_check_ancestor_violation",
			"cqrs-lint: %s",
			v.Path,
		)
	}

	return v.source
}

// checkOwnerPolicy holds the merged lint configuration against the owner
// policy (ADR-0170): every ancestor config on its own, then the effective
// config (preset, local and ancestor disables plus the merged owner waivers).
// A violation is a hard error, like an invalid waiver: a config that turns
// off a locked rule must fail the gate in the CLI and the embedded path
// alike. Every violation is reported, so one run names everything to repair.
func checkOwnerPolicy(cfg *AppConfig) error {
	violations, err := policyViolations(cfg)
	if err != nil {
		return err
	}

	errs := make([]error, len(violations))
	for i, v := range violations {
		errs[i] = v.err()
	}

	if len(errs) == 0 {
		return nil
	}

	return errorfamily.WrapOrchestration(
		errorfamily.Compose(errs...),
		"cqrs_lint.policy_check_violations",
		"owner policy violations",
	)
}

// policyViolations lists every owner-policy violation of the lint target:
// each ancestor config judged with its own waivers, nearest first, then the
// effective configuration with the waivers of the clean ancestors merged
// in. An ancestor config that cannot be read is an error.
func policyViolations(cfg *AppConfig) ([]policyViolation, error) {
	var out []policyViolation
	var waivers []analyzer.OwnerWaiver

	err := forEachAncestorConfig(cfg.Path, func(dir string, anc analyzer.ProjectConfig, found bool) error {
		if !found {
			return nil
		}

		path := filepath.Join(dir, analyzer.ConfigFileName)
		ancViolations := anc.PolicyViolations()
		for _, v := range ancViolations {
			out = append(out, newPolicyViolation(scopeAncestor, path, v))
		}

		if len(ancViolations) == 0 {
			waivers = append(waivers, anc.Policy.OwnerWaivers...)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	merged := cfg.Policy
	merged.OwnerWaivers = append(append([]analyzer.OwnerWaiver{}, merged.OwnerWaivers...), waivers...)
	effective := analyzer.ProjectConfig{Rules: cfg.Rules, Scorecard: cfg.ScorecardSettings, Policy: merged}
	for _, v := range effective.PolicyViolations() {
		out = append(out, newPolicyViolation(scopeEffective, cfg.Path, v))
	}

	return out, nil
}

// forEachAncestorConfig walks from the lint directory's parent up to the
// filesystem root and calls fn for every directory with the config it holds,
// nearest ancestor first; found is false for a directory without one. A
// config that cannot be read or decoded stops the walk with that error. The
// lint directory's own config is not an ancestor.
func forEachAncestorConfig(lintPath string, fn func(dir string, cfg analyzer.ProjectConfig, found bool) error) error {
	absPath, err := filepath.Abs(lintPath)
	if err != nil {
		return errorfamily.WrapInfrastructuref(
			err,
			"cqrs_lint.policy_check_resolve_path",
			"resolve lint path %s",
			lintPath,
		)
	}

	for cursor := filepath.Dir(absPath); ; {
		cfg, found, err := analyzer.ReadProjectPolicyConfig(cursor)
		if err != nil {
			return errorfamily.WrapInfrastructuref(err, "cqrs_lint.policy_check_read_ancestor_config", "cqrs-lint")
		}

		if err := fn(cursor, cfg, found); err != nil {
			return err
		}

		parent := filepath.Dir(cursor)
		if parent == cursor {
			return nil
		}

		cursor = parent
	}
}
