package analyzer

import (
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// The violation classes of a scorecard waiver's dates. They extend the
// policy package's Kind vocabulary: those classes key a rule, these key a
// module and sit in "scorecard.waivers[<key>]".
const (
	// KindScorecardWaiverDateInvalid: reviewed or until is not a date, or
	// reviewed lies after until.
	KindScorecardWaiverDateInvalid policy.Kind = "scorecard-waiver-date-invalid"
	// KindScorecardWaiverUntilWithoutReviewed: an until date without the
	// reviewed date the expiry was agreed on.
	KindScorecardWaiverUntilWithoutReviewed policy.Kind = "scorecard-waiver-until-without-reviewed"
	// KindScorecardWaiverExpired: the until date lies before today.
	KindScorecardWaiverExpired policy.Kind = "scorecard-waiver-expired"
)

// waiverDateFormat is the layout of the reviewed and until dates.
const waiverDateFormat = "2006-01-02"

// ScorecardWaiverViolation is one owner-policy violation of a scorecard
// waiver. Kind, Key and Where let a census tally without parsing the
// message; Err carries the full message with the way out, exactly as the
// policy check reports it.
type ScorecardWaiverViolation struct {
	// Kind names the violation class.
	Kind policy.Kind
	// Key is the waived module key the violation is about.
	Key string
	// Where names the config location, "scorecard.waivers[<key>]".
	Where string
	// Err is the violation as the error the policy check reports.
	Err error
}

// scorecardWaiverPolicyError is the cause of every date fault of a
// scorecard waiver: errors.Is matches ErrPolicy (the fault is an
// owner-policy violation) and ErrScorecardWaiver (it is a waiver fault),
// the way the policy package's lockedRuleError matches Err and ErrLocked.
type scorecardWaiverPolicyError struct{}

func (scorecardWaiverPolicyError) Error() string { return "owner policy: scorecard waiver" }

func (scorecardWaiverPolicyError) Is(target error) bool {
	return target == ErrPolicy || target == ErrScorecardWaiver
}

// ScorecardWaiverViolationsAt lists every owner-policy violation of the
// config's scorecard waivers at now, in config order and at most one per
// waiver: an invalid date, an until date without a reviewed date, or an
// expired waiver. Nil when every waiver holds.
func (p ProjectConfig) ScorecardWaiverViolationsAt(now time.Time) []ScorecardWaiverViolation {
	var out []ScorecardWaiverViolation
	for _, w := range p.Scorecard.Waivers {
		kind, err := waiverDateFaultAt(w, now)
		if err == nil {
			continue
		}
		out = append(out, ScorecardWaiverViolation{
			Kind:  kind,
			Key:   w.Key,
			Where: "scorecard.waivers[" + w.Key + "]",
			Err:   err,
		})
	}

	return out
}

// ValidateScorecardWaiversAt is ValidateScorecardWaivers plus the clock: a
// waiver whose until date lies before the date of now fails with
// waiver_expired. It is the strict check a gate runs on a waiver list. The
// config readers and the scorecard validate without the clock, because an
// expired waiver is well-formed: the policy check reports it
// (ProjectConfig.CheckPolicyAt) and the scorecard lists it as expired.
func ValidateScorecardWaiversAt(waivers []ScorecardWaiver, now time.Time) error {
	if err := ValidateScorecardWaivers(waivers); err != nil {
		return err
	}

	for _, w := range waivers {
		if _, err := waiverDateFaultAt(w, now); err != nil {
			return err
		}
	}

	return nil
}

// ExpiredAt reports whether the waiver has stopped counting at now: its
// until date lies before the date of now. A waiver without an until date
// never expires, and an until date equal to the date of now still holds
// (it stops counting the day after). An unparsable until date is not
// expiry but a waiver_date_invalid fault, see ValidateScorecardWaivers.
func (w ScorecardWaiver) ExpiredAt(now time.Time) bool {
	until, ok := parseWaiverDate(w.Until)

	return ok && !until.IsZero() && until.Before(waiverToday(now))
}

// waiverDateFaultAt returns the class and the error of the first fault the
// dates of w have at now, or a zero class and nil when the waiver holds.
// The clock-free faults come first: an expired waiver must be well-formed.
func waiverDateFaultAt(w ScorecardWaiver, now time.Time) (policy.Kind, error) {
	kind, err := waiverDateFault(w)
	if err != nil {
		return kind, err
	}
	if !w.ExpiredAt(now) {
		return "", nil
	}

	return KindScorecardWaiverExpired, waiverExpiredFault(w)
}

// waiverDateFault returns the class and the error of the first clock-free
// fault of the dates of w, or a zero class and nil when the dates hold: a
// reviewed or until value that is not a date, an until date without a
// reviewed date, or a reviewed date after until.
func waiverDateFault(w ScorecardWaiver) (policy.Kind, error) {
	reviewed, ok := parseWaiverDate(w.Reviewed)
	if !ok {
		return KindScorecardWaiverDateInvalid,
			waiverDateInvalidFault(w, "reviewed", "is not a date (want YYYY-MM-DD)")
	}

	until, ok := parseWaiverDate(w.Until)
	if !ok {
		return KindScorecardWaiverDateInvalid,
			waiverDateInvalidFault(w, "until", "is not a date (want YYYY-MM-DD)")
	}

	switch {
	case !until.IsZero() && reviewed.IsZero():
		return KindScorecardWaiverUntilWithoutReviewed, waiverUntilWithoutReviewedFault(w)
	case !until.IsZero() && reviewed.After(until):
		return KindScorecardWaiverDateInvalid, waiverDateInvalidFault(w, "reviewed",
			"is after until "+w.Until+" (a waiver cannot be confirmed after it stopped counting)")
	}

	return "", nil
}

// waiverDateInvalidFault is the violation of a malformed or contradictory
// date. field names the config key and what completes the sentence about
// its value, which the message quotes.
func waiverDateInvalidFault(w ScorecardWaiver, field, what string) error {
	value := w.Reviewed
	if field == "until" {
		value = w.Until
	}

	return errorfamily.WrapRejectionf(
		scorecardWaiverPolicyError{},
		"cqrs_lint.waiver_date_invalid",
		"scorecard.waivers[%s]: %s %q %s",
		w.Key,
		field,
		value,
		what,
	)
}

// waiverUntilWithoutReviewedFault is the violation of an until date without
// the reviewed date the expiry was agreed on.
func waiverUntilWithoutReviewedFault(w ScorecardWaiver) error {
	return errorfamily.WrapRejectionf(
		scorecardWaiverPolicyError{},
		"cqrs_lint.waiver_until_without_reviewed",
		"scorecard.waivers[%s]: until %q needs reviewed, the date the waiver was last confirmed (YYYY-MM-DD)",
		w.Key,
		w.Until,
	)
}

// waiverExpiredFault is the violation of a waiver past its until date. A
// recorded trigger is named, because it was the condition meant to
// re-litigate the waiver; a trigger-less waiver omits the parenthetical.
func waiverExpiredFault(w ScorecardWaiver) error {
	if w.Trigger == "" {
		return errorfamily.WrapRejectionf(
			scorecardWaiverPolicyError{},
			"cqrs_lint.waiver_expired",
			"scorecard.waivers[%s]: waiver expired on %s; renew it with a new reviewed date or remove it",
			w.Key,
			w.Until,
		)
	}

	return errorfamily.WrapRejectionf(
		scorecardWaiverPolicyError{},
		"cqrs_lint.waiver_expired",
		"scorecard.waivers[%s]: waiver expired on %s (trigger: %s); renew it with a new reviewed date or remove it",
		w.Key,
		w.Until,
		w.Trigger,
	)
}

// parseWaiverDate parses an optional waiver date (YYYY-MM-DD). An absent
// value parses as the zero time with ok true; a malformed one returns
// ok false.
func parseWaiverDate(value string) (day time.Time, ok bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, true
	}

	day, err := time.Parse(waiverDateFormat, value)

	return day, err == nil
}

// waiverToday is the calendar date of now at midnight UTC, the day an until
// date is compared with. The date is read in the clock's own location, the
// way the policy package reads owner-waiver expiries.
func waiverToday(now time.Time) time.Time {
	year, month, day := now.Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
