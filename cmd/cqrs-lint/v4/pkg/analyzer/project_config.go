package analyzer

import (
	"encoding/json/v2"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// errUnknownPreset is the static sentinel wrapped by every unknown-preset
// error; the path and valid names are the dynamic context around it.
var errUnknownPreset error = errorfamily.NewRejection("cqrs_lint.unknown_preset", "unknown preset")

// ConfigFileName is the per-project configuration file cqrs-lint reads from
// the linted directory. Both the CLI and the embedded (toolspec) detection
// path honor it — before the embedded path did, hosts running cqrs-lint as a
// library silently ignored every setting in the file while the CLI honored
// the same file, making the config a no-op lie for SDK consumers.
const ConfigFileName = ".cqrs-lint.json"

// ProjectConfig is the project-behavior subset of .cqrs-lint.json: the named
// preset and the rules block. Output keys (format, color, group-by) and
// input-filter keys (exclude, min-confidence, min-severity) are CLI-surface
// concerns and intentionally NOT modeled here: the embedded detection path
// never renders output and must not drop findings a host (e.g. BuildFlow)
// aggregates itself.
type ProjectConfig struct {
	// Preset is the named preset whose feature flags and rule disables apply
	// as defaults. Empty (the zero value) means no preset: features are
	// auto-detected and no rules are pre-disabled.
	Preset ConfigPreset `json:"preset,omitzero"`

	// Rules carries rule-specific overrides, merged ON TOP of the preset's
	// rules (union for disable lists, config wins for severity overrides).
	Rules RulesConfig `json:"rules,omitzero"`

	// Scorecard carries scorecard behavior settings: recorded per-module
	// adoption waivers. See ScorecardSettings.
	Scorecard ScorecardSettings `json:"scorecard,omitzero"`

	// Policy carries the owner's recorded exceptions to the owner policy
	// (ADR-0170): waivers for locked rules. See policy.Settings.
	Policy policy.Settings `json:"policy,omitzero"`
}

// LoadProjectConfig reads ConfigFileName from dir, decodes it as JSONC
// (// and /* */ comments, plus trailing commas, are allowed), validates it
// and holds it to the owner policy. The second return is false when no
// config file exists — not an error, most consumers have none. A config
// file that exists but cannot be parsed, names an unknown preset, or
// violates the owner policy, is an error: a typo or a silent fallback must
// never lint unconfigured. ReadProjectConfig is the same load without the
// policy check. The clock is time.Now(); LoadProjectConfigAt takes it
// explicitly.
func LoadProjectConfig(dir string) (ProjectConfig, bool, error) {
	return LoadProjectConfigAt(dir, time.Now())
}

// LoadProjectConfigAt is LoadProjectConfig with the clock the policy check
// reads the scorecard waivers' until dates from given explicitly, so a
// test can pass a fixed date.
func LoadProjectConfigAt(dir string, now time.Time) (ProjectConfig, bool, error) {
	cfg, found, err := ReadProjectConfig(dir)
	if err != nil || !found {
		return cfg, found, err
	}

	if err := cfg.CheckPolicyAt(now); err != nil {
		return ProjectConfig{}, true, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_policy_violation", "%s: %v", filepath.Join(dir, ConfigFileName), err,
		)
	}

	return cfg, true, nil
}

// ReadProjectConfig is LoadProjectConfig without the owner-policy check:
// it reads, decodes and validates the config file, prints the rule-key
// warnings a lint run prints, and returns the config even when it violates
// the policy, so a caller can list the violations itself with
// PolicyViolations. The second return is false when no config file exists.
func ReadProjectConfig(dir string) (ProjectConfig, bool, error) {
	cfg, stripped, found, err := readConfigFile(dir)
	if err != nil || !found {
		return cfg, found, err
	}

	// Same normalization the CLI runs on its decoded config (run.go:
	// Rules.Validate before filtering). Without it the embedded (toolspec)
	// path kept lowercase/whitespace disable IDs, which DisabledSet and
	// FilterDisabledFindings compare case-sensitively, kept invalid
	// severities (demoting the rule to info), and never warned about unknown
	// keys or orphaned disable-reasons — one file, two behaviors.
	cfg.Rules.Validate(configWarnings, rawRulesBlock(stripped))

	return cfg, true, nil
}

