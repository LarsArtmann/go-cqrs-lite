package analyzer

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"strings"
)

// RulesConfig holds rule-specific configuration that detectors consult to
// suppress domain-specific false positives. Populated from the "rules" key in
// .cqrs-lint.json. Fields are intentionally narrow: each one targets a
// concrete false-positive pattern documented in consumer feedback.
//
// Zero value (the default when no config is present) disables every override,
// so detectors behave exactly as before — this is the contract
// BuildContextFromSource relies on for rule unit tests.
type RulesConfig struct {
	// Disable lists rule IDs to suppress project-wide. A disabled rule never
	// fires, so its findings neither appear in the output nor count toward the
	// health score. Use this for rules that are known false positives in the
	// project's architecture (e.g. P012/P013 when WAL is applied in a shared
	// storage package the linter cannot trace across files). For one-off
	// cases prefer inline //cqrs-lint:ignore(RULE) comments.
	//
	// Example:
	//
	//	{"rules": {"disable": ["P012", "P013"]}}
	Disable []string `json:"disable,omitempty"`

	// DisableReasons records WHY each rule in Disable is suppressed, keyed by
	// rule ID (same ID set as Disable; extra keys warn). Machine-readable
	// reasons survive refactors and tooling in a way JSONC comments next to
	// the entry cannot: `cqrs-lint doctor` renders them next to the disabled
	// rule, so six months later nobody has to archaeologize WHY a rule is
	// off. Reasons are optional — plain string entries in Disable stay valid.
	//
	// Example:
	//
	//	{"rules": {"disable": ["A009"],
	//	           "disable-reasons": {"A009": "stack presets are removed in v5; migration is ROADMAP-scale"}}}
	DisableReasons map[string]string `json:"disable-reasons,omitempty"`

	// ExternalAPIStructPrefixes lists struct-name prefixes whose JSON tags
	// mirror an external API (Discord, Stripe, GitHub, ...) and must NOT count
	// toward D002's mixed-casing check. Example: ["Discord", "Stripe"] marks
	// every struct whose name starts with "Discord" or "Stripe" as an external
	// mirror, so its snake_case tags no longer trigger "mixes camelCase and
	// snake_case" on files that also define camelCase consumer types.
	//
	// For one-off cases prefer the in-source marker
	//
	//	//cqrs-lint:external-api
	//
	// on the struct's doc comment; it suppresses the same rule without needing
	// config. Both mechanisms stack: a struct is excluded if either matches.
	ExternalAPIStructPrefixes []string `json:"external-api-struct-prefixes,omitempty"`

	// IgnoreFloatFields lists field names to exclude from C008 (float64-for-
	// money). Use for fields that are intentionally float64 — cost estimates,
	// performance metrics, observability counters — where the monetary name
	// pattern (amount, price, cost) matches but the value is not exact money.
	// Matching is case-insensitive.
	//
	// Example:
	//
	//	{"rules": {"c008-ignore-fields": ["CostEstimate", "PriceIndex"]}}
	IgnoreFloatFields []string `json:"c008-ignore-fields,omitempty"`

	// IgnoreStructs lists struct type names to exclude entirely from C008
	// (float64-for-money). All float64 fields in a matched struct are ignored,
	// regardless of their field name. Useful for DTOs and metrics structs
	// where multiple fields use monetary names but none represent actual
	// monetary values. Matching is case-insensitive.
	//
	// Example:
	//
	//	{"rules": {"c008-ignore-structs": ["PricingMetrics", "CostEstimate"]}}
	IgnoreStructs []string `json:"c008-ignore-structs,omitempty"`

	// SeverityOverrides rewrites a rule's catalog severity for this project,
	// e.g. {"V007": "error"} makes v5-removed-API findings block CI without
	// disabling anything. The "v5-ready" preset is sugar for exactly that
	// override. Precedence is fixed: catalog → preset override → parent
	// config → local config → domain bias (escalates further) → --min-severity
	// (filter only). An override that lowers severity is allowed — it is an
	// explicit project decision — but invalid severity names are dropped with
	// a warning (the rule keeps its catalog severity; nothing silently
	// demotes to info).
	//
	// Example:
	//
	//	{"rules": {"severity-overrides": {"V007": "error"}}}
	SeverityOverrides map[string]string `json:"severity-overrides,omitempty"`

	// DispatchSeam names the application's ONE dispatch entry, where every
	// command gets its tracing metadata, as a package-qualified name in one
	// of two shapes: "<import path>.<Function>" or "<import path>.<Type>.<Method>".
	// With it declared, B032 (command-without-tracing-metadata) stays silent
	// for a command.New whose value reaches that entry inside the same
	// function, directly or through a function of the run that reaches it
	// (at most two levels), and every command.New of a package where every
	// dispatch site reaches it; every other command.New is reported as
	// before. The doctor
	// lists the dispatch sites through the seam and those bypassing it. An
	// invalid value is dropped at load with a warning naming both shapes.
	// Optional; no default.
	//
	// Example:
	//
	//	{"rules": {"dispatch-seam": "github.com/larsartmann/crm/internal/app.System.Dispatch"}}
	DispatchSeam string `json:"dispatch-seam,omitempty"`
}

