// Package policy holds the owner policy of ADR-0170: the locked rule set and
// the refused reason classes. It depends on nothing, so the config loader,
// the CLI and the embedded path share one check.
package policy

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Err prefixes every owner-policy violation (ADR-0170). Dynamic detail
// (the rule, the refused reason class, the fix) wraps this sentinel.
var Err error = errorfamily.NewRejection("cqrs_lint.policy_violation", "owner policy")

// plainText renders a policy sentinel without its error-family prefix.
func plainText(err error) string {
	e, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		return err.Error()
	}

	return e.Message()
}

// ErrLocked is wrapped when a locked rule is disabled without an owner
// waiver, waived without a reason, or demoted to info.
var ErrLocked error = errorfamily.NewRejection("cqrs_lint.policy_locked", "locked rule")

// ErrRefused is wrapped when a disable or waiver reason cites a reason
// class the owner refused.
var ErrRefused error = errorfamily.NewRejection("cqrs_lint.policy_refused", "refused reason")

// Settings is the "policy" subset of .cqrs-lint.json. It carries the
// owner's recorded exceptions to the owner policy (ADR-0170); the policy
// itself is not configurable.
//
// Example:
//
//	{"policy": {"owner-waivers": [
//	  {"rule": "S003", "reason": "signed journal lands with the audit module (ROADMAP row 42)",
//	   "until": "2027-03-01"}]}}
type Settings struct {
	// OwnerWaivers records, per locked rule, that the owner accepted a
	// fallback from the default. A waiver names a locked rule, carries the
	// accepted reason, and may carry an expiry date.
	OwnerWaivers []Waiver `json:"owner-waivers,omitempty"`
}

// Waiver is one accepted fallback from the owner policy.
//
// The waiver is the claim that the OWNER accepted the fallback, not the
// session that wrote the config. A reason the owner refused on sight is not
// made acceptable by repeating it here.
type Waiver struct {
	// Rule is the locked rule ID the waiver covers (e.g. "S003").
	Rule string `json:"rule"`
	// Reason states what makes the rule's concern inapplicable or deferred,
	// in terms the owner accepted.
	Reason string `json:"reason"`
	// Until is the last day the waiver holds, as YYYY-MM-DD. Optional; an
	// expired waiver is a policy violation, so the fallback gets re-litigated.
	Until string `json:"until,omitempty"`
}

// lockedRule is one rule a project config cannot disable without an owner
// waiver. The ruling names why the rule is locked.
type lockedRule struct {
	name   string
	ruling string
}

// lockedRules is the locked rule set of ADR-0170 (2026-11-28 owner rulings).
// Unexported on purpose: the policy is not a config knob. The table is the
// single source of truth for CheckPolicy and the tests that pin it.
//
//nolint:gochecknoglobals // read-only policy table
var lockedRules = map[string]lockedRule{
	// F003 no-otel-tracing: "otel probably too" is PROVISIONAL (ADR-0170 D6);
	// tracing is expected in every process until the owner rules otherwise.
	"F003": {"no-otel-tracing", "OTel tracing is expected in every process"},
	// F004 no-prometheus-metrics: "OTel and Prometheus everywhere".
	"F004": {"no-prometheus-metrics", "Prometheus metrics are expected in every process"},
	// F005 no-schema-upcasters: "schema v1 setups get overwritten and upcasters forgotten".
	"F005": {"no-schema-upcasters", "schema declarations and upcasters exist from day one"},
	// F007 no-idempotency-middleware: "durable at-least-once dispatch with idempotency is the default".
	"F007": {"no-idempotency-middleware", "command idempotency is mandatory under at-least-once dispatch"},
	// F032 no-catalog-import: "catalog docs everywhere".
	"F032": {"no-catalog-import", "catalog docs are generated for every domain"},
	// S002 missing-encryption-for-sensitive-payloads: "sign anyway"; "encrypt all journals".
	"S002": {"missing-encryption-for-sensitive-payloads", "every journal is encrypted"},
	// S003 missing-event-signing: "localhost and single-user are not arguments; sign anyway".
	"S003": {"missing-event-signing", "every journal is signed"},
	// S006 financial-data-without-encryption: "encrypt all journals".
	"S006": {"financial-data-without-encryption", "financial payloads are encrypted"},
	// D013 missing-schema-version: "schema v1 setups get overwritten".
	"D013": {"missing-schema-version", "every event is stamped with its schema version"},
	// E021 emitted-without-schema-declaration: "schema declarations everywhere".
	"E021": {"emitted-without-schema-declaration", "every emitted event type is declared"},
}

// Now is the clock the policy checks read waiver expiries from; tests swap it.
var Now = time.Now //nolint:gochecknoglobals // injectable seam, swapped by tests

// IsLocked reports whether id names a rule the owner policy locks. Rule
// IDs are matched case-insensitively after trimming, like the rest of the
// config loader.
func IsLocked(id string) bool {
	_, ok := lockedRules[normalizeRuleID(id)]
	return ok
}

// LockedIDs returns the locked rule IDs, sorted.
func LockedIDs() []string {
	return slices.Sorted(maps.Keys(lockedRules))
}

// Check validates one project configuration against the owner policy
// (ADR-0170) and returns the first violation, or nil when the config is
// clean. Violations returns every violation with its class and rule.
func Check(
	disabled []string,
	reasons map[string]string,
	overrides map[string]string,
	waivers []Waiver,
	waivedReasons []string,
) error {
	if v := Violations(disabled, reasons, overrides, waivers, waivedReasons); len(v) > 0 {
		return v[0]
	}

	return nil
}

// normalizeRuleID trims and uppercases a rule ID for lookups.
func normalizeRuleID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}
