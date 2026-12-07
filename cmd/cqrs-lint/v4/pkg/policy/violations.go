package policy

import (
	"slices"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

type lockedRuleError struct{}

func (lockedRuleError) Error() string { return plainText(Err) + ": " + plainText(ErrLocked) }

func (lockedRuleError) Is(target error) bool { return target == Err || target == ErrLocked }

// Kind names the class of an owner-policy violation, so a census or a report
// can tally without parsing the message.
type Kind string

// The violation classes, in the order the checks run.
const (
	// KindWaiverNotLocked: an owner waiver names a rule that is not locked.
	KindWaiverNotLocked Kind = "waiver-not-locked"
	// KindWaiverDuplicate: two owner waivers name the same rule.
	KindWaiverDuplicate Kind = "waiver-duplicate"
	// KindWaiverNoReason: an owner waiver carries no reason.
	KindWaiverNoReason Kind = "waiver-no-reason"
	// KindWaiverBadUntil: an owner waiver's until is not a date.
	KindWaiverBadUntil Kind = "waiver-bad-until"
	// KindWaiverExpired: an owner waiver's until lies in the past.
	KindWaiverExpired Kind = "waiver-expired"
	// KindRefusedReason: a recorded reason cites a class the owner refused.
	KindRefusedReason Kind = "refused-reason"
	// KindLockedDisable: a locked rule is disabled without a live owner waiver.
	KindLockedDisable Kind = "locked-disable"
	// KindWaivedNoReason: a locked rule is disabled under a waiver, but
	// rules.disable-reasons has no entry for it.
	KindWaivedNoReason Kind = "waived-without-disable-reason"
	// KindLockedDemotion: a locked rule is demoted to info.
	KindLockedDemotion Kind = "locked-demotion"
)

// Violation is one owner-policy violation. Error carries the full message
// with the way out, exactly as Check reports it; the other fields let a
// census tally and group without parsing that message.
type Violation struct {
	// Kind names the violation class.
	Kind Kind
	// Rule is the normalized rule ID, or "" when the violation is not about one rule.
	Rule string
	// Where names the config location the violation sits in, for example
	// "owner-waiver for S003", "disable-reasons for S003", "scorecard waiver",
	// "rules.disable" or "rules.severity-overrides".
	Where string
	// Reason is the offending reason text, when one was recorded.
	Reason string
	// Class is the refused reason class for KindRefusedReason, else "".
	Class string

	err error
}

// Error returns the full message of the violation.
func (v Violation) Error() string { return v.err.Error() }

// Unwrap exposes the sentinels (Err, ErrLocked, ErrRefused) to errors.Is.
func (v Violation) Unwrap() error { return v.err }

// Violations validates one project configuration against the owner policy
// (ADR-0170) and returns every violation, in check order:
//
//   - the owner waivers, in file order: not locked, duplicate, no reason,
//     refused reason, malformed or expired until;
//   - every recorded reason that cites a refused reason class: disable
//     reasons by rule ID first, then scorecard waivers in order;
//   - every locked rule that is disabled without a live owner waiver or
//     without a recorded reason, in disable-list order;
//   - every locked rule demoted to info, by rule ID.
//
// The arguments are the ones Check takes. Nil means the config is clean.
func Violations(
	disabled []string,
	reasons map[string]string,
	overrides map[string]string,
	waivers []Waiver,
	waivedReasons []string,
) []Violation {
	var out []Violation

	live := liveWaivers(waivers, &out)
	out = append(out, refusedReasons(reasons, waivedReasons)...)
	out = append(out, lockedDisables(disabled, reasons, live)...)

	return append(out, lockedDemotions(overrides)...)
}

// liveWaivers validates the owner waivers, appends every bad one to out, and
// returns the valid, unexpired ones keyed by rule ID.
func liveWaivers(waivers []Waiver, out *[]Violation) map[string]Waiver {
	live := make(map[string]Waiver, len(waivers))
	for _, w := range waivers {
		id := normalizeRuleID(w.Rule)
		reason := strings.TrimSpace(w.Reason)

		var bad *Violation
		switch {
		case !IsLocked(id):
			bad = waiverNotLocked(w)
		case hasWaiver(live, id):
			bad = waiverDuplicate(id)
		case reason == "":
			bad = waiverNoReason(id)
		default:
			bad = waiverReasonFault(id, w)
		}
		if bad != nil {
			*out = append(*out, *bad)
			continue
		}

		live[id] = w
	}

	return live
}

// hasWaiver reports whether live already holds a waiver for id.
func hasWaiver(live map[string]Waiver, id string) bool {
	_, ok := live[id]
	return ok
}

// waiverReasonFault returns the violation a waiver's reason or expiry
// incurs, or nil when the waiver holds.
func waiverReasonFault(id string, w Waiver) *Violation {
	reason := strings.TrimSpace(w.Reason)
	if class, detail, refused := refusedReason(reason); refused {
		return refusedFault(id, "owner-waiver for "+id, reason, class, detail)
	}

	kind, err := waiverExpiry(id, w.Until)
	if err == nil {
		return nil
	}

	return &Violation{Kind: kind, Rule: id, Where: "owner-waiver for " + id, err: err}
}

// waiverNotLocked is the violation of a waiver for a rule that is not locked.
func waiverNotLocked(w Waiver) *Violation {
	return &Violation{
		Kind:  KindWaiverNotLocked,
		Rule:  normalizeRuleID(w.Rule),
		Where: "policy.owner-waivers",
		err: errorfamily.WrapRejectionf(
			Err,
			"cqrs_lint.policy_waiver_not_locked",
			"owner-waiver for %q does nothing: the rule is not locked (locked: %s). Remove the waiver",
			w.Rule,
			strings.Join(LockedIDs(), ", "),
		),
	}
}

// waiverDuplicate is the violation of a second waiver for the same rule.
func waiverDuplicate(id string) *Violation {
	return &Violation{
		Kind:  KindWaiverDuplicate,
		Rule:  id,
		Where: "owner-waiver for " + id,
		err: errorfamily.WrapRejectionf(
			Err,
			"cqrs_lint.policy_waiver_duplicate",
			"duplicate owner-waiver for %s",
			id,
		),
	}
}

// waiverNoReason is the violation of a waiver without a reason.
func waiverNoReason(id string) *Violation {
	return &Violation{
		Kind:  KindWaiverNoReason,
		Rule:  id,
		Where: "owner-waiver for " + id,
		err: errorfamily.WrapRejectionf(
			lockedRuleError{},
			"cqrs_lint.policy_waiver_no_reason",
			"%s: owner-waiver needs a reason",
			id,
		),
	}
}

// waiverExpiry rejects a malformed or past expiry date. The kind is empty
// when the waiver holds.
func waiverExpiry(id, until string) (Kind, error) {
	if strings.TrimSpace(until) == "" {
		return "", nil
	}

	day, err := time.Parse("2006-01-02", strings.TrimSpace(until))
	if err != nil {
		return KindWaiverBadUntil, errorfamily.WrapRejectionf(
			lockedRuleError{},
			"cqrs_lint.policy_waiver_bad_until",
			"%s: owner-waiver until %q is not a date (want YYYY-MM-DD)",
			id, until,
		)
	}

	today := time.Date(Now().Year(), Now().Month(), Now().Day(), 0, 0, 0, 0, time.UTC)
	if day.Before(today) {
		return KindWaiverExpired, errorfamily.WrapRejectionf(
			lockedRuleError{},
			"cqrs_lint.policy_waiver_expired",
			"%s: owner-waiver expired on %s. Re-litigate the fallback: enable the rule, or record a new waiver with a reason the owner accepted",
			id,
			until,
		)
	}

	return "", nil
}

// lockedDisables returns every locked rule that is disabled without a live
// waiver or without a recorded reason.
func lockedDisables(
	disabled []string,
	reasons map[string]string,
	waivers map[string]Waiver,
) []Violation {
	var out []Violation

	seen := make(map[string]bool, len(disabled))
	for _, raw := range disabled {
		id := normalizeRuleID(raw)
		lr, locked := lockedRules[id]
		if !locked || seen[id] {
			continue
		}
		seen[id] = true

		if _, waived := waivers[id]; !waived {
			out = append(out, *lockedDisableFault(id, lr))
			continue
		}

		if strings.TrimSpace(reasonFor(reasons, id)) == "" {
			out = append(out, *waivedNoReasonFault(id))
		}
	}

	return out
}

// lockedDisableFault is the violation of a locked rule disabled without a
// waiver.
func lockedDisableFault(id string, lr lockedRule) *Violation {
	return &Violation{
		Kind:  KindLockedDisable,
		Rule:  id,
		Where: "rules.disable",
		err: errorfamily.WrapRejectionf(
			lockedRuleError{},
			"cqrs_lint.policy_locked_disable",
			"%s (%s) is disabled: %s (ADR-0170). Remove it from rules.disable, or record an owner waiver: {\"policy\":{\"owner-waivers\":[{\"rule\":%q,\"reason\":\"...\",\"until\":\"YYYY-MM-DD\"}]}}",
			id,
			lr.name,
			lr.ruling,
			id,
		),
	}
}

// waivedNoReasonFault is the violation of a waived disable that has no
// entry in rules.disable-reasons.
func waivedNoReasonFault(id string) *Violation {
	return &Violation{
		Kind:  KindWaivedNoReason,
		Rule:  id,
		Where: "rules.disable-reasons",
		err: errorfamily.WrapRejectionf(
			lockedRuleError{},
			"cqrs_lint.policy_waived_no_reason",
			"%s is disabled under an owner waiver but rules.disable-reasons has no entry for it. Record the accepted reason there too",
			id,
		),
	}
}

// lockedDemotions returns every locked rule demoted to info, the severity a
// warning floor hides: that would be a disable by another name.
func lockedDemotions(overrides map[string]string) []Violation {
	ids := make([]string, 0, len(overrides))
	for id := range overrides {
		if IsLocked(id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)

	var out []Violation
	for _, id := range ids {
		if strings.EqualFold(strings.TrimSpace(overrides[id]), "info") {
			out = append(out, Violation{
				Kind:  KindLockedDemotion,
				Rule:  normalizeRuleID(id),
				Where: "rules.severity-overrides",
				err: errorfamily.WrapRejectionf(
					lockedRuleError{},
					"cqrs_lint.policy_locked_demotion",
					"%s is demoted to info by rules.severity-overrides: that is a disable by another name. Remove the override",
					normalizeRuleID(id),
				),
			})
		}
	}

	return out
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
