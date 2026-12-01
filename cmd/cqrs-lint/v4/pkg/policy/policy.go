// Package policy holds the owner policy of ADR-0170: the locked rule set and
// the refused reason classes. It depends on nothing, so the config loader,
// the CLI and the embedded path share one check.
package policy

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Err prefixes every owner-policy violation (ADR-0170). Dynamic detail
// (the rule, the refused reason class, the fix) wraps this sentinel.
var Err = errors.New("owner policy")

// ErrLocked is wrapped when a locked rule is disabled without an owner
// waiver, waived without a reason, or demoted to info.
var ErrLocked = errors.New("locked rule")

// ErrRefused is wrapped when a disable or waiver reason cites a reason
// class the owner refused.
var ErrRefused = errors.New("refused reason")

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

// Now is the clock CheckPolicy reads waiver expiries from; tests swap it.
//
//nolint:gochecknoglobals // injectable seam, swapped by tests
var Now = time.Now //nolint:gochecknoglobals // test seam

// IsLocked reports whether id names a rule the owner policy locks. Rule
// IDs are matched case-insensitively after trimming, like the rest of the
// config loader.
func IsLocked(id string) bool {
	_, ok := lockedRules[normalizeRuleID(id)]
	return ok
}

// LockedIDs returns the locked rule IDs, sorted.
func LockedIDs() []string {
	ids := make([]string, 0, len(lockedRules))
	for id := range lockedRules {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Check validates one project configuration against the owner policy
// (ADR-0170) and returns the first violation:
//
//   - a disable or waiver reason that cites a refused reason class;
//   - an owner waiver that names a rule that is not locked, repeats, lacks a
//     reason, cites a refused reason, or has expired;
//   - a locked rule that is disabled without a live owner waiver or without a
//     recorded reason, or demoted to info.
//
// disabled is the effective disable list (preset, ancestors and local config),
// reasons the disable reasons by rule ID, overrides the severity overrides.
// waivedReasons carries the reasons of scorecard waivers. IDs are matched
// case-insensitively, so the check works before and after normalization.
func Check(
	disabled []string,
	reasons map[string]string,
	overrides map[string]string,
	waivers []Waiver,
	waivedReasons []string,
) error {
	live, err := liveWaivers(waivers)
	if err != nil {
		return err
	}

	if err := checkReasons(reasons, waivedReasons); err != nil {
		return err
	}

	return checkLockedDisables(disabled, reasons, overrides, live)
}

// liveWaivers validates the owner waivers and returns them keyed by rule ID.
func liveWaivers(waivers []Waiver) (map[string]Waiver, error) {
	live := make(map[string]Waiver, len(waivers))
	for _, w := range waivers {
		id := normalizeRuleID(w.Rule)
		if !IsLocked(id) {
			return nil, fmt.Errorf(
				"%w: owner-waiver for %q does nothing: the rule is not locked (locked: %s). Remove the waiver",
				Err, w.Rule, strings.Join(LockedIDs(), ", "),
			)
		}

		if _, dup := live[id]; dup {
			return nil, fmt.Errorf("%w: duplicate owner-waiver for %s", Err, id)
		}

		if err := checkWaiverReason(id, w); err != nil {
			return nil, err
		}

		live[id] = w
	}

	return live, nil
}

// checkWaiverReason rejects an empty, refused or expired waiver.
func checkWaiverReason(id string, w Waiver) error {
	reason := strings.TrimSpace(w.Reason)
	if reason == "" {
		return fmt.Errorf("%w: %w %s: owner-waiver needs a reason", Err, ErrLocked, id)
	}

	if class, detail, refused := refusedReason(reason); refused {
		return refusedReasonError("owner-waiver for "+id, reason, class, detail)
	}

	return checkWaiverExpiry(id, w.Until)
}

// checkWaiverExpiry rejects a malformed or past expiry date.
func checkWaiverExpiry(id, until string) error {
	if strings.TrimSpace(until) == "" {
		return nil
	}

	day, err := time.Parse("2006-01-02", strings.TrimSpace(until))
	if err != nil {
		return fmt.Errorf(
			"%w: %w %s: owner-waiver until %q is not a date (want YYYY-MM-DD)",
			Err, ErrLocked, id, until,
		)
	}

	if day.Before(time.Date(Now().Year(), Now().Month(), Now().Day(), 0, 0, 0, 0, time.UTC)) {
		return fmt.Errorf(
			"%w: %w %s: owner-waiver expired on %s. Re-litigate the fallback: enable the rule, or record a new waiver with a reason the owner accepted",
			Err,
			ErrLocked,
			id,
			until,
		)
	}

	return nil
}

// checkReasons rejects a refused reason class wherever a reason is recorded.
func checkReasons(reasons map[string]string, waivedReasons []string) error {
	ids := make([]string, 0, len(reasons))
	for id := range reasons {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	for _, id := range ids {
		if class, detail, refused := refusedReason(reasons[id]); refused {
			return refusedReasonError("disable-reasons for "+normalizeRuleID(id), reasons[id], class, detail)
		}
	}

	for _, reason := range waivedReasons {
		if class, detail, refused := refusedReason(reason); refused {
			return refusedReasonError("scorecard waiver", reason, class, detail)
		}
	}

	return nil
}

// checkLockedDisables rejects a locked rule that is disabled without a live
// waiver or a recorded reason.
func checkLockedDisables(
	disabled []string,
	reasons map[string]string,
	overrides map[string]string,
	waivers map[string]Waiver,
) error {
	for _, raw := range disabled {
		id := normalizeRuleID(raw)
		lr, locked := lockedRules[id]
		if !locked {
			continue
		}

		if _, waived := waivers[id]; !waived {
			return fmt.Errorf(
				"%w: %w %s (%s) is disabled: %s (ADR-0170). Remove it from rules.disable, or record an owner waiver: {\"policy\":{\"owner-waivers\":[{\"rule\":%q,\"reason\":\"...\",\"until\":\"YYYY-MM-DD\"}]}}",
				Err,
				ErrLocked,
				id,
				lr.name,
				lr.ruling,
				id,
			)
		}

		if strings.TrimSpace(reasonFor(reasons, id)) == "" {
			return fmt.Errorf(
				"%w: %w %s is disabled under an owner waiver but rules.disable-reasons has no entry for it. Record the accepted reason there too",
				Err,
				ErrLocked,
				id,
			)
		}
	}

	return checkLockedDemotions(overrides)
}

// checkLockedDemotions rejects demoting a locked rule to info, the severity
// a warning floor hides: that would be a disable by another name.
func checkLockedDemotions(overrides map[string]string) error {
	ids := make([]string, 0, len(overrides))
	for id := range overrides {
		if IsLocked(id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)

	for _, id := range ids {
		if strings.EqualFold(strings.TrimSpace(overrides[id]), "info") {
			return fmt.Errorf(
				"%w: %w %s is demoted to info by rules.severity-overrides: that is a disable by another name. Remove the override",
				Err,
				ErrLocked,
				normalizeRuleID(id),
			)
		}
	}

	return nil
}

// refusedReasonError renders a refused reason with the way out.
func refusedReasonError(where, reason, class, detail string) error {
	return fmt.Errorf(
		"%w: %w in %s: %q cites the refused class %q (%s). State what makes the rule inapplicable without that argument, or enable the rule",
		Err,
		ErrRefused,
		where,
		reason,
		class,
		detail,
	)
}

// reasonFor looks a disable reason up by rule ID, case-insensitively.
func reasonFor(reasons map[string]string, id string) string {
	for key, reason := range reasons {
		if normalizeRuleID(key) == id {
			return reason
		}
	}

	return ""
}

// normalizeRuleID trims and uppercases a rule ID for lookups.
func normalizeRuleID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}