// ReadProjectPolicyConfig is the quiet read: the config decoded and
// structurally validated, without the rule-key warnings and without the
// policy check. A caller that lists ancestor violations (the CLI's
// `policy` command) uses it, so a config above the lint target is judged
// without printing the lint target's warnings. The second return is false
// when no config file exists.
func ReadProjectPolicyConfig(dir string) (ProjectConfig, bool, error) {
	cfg, _, found, err := readConfigFile(dir)

	return cfg, found, err
}

// readConfigFile reads and decodes dir's config: JSONC, a known preset,
// structurally valid scorecard waivers and pins. It runs no rule-key
// validation and no policy check; the exported readers add those.
func readConfigFile(dir string) (cfg ProjectConfig, stripped []byte, found bool, err error) {
	path := filepath.Join(dir, ConfigFileName)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ProjectConfig{}, nil, false, nil
		}

		return ProjectConfig{}, nil, true, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_read_failed", "read %s: %v", path, err,
		)
	}

	stripped = StripJSONC(data)
	if err := json.Unmarshal(stripped, &cfg); err != nil {
		return ProjectConfig{}, nil, true, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_parse_failed", "parse %s: %v", path, err,
		)
	}

	if cfg.Preset != PresetNone && !IsKnownPreset(cfg.Preset) {
		return ProjectConfig{}, nil, true, errorfamily.WrapRejectionf(
			errUnknownPreset, "cqrs_lint.config_unknown_preset",
			"%s: unknown preset %q (valid: %s)",
			path, cfg.Preset, strings.Join(ValidPresetNames(), ", "),
		)
	}

	if err := ValidateScorecardWaivers(cfg.Scorecard.Waivers); err != nil {
		return ProjectConfig{}, nil, true, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_invalid_scorecard_waivers", "%s: %v", path, err,
		)
	}

	if err := ValidateScorecardModulePins(cfg.Scorecard.Modules); err != nil {
		return ProjectConfig{}, nil, true, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_invalid_module_pins", "%s: %v", path, err,
		)
	}

	return cfg, stripped, true, nil
}

// LoadParentRulesConfig resolves ancestor .cqrs-lint.json rules for config
// inheritance (monorepo support): walking from the immediate parent of dir
// upward to the filesystem root, every ancestor's rules.disable and
// rules.external-api-struct-prefixes are unioned into the result. The module's
// own config (if any) is NOT consulted here — LoadProjectConfig covers it, and
// the caller merges this result underneath it.
//
// Ancestor severity overrides are intentionally NOT inherited (parity with the
// CLI's ancestor walk, which collects disables and prefixes only). Ancestor
// configs are best-effort: an unreadable or malformed file contributes
// nothing and never blocks the run — only the module's own config errors
// loudly. One exception: an ancestor config that violates the owner policy
// (a locked rule disabled, a refused reason) is an error, because an
// ancestor disable reaches every module below it.
//
// This includes the immediate parent, unlike the CLI's ancestor walk, which
// skips it (a cmdguard-copied comment admits its own config loader covers
// that layer; the toolsdk host has no such second loader, and skipping it
// made depth-1 modules ignore a root disable list that depth-2 modules
// honored).
func LoadParentRulesConfig(dir string) (RulesConfig, error) {
	var merged RulesConfig

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return RulesConfig{}, errorfamily.WrapRejectionf(
			err, "cqrs_lint.config_dir_resolve_failed", "resolve %s: %v", dir, err,
		)
	}

	for cursor := filepath.Dir(absDir); ; {
		if _, _, policyErr := LoadProjectPolicy(cursor); policyErr != nil {
			return RulesConfig{}, policyErr
		}

		data, readErr := os.ReadFile(filepath.Join(cursor, ConfigFileName))
		if readErr == nil {
			var top struct {
				Rules RulesConfig `json:"rules,omitzero"`
			}
			if json.Unmarshal(StripJSONC(data), &top) == nil {
				for _, id := range top.Rules.Disable {
					// Ancestor disables are unioned raw; normalize to the
					// uppercase form DisabledSet compares against.
					if id = strings.ToUpper(strings.TrimSpace(id)); id != "" {
						merged.Disable = append(merged.Disable, id)
					}
				}

				merged.ExternalAPIStructPrefixes = append(
					merged.ExternalAPIStructPrefixes,
					top.Rules.ExternalAPIStructPrefixes...,
				)
			}
		}

		parent := filepath.Dir(cursor)
		if parent == cursor {
			break
		}

		cursor = parent
	}

	return merged, nil
}

