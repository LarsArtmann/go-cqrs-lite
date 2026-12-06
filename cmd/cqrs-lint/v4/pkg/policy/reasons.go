package policy

import (
	"regexp"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"
)

type refusedReasonFault struct{}

func (refusedReasonFault) Error() string {
	return plainText(Err) + ": " + plainText(ErrRefused)
}

func (refusedReasonFault) Is(target error) bool {
	return target == Err || target == ErrRefused
}

// refusedReasonClass is one argument the owner refused as a reason to fall
// back from a default (ADR-0170, rulings of 2026-11-28). A reason that cites
// it is rejected wherever a reason is recorded: rules.disable-reasons,
// scorecard.waivers[].reason and policy.owner-waivers[].reason.
type refusedReasonClass struct {
	// class is the short name shown in the error.
	class string
	// detail is the ruling, in the owner's terms.
	detail string
	// pattern matches the phrases that cite the class.
	pattern *regexp.Regexp
}

// refusedReasonClasses is the refused-argument table. The patterns are
// phrases, not single words: "local", "single" or "sync" alone say nothing,
// and a reason must be able to mention them in another sense.
//
//nolint:gochecknoglobals // read-only policy table
var refusedReasonClasses = []refusedReasonClass{
	{
		class:   "locality",
		detail:  `"localhost" and "local-only" are not arguments against signing, encryption, tracing or idempotency`,
		pattern: regexp.MustCompile(`(?i)\blocalhost\b|\blocal[- ]only\b|\blocal (machine|journal)\b`),
	},
	{
		class:  "single-user",
		detail: `"single-user", "single-operator" and "single-process" are not arguments either`,
		pattern: regexp.MustCompile(
			`(?i)\bsingle[- ](users?|operators?|process(?:es)?)\b|\bone (user|operator)\b|\bonly one (user|operator)\b`,
		),
	},
	{
		class:   "full-disk-encryption",
		detail:  `no deployment has full-disk encryption; "protected by LUKS" is false`,
		pattern: regexp.MustCompile(`(?i)\bfull[- ]disk\b|\bluks\b|\bdisk[- ]level encryption\b|\bdisk encryption\b`),
	},
	{
		class:  "schema-v1",
		detail: `"everything is schema v1" setups get overwritten and the upcasters are forgotten`,
		pattern: regexp.MustCompile(
			`(?i)\bschema(?:[ _-]?version)?[ _-]?v?1\b|schemaversion\(1\)|\bevery(?:thing| event)? (?:is|are) (?:schema )?v1\b|\bonly (?:schema )?v1\b`,
		),
	},
	{
		class:  "synchronous-dispatch",
		detail: `"dispatch is synchronous, nothing is redelivered" is not a reason to skip idempotency or dedup`,
		pattern: regexp.MustCompile(
			`(?i)\bsync(?:hronous)? dispatch\b|\bdispatch(?:er)? is sync|\bsynchronous (?:cli|command)(?: path)?\b|\bno at-least-once\b|\bno (?:stream )?redelivery\b|\bnothing (?:is |gets |is ever )?redelivered\b|\bnever redelivered\b`,
		),
	},
}

// refusedReason reports whether reason cites a refused class, and which.
func refusedReason(reason string) (class, detail string, refused bool) {
	for _, c := range refusedReasonClasses {
		if c.pattern.MatchString(reason) {
			return c.class, c.detail, true
		}
	}

	return "", "", false
}

// RefusedReasonClasses lists the refused class names, in table order. Doctor
// output and docs render it so a session meets the list before writing one.
func RefusedReasonClasses() []string {
	names := make([]string, 0, len(refusedReasonClasses))
	for _, c := range refusedReasonClasses {
		names = append(names, c.class)
	}

	return names
}

// refusedReasons returns every recorded reason that cites a refused class:
// disable reasons by rule ID, then scorecard waivers in order.
func refusedReasons(reasons map[string]string, waivedReasons []string) []Violation {
	var out []Violation

	ids := make([]string, 0, len(reasons))
	for id := range reasons {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	for _, id := range ids {
		if class, detail, refused := refusedReason(reasons[id]); refused {
			rule := normalizeRuleID(id)
			out = append(out, *refusedFault(rule, "disable-reasons for "+rule, reasons[id], class, detail))
		}
	}

	for _, reason := range waivedReasons {
		if class, detail, refused := refusedReason(reason); refused {
			out = append(out, *refusedFault("", "scorecard waiver", reason, class, detail))
		}
	}

	return out
}

// refusedFault is the violation of a reason that cites a refused class.
// rule is the rule the reason belongs to, or "" for a scorecard waiver.
func refusedFault(rule, where, reason, class, detail string) *Violation {
	return &Violation{
		Kind:   KindRefusedReason,
		Rule:   rule,
		Where:  where,
		Reason: reason,
		Class:  class,
		err:    refusedReasonError(where, reason, class, detail),
	}
}

// refusedReasonError renders a refused reason with the way out.
func refusedReasonError(where, reason, class, detail string) error {
	return errorfamily.WrapRejectionf(
		refusedReasonFault{},
		"cqrs_lint.policy_refused_reason",
		"in %s: %q cites the refused class %q (%s). State what makes the rule inapplicable without that argument, or enable the rule",
		where,
		reason,
		class,
		detail,
	)
}
