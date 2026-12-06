package analyzer

import (
	"encoding/json/v2"
	"io"
	"os"
	"path/filepath"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// PolicySettings and OwnerWaiver are the owner-policy config types
// (package policy), aliased here so a ProjectConfig reads as one shape.
type (
	PolicySettings = policy.Settings
	OwnerWaiver    = policy.Waiver
)

// Policy error sentinels, re-exported for callers that match with errors.Is.
var (
	ErrPolicy        = policy.Err
	ErrLockedRule    = policy.ErrLocked
	ErrRefusedReason = policy.ErrRefused
)

// PolicyViolations lists every owner-policy violation of this config with
// its class and rule, in check order. See policy.Violations.
func (p ProjectConfig) PolicyViolations() []policy.Violation {
	waivedReasons := make([]string, 0, len(p.Scorecard.Waivers))
	for _, w := range p.Scorecard.Waivers {
		waivedReasons = append(waivedReasons, w.Reason)
	}

	return policy.Violations(
		p.Rules.Disable,
		p.Rules.DisableReasons,
		p.Rules.SeverityOverrides,
		p.Policy.OwnerWaivers,
		waivedReasons,
	)
}

// CheckPolicy validates this config against the owner policy (ADR-0170)
// and returns every violation: the one violation when it stands alone, all
// of them joined otherwise, so a single run names everything to repair.
// errors.Is matches ErrPolicy, ErrLockedRule and ErrRefusedReason on the
// result.
func (p ProjectConfig) CheckPolicy() error {
	switch violations := p.PolicyViolations(); len(violations) {
	case 0:
		return nil
	case 1:
		return violations[0]
	default:
		errs := make([]error, len(violations))
		for i, v := range violations {
			errs[i] = v
		}

		return errorfamily.WrapOrchestration(
			errorfamily.Compose(errs...),
			"cqrs_lint.scorecard_policy_violations",
			"owner policy violations",
		)
	}
}

// LoadProjectPolicy reads dir's config and checks it against the owner
// policy. It is how an ancestor config is held to the policy: the ancestor's
// own disables are judged with the ancestor's own waivers. Unlike
// LoadProjectConfig it prints no rule-key warnings. The second return is
// false when dir has no config file.
func LoadProjectPolicy(dir string) (PolicySettings, bool, error) {
	cfg, found, err := ReadProjectPolicyConfig(dir)
	if err != nil || !found {
		return PolicySettings{}, found, err
	}

	if err := cfg.CheckPolicy(); err != nil {
		return PolicySettings{}, true, errorfamily.WrapRejectionf(
			err,
			"cqrs_lint.scorecard_policy_violation",
			"%s",
			filepath.Join(dir, ConfigFileName),
		)
	}

	return cfg.Policy, true, nil
}

// configWarnings receives the rules-config validation warnings raised while
// loading a project config. The embedded (toolspec) path has no caller-owned
// writer to pass, so it defaults to stderr like the loader's other warnings.
//
//nolint:gochecknoglobals // injectable seam, swapped by tests
var configWarnings io.Writer = os.Stderr

// rawRulesBlock returns the re-encoded "rules" object of a stripped config
// document, or nil when there is none — the input Rules.Validate needs to
// report unknown keys.
func rawRulesBlock(stripped []byte) []byte {
	var top map[string]any
	if err := json.Unmarshal(stripped, &top); err != nil {
		return nil
	}

	raw, err := json.Marshal(top["rules"], json.Deterministic(true))
	if err != nil || string(raw) == "null" {
		return nil
	}

	return raw
}

// ScorecardSettings is the scorecard subset of .cqrs-lint.json: recorded
// refusals for catalog modules that genuinely have no use case in this
// project, plus explicit usage pins for modules whose usage import detection
// cannot see. A waiver moves the row out of MISSING into a visible WAIVED
// partition — the refusal is recorded with its justification and revisit
// trigger instead of evaporating into prose the tool never sees again.
type ScorecardSettings struct {
	// Waivers records per-module adoption refusals. Validated by
	// ValidateScorecardWaivers at config load time; the scorecard
	// additionally refuses to waive rows that are used or irrelevant.
	Waivers []ScorecardWaiver `json:"waivers,omitempty"`

	// Modules pins module usage explicitly, overriding import detection for
	// composition-root consumers: `"modules": {"projectionhost": true}``
	// marks the module used when the system composition root wires it behind
	// an accessor (sys.ProjectionHost()) no import scan can attribute. Only
	// true is meaningful — false is rejected because recording a refusal is
	// what waivers are for, with a reason and a revisit trigger.
	Modules map[string]bool `json:"modules,omitempty"`
}

// ScorecardWaiver is one recorded refusal of one scorecard module.
//
// The scorecard exists to drive consumers toward maximal, most-modern
// go-cqrs-lite usage — a waiver is a deliberate, reviewable exception to
// that pressure, not a way to silence it: waived rows render as WAIVED with
// the reason and trigger attached, and the waiver file is committed with the
// project so every reviewer sees it.
type ScorecardWaiver struct {
	// Key is the catalog module key being waived (e.g. "graph"). Must name a
	// known scored catalog entry.
	Key string `json:"key"`
	// Reason is the mandatory justification. An unconditional refusal
	// without a reason is exactly the "do NOT chase the grade" moat the
	// scorecard exists to prevent.
	Reason string `json:"reason"`
	// Trigger names the condition under which the waiver must be
	// re-litigated (e.g. "daemon lands or a second writer appears").
	// Rendered with the waived row. Optional but strongly encouraged: a
	// waiver without a trigger is a permanent pin by accident.
	Trigger string `json:"trigger,omitempty"`
}

// ErrScorecardWaiver prefixes every waiver validation failure; dynamic
// detail (duplicate key, unknown module, ...) wraps this sentinel so
// callers can match with errors.Is.
var ErrScorecardWaiver error = errorfamily.NewRejection("cqrs_lint.waiver_invalid", "scorecard waiver")

// scoredModuleKeys builds the scored-module lookup set shared by waiver and
// pin validation.
func scoredModuleKeys() map[ModuleKey]bool {
	scored := make(map[ModuleKey]bool, len(DefaultCatalog.Scored()))
	for _, e := range DefaultCatalog.Scored() {
		scored[e.Key] = true
	}
	return scored
}

// ValidateScorecardWaivers checks waivers against the default catalog:
// keys must be known scored modules, reasons must be non-empty, and keys
// must be unique. Returns the first violation wrapped with the key.
func ValidateScorecardWaivers(waivers []ScorecardWaiver) error {
	if len(waivers) == 0 {
		return nil
	}

	scored := scoredModuleKeys()

	seen := make(map[string]bool, len(waivers))
	for _, w := range waivers {
		switch {
		case w.Key == "":
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.waiver_empty_key",
				"scorecard waiver: key must not be empty",
			)
		case seen[w.Key]:
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.waiver_duplicate_key",
				"scorecard waiver: duplicate key %q",
				w.Key,
			)
		case !scored[ModuleKey(w.Key)]:
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.waiver_unknown_module_key",
				"scorecard waiver: unknown module key %q (must be a scored catalog key)",
				w.Key,
			)
		case strings.TrimSpace(w.Reason) == "":
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.waiver_no_reason",
				"scorecard waiver for %q: reason must not be empty",
				w.Key,
			)
		}
		seen[w.Key] = true
	}

	return nil
}

// ValidateScorecardModulePins checks usage pins against the default catalog:
// keys must be known scored modules, and only true is accepted — a false pin
// is a refusal, which waivers record properly (with a reason and a revisit
// trigger) instead of a bare boolean.
func ValidateScorecardModulePins(pins map[string]bool) error {
	if len(pins) == 0 {
		return nil
	}

	scored := scoredModuleKeys()

	for key, used := range pins {
		switch {
		case !scored[ModuleKey(key)]:
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.scorecard_pin_unknown_module_key",
				"scorecard waiver: unknown module key %q (must be a scored catalog key)",
				key,
			)
		case !used:
			return errorfamily.WrapRejectionf(
				ErrScorecardWaiver,
				"cqrs_lint.scorecard_pin_false_unsupported",
				"scorecard waiver for %q: false pins are not supported — record a waiver with a reason instead",
				key,
			)
		}
	}

	return nil
}