// DisabledSet returns the set of disabled rule IDs as a map for O(1) lookup.
// Returns nil when no rules are disabled.
func (rc *RulesConfig) DisabledSet() map[string]bool {
	if rc == nil || len(rc.Disable) == 0 {
		return nil
	}

	result := make(map[string]bool, len(rc.Disable))
	for _, r := range rc.Disable {
		result[r] = true
	}

	return result
}

// knownRulesConfigKeys is the set of valid keys under "rules" in
// .cqrs-lint.json. Any other key is a likely typo and is reported by Validate.
//
//nolint:gochecknoglobals // read-only lookup table
var knownRulesConfigKeys = map[string]bool{
	"disable":                      true,
	"disable-reasons":              true,
	"external-api-struct-prefixes": true,
	"c008-ignore-fields":           true,
	"c008-ignore-structs":          true,
	"severity-overrides":           true,
	"dispatch-seam":                true,
}

// knownSeverities is the closed set of severity names accepted in
// severity-overrides values. Mirrors finding.Severity + parseSeverity.
var knownSeverities = map[string]bool{ //nolint:gochecknoglobals // static lookup table
	"critical": true,
	"error":    true,
	"warning":  true,
	"info":     true,
}

// Validate checks the rules config for common misconfigurations and writes
// human-readable warnings to w. It also normalizes the config in place
// (trimming whitespace, dropping empty/duplicate prefixes).
//
// rawRulesJSON is the unparsed JSON of the "rules" object from the config file
// (may be nil/empty when no config file is present). When non-empty, unknown
// keys are flagged as likely typos so a misspelled field name doesn't silently
// disable an override.
//
// This closes the silent-failure gap noted in the round-2 self-critique (§d-6):
// a typo like "external-api-prefixes" (missing "struct") or
// "external-api-struct-prefixes": "Discord" (string instead of array) previously
// failed without any diagnostic.
func (rc *RulesConfig) Validate(w io.Writer, rawRulesJSON []byte) {
	if rc == nil {
		return
	}

	// Normalize disable list: trim, uppercase rule IDs, drop empties, deduplicate.
	seenDisable := make(map[string]bool)
	cleanedDisable := rc.Disable[:0]

	for _, r := range rc.Disable {
		id := strings.ToUpper(strings.TrimSpace(r))
		if id == "" || seenDisable[id] {
			continue
		}

		seenDisable[id] = true
		cleanedDisable = append(cleanedDisable, id)
	}

	rc.Disable = cleanedDisable

	// Normalize prefix list: trim, drop empties, deduplicate (order-preserving).
	seen := make(map[string]bool)
	cleaned := rc.ExternalAPIStructPrefixes[:0]

	for _, p := range rc.ExternalAPIStructPrefixes {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		cleaned = append(cleaned, trimmed)
	}

	rc.ExternalAPIStructPrefixes = cleaned

	// Normalize ignore-float-fields: trim, lowercase, drop empties, deduplicate.
	seenIgnore := make(map[string]bool)
	cleanedIgnore := rc.IgnoreFloatFields[:0]
	for _, f := range rc.IgnoreFloatFields {
		trimmed := strings.ToLower(strings.TrimSpace(f))
		if trimmed == "" || seenIgnore[trimmed] {
			continue
		}
		seenIgnore[trimmed] = true
		cleanedIgnore = append(cleanedIgnore, trimmed)
	}
	rc.IgnoreFloatFields = cleanedIgnore

	// Normalize ignore-structs: trim, lowercase, drop empties, deduplicate.
	seenStructs := make(map[string]bool)
	cleanedStructs := rc.IgnoreStructs[:0]
	for _, s := range rc.IgnoreStructs {
		trimmed := strings.ToLower(strings.TrimSpace(s))
		if trimmed == "" || seenStructs[trimmed] {
			continue
		}
		seenStructs[trimmed] = true
		cleanedStructs = append(cleanedStructs, trimmed)
	}
	rc.IgnoreStructs = cleanedStructs

	// Normalize severity-overrides: uppercase rule IDs, lowercase severities,
	// drop empties. Invalid severity names are dropped WITH a warning — an
	// unknown value must not fall through to parseSeverity's info default,
	// which would silently demote the rule instead of raising it.
	if rc.SeverityOverrides != nil {
		cleanedOverrides := make(map[string]string, len(rc.SeverityOverrides))
		for id, sev := range rc.SeverityOverrides {
			id = strings.ToUpper(strings.TrimSpace(id))
			sev = strings.ToLower(strings.TrimSpace(sev))
			if id == "" || sev == "" {
				continue
			}
			if !knownSeverities[sev] {
				_, _ = fmt.Fprintf(
					w,
					"warning: invalid severity %q in severity-overrides for rule %q "+
						"(known: critical, error, warning, info) — override dropped, rule keeps its catalog severity\n",
					sev, id,
				)
				continue
			}
			cleanedOverrides[id] = sev
		}
		rc.SeverityOverrides = cleanedOverrides
	}

	// Validate rules.dispatch-seam: an invalid value is dropped WITH a
	// warning (the invalid-severity class above), so the lint never skips
	// B032 on a name that cannot resolve.
	rc.normalizeDispatchSeam(w)

	// Normalize disable-reasons: uppercase rule IDs, trim reasons, drop
	// empties, and warn when a reason references a rule that is NOT disabled
	// (a typo'd ID would otherwise silently never render in doctor output).
	if rc.DisableReasons != nil {
		disabled := rc.DisabledSet()
		cleanedReasons := make(map[string]string, len(rc.DisableReasons))

		for id, reason := range rc.DisableReasons {
			id = strings.ToUpper(strings.TrimSpace(id))
			reason = strings.TrimSpace(reason)
			if id == "" || reason == "" {
				continue
			}
			if !disabled[id] {
				_, _ = fmt.Fprintf(
					w,
					"warning: disable-reasons has an entry for %q but that rule is not in disable — reason dropped (typo?)\n",
					id,
				)
				continue
			}
			cleanedReasons[id] = reason
		}

		rc.DisableReasons = cleanedReasons
	}

	// Check for unknown keys in the raw JSON (catches typos).
	if len(rawRulesJSON) > 0 {
		var raw map[string]any
		if err := json.Unmarshal(rawRulesJSON, &raw); err == nil {
			for key := range raw {
				if !knownRulesConfigKeys[key] {
					_, _ = fmt.Fprintf(
						w,
						"warning: unknown rules config key %q (known: disable, disable-reasons, external-api-struct-prefixes, c008-ignore-fields, c008-ignore-structs, severity-overrides, dispatch-seam)\n",
						key,
					)
				}
			}
		}
	}
}
