package main

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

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

	// source is the violation as the error the lint run fails with: a
	// policy.Violation of the owner policy, or the Err of a scorecard-waiver
	// violation.
	source error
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
		Message: plainText(v),
		source:  v,
	}
}

// newScorecardWaiverViolation places v, a scorecard-waiver violation of the
// config at path, in scope. It names no rule: the module key sits in Where.
func newScorecardWaiverViolation(
	scope, path string,
	v analyzer.ScorecardWaiverViolation,
) policyViolation {
	return policyViolation{
		Scope:   scope,
		Path:    path,
		Kind:    v.Kind,
		Where:   v.Where,
		Message: plainText(v.Err),
		source:  v.Err,
	}
}

// appendConfigViolations adds every violation of one config to out, placed
// in scope at path: the owner-policy violations first, then the scorecard
// waivers' date violations judged at now.
func appendConfigViolations(
	out *[]policyViolation,
	scope, path string,
	cfg analyzer.ProjectConfig,
	now time.Time,
) {
	for _, v := range cfg.PolicyViolations() {
		*out = append(*out, newPolicyViolation(scope, path, v))
	}
	for _, v := range cfg.ScorecardWaiverViolationsAt(now) {
		*out = append(*out, newScorecardWaiverViolation(scope, path, v))
	}
}

// plainText renders an error as the sentence the CLI prints: the plain text
// of the cause chain followed by the message, without the error-family
// prefix; a non errorfamily error renders as err.Error().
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
// config (preset, local and ancestor disables plus the owner waivers,
// deduplicated by rule ID so a waiver an ancestor shares with the target
// counts once). A violation is a hard error, like an invalid waiver: a
// config that turns off a locked rule must fail the gate in the CLI and the
// embedded path alike. Every violation is reported, so one run names
// everything to repair. The clock is time.Now(); checkOwnerPolicyAt takes
// it explicitly.
func checkOwnerPolicy(cfg *AppConfig) error {
	return checkOwnerPolicyAt(cfg, time.Now())
}

// checkOwnerPolicyAt is checkOwnerPolicy with the clock the scorecard
// waivers read their until dates from given explicitly.
func checkOwnerPolicyAt(cfg *AppConfig, now time.Time) error {
	violations, err := policyViolationsAt(cfg, now)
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
// effective configuration with the waivers of the clean ancestors merged in,
// deduplicated by rule ID so a waiver the effective config already carries
// counts once. An ancestor config that cannot be read is an error. The
// clock is time.Now(); policyViolationsAt takes it explicitly.
func policyViolations(cfg *AppConfig) ([]policyViolation, error) {
	return policyViolationsAt(cfg, time.Now())
}

// policyViolationsAt is policyViolations with the clock the scorecard
// waivers read their until dates from given explicitly.
func policyViolationsAt(cfg *AppConfig, now time.Time) ([]policyViolation, error) {
	var out []policyViolation
	var waivers []analyzer.OwnerWaiver

	err := forEachAncestorConfig(cfg.Path, func(dir string, anc analyzer.ProjectConfig, found bool) error {
		if !found {
			return nil
		}

		path := filepath.Join(dir, analyzer.ConfigFileName)
		ancViolations := anc.PolicyViolations()
		appendConfigViolations(&out, scopeAncestor, path, anc, now)

		if len(ancViolations) == 0 {
			waivers = append(waivers, anc.Policy.OwnerWaivers...)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	merged := cfg.Policy
	merged.OwnerWaivers = mergedOwnerWaivers(merged.OwnerWaivers, waivers)
	effective := analyzer.ProjectConfig{Rules: cfg.Rules, Scorecard: cfg.ScorecardSettings, Policy: merged}
	appendConfigViolations(&out, scopeEffective, cfg.Path, effective, now)

	return out, nil
}

// mergedOwnerWaivers joins the effective config's own owner waivers with the
// clean ancestors': a rule an earlier waiver already covers counts once,
// first occurrence wins, the same shape the policy package applies to a
// single config. An ancestor's waiver that the effective config carries
// again (the root config of a subdirectory lint target) must not surface as
// a duplicate. Two waivers for one rule inside a single config stay real:
// each config is judged on its own, and the effective config's own list is
// kept verbatim.
func mergedOwnerWaivers(own, ancestors []analyzer.OwnerWaiver) []analyzer.OwnerWaiver {
	seen := make(map[string]bool, len(own)+len(ancestors))
	merged := make([]analyzer.OwnerWaiver, 0, len(own)+len(ancestors))
	for _, w := range own {
		seen[waiverRuleID(w)] = true
		merged = append(merged, w)
	}

	for _, w := range ancestors {
		id := waiverRuleID(w)
		if seen[id] {
			continue
		}

		seen[id] = true
		merged = append(merged, w)
	}

	return merged
}

// waiverRuleID is the rule ID a waiver is keyed by, normalized the way the
// policy package normalizes rule IDs.
func waiverRuleID(w analyzer.OwnerWaiver) string {
	return strings.ToUpper(strings.TrimSpace(w.Rule))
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