// EffectiveRules merges the preset's rule defaults with this config's rules
// block, mirroring the CLI's merge order: preset disable lists apply as
// defaults and config disables are appended (union, never subtracted);
// severity overrides merge per rule ID with config winning. Returns the
// config unchanged when there is no preset.
func (p ProjectConfig) EffectiveRules() RulesConfig {
	effective := p.Rules

	def, ok := PresetDefinitions[p.Preset]
	if !ok {
		return effective
	}

	effective.Disable = append(append([]string{}, def.Rules.Disable...), effective.Disable...)

	switch {
	case len(def.Rules.SeverityOverrides) == 0:
		// config overrides only — keep as-is
	case len(effective.SeverityOverrides) == 0:
		effective.SeverityOverrides = def.Rules.SeverityOverrides
	default:
		merged := make(
			map[string]string,
			len(def.Rules.SeverityOverrides)+len(effective.SeverityOverrides),
		)
		maps.Copy(merged, def.Rules.SeverityOverrides)
		maps.Copy(merged, effective.SeverityOverrides)

		effective.SeverityOverrides = merged
	}

	return effective
}

// ApplySeverityOverrides rewrites finding severities according to a
// rules.severity-overrides map (preset defaults merged with explicit config).
// Runs post-detection, pre-filter so triage and host-side gating observe the
// overridden severity. Rule-ID lookup is case-insensitive. An override whose
// value parses to the finding's current severity leaves the finding
// untouched; unknown severity values fall back to info, matching the CLI.
func ApplySeverityOverrides(
	findings []finding.Finding,
	overrides map[string]string,
) []finding.Finding {
	if len(overrides) == 0 {
		return findings
	}

	normalized := make(map[string]string, len(overrides))
	for id, sev := range overrides {
		normalized[strings.ToUpper(strings.TrimSpace(id))] = sev
	}

	result := make([]finding.Finding, len(findings))
	for i, f := range findings {
		sev, ok := normalized[string(f.Rule)]
		if ok {
			parsed := parseOverrideSeverity(sev)
			if parsed != f.Severity {
				f.Severity = parsed
				if f.Message != "" {
					f.Message += " [severity overridden: " + sev + "]"
				}
			}
		}
		result[i] = f
	}

	return result
}

// parseOverrideSeverity maps an override value to a Severity. Mirrors the
// CLI's parseSeverity: unknown values fall back to info rather than dropping
// the override silently.
func parseOverrideSeverity(s string) finding.Severity {
	switch strings.ToLower(s) {
	case "critical":
		return finding.SeverityCritical
	case "error":
		return finding.SeverityError
	case "warning":
		return finding.SeverityWarning
	case "info":
		return finding.SeverityInfo
	default:
		return finding.SeverityInfo
	}
}

// FilterDisabledFindings drops findings whose rule ID is in the disabled set
// (from "rules": {"disable"} and preset defaults). Disabled findings are
// dropped entirely — they do not reach the host's aggregation.
func FilterDisabledFindings(
	findings []finding.Finding,
	disabled map[string]bool,
) []finding.Finding {
	if len(disabled) == 0 {
		return findings
	}

	result := make([]finding.Finding, 0, len(findings))
	for _, f := range findings {
		if !disabled[string(f.Rule)] {
			result = append(result, f)
		}
	}

	return result
}
