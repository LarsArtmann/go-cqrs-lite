package analyzer

import (
	"errors"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// The dates the expiry tests judge waivers against. The clock is fixed at
// 2026-03-01, so 2026-02-28 is yesterday and 2026-03-01 is today.
const (
	waiverTestReviewed  = "2026-01-15"
	waiverTestYesterday = "2026-02-28"
	waiverTestToday     = "2026-03-01"
	waiverTestFuture    = "2026-12-31"
)

// waiverTestNow is the fixed clock of the expiry tests.
func waiverTestNow() time.Time {
	return time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
}

// expiringWaiver is one idempotency waiver, reviewed in January, that
// counts until the given date. Its reason cites no refused class, so the
// policy check judges the dates alone.
func expiringWaiver(until string) ScorecardWaiver {
	return ScorecardWaiver{
		Key:      "idempotency",
		Reason:   "the durable outbox assigns every command a unique delivery ID",
		Trigger:  "multi-instance replay requirement appears",
		Reviewed: waiverTestReviewed,
		Until:    until,
	}
}

// configWithWaiver wraps one waiver in a config.
func configWithWaiver(waiver ScorecardWaiver) ProjectConfig {
	return ProjectConfig{
		Scorecard: ScorecardSettings{Waivers: []ScorecardWaiver{waiver}},
	}
}

// requireNoWaiverViolation asserts that validation and the policy check
// accept the config's waivers at the fixed clock.
func requireNoWaiverViolation(t *testing.T, cfg ProjectConfig) {
	t.Helper()

	if err := ValidateScorecardWaiversAt(cfg.Scorecard.Waivers, waiverTestNow()); err != nil {
		t.Errorf("ValidateScorecardWaiversAt = %v, want nil", err)
	}
	if err := cfg.CheckPolicyAt(waiverTestNow()); err != nil {
		t.Errorf("CheckPolicyAt = %v, want nil", err)
	}
}

// assertSingleExpiredViolation asserts that violations is exactly one
// waiver_expired violation of the idempotency waiver.
func assertSingleExpiredViolation(t *testing.T, violations []ScorecardWaiverViolation) {
	t.Helper()

	if len(violations) != 1 {
		t.Fatalf("violations = %+v, want exactly one", violations)
	}
	v := violations[0]
	if v.Kind != KindScorecardWaiverExpired || v.Key != "idempotency" ||
		v.Where != "scorecard.waivers[idempotency]" {
		t.Errorf("violation = %+v, want the expired idempotency waiver", v)
	}
	if got := errorfamily.Code(v.Err); got != "cqrs_lint.waiver_expired" {
		t.Errorf("code = %q, want cqrs_lint.waiver_expired", got)
	}
}

// assertWaiverState checks one waiver against the fixed clock: ExpiredAt,
// the listed violations and, when it holds, validation and the policy check.
func assertWaiverState(t *testing.T, waiver ScorecardWaiver, expired bool) {
	t.Helper()

	cfg := configWithWaiver(waiver)
	if got := waiver.ExpiredAt(waiverTestNow()); got != expired {
		t.Errorf("ExpiredAt = %t, want %t", got, expired)
	}

	violations := cfg.ScorecardWaiverViolationsAt(waiverTestNow())
	if expired {
		assertSingleExpiredViolation(t, violations)

		return
	}
	if len(violations) != 0 {
		t.Fatalf("a holding waiver must have no violation, got %+v", violations)
	}
	requireNoWaiverViolation(t, cfg)
}

// TestScorecardWaiverExpiry_States pins the clock seam over the date states
// a waiver can be in at the fixed clock: a future until date waives, until
// yesterday is expired, until today still holds (it stops counting the day
// after), and a waiver without dates behaves as before.
func TestScorecardWaiverExpiry_States(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		until   string
		expired bool
	}{
		{name: "until in the future", until: waiverTestFuture, expired: false},
		{name: "until yesterday", until: waiverTestYesterday, expired: true},
		{name: "until today", until: waiverTestToday, expired: false},
		{name: "no dates", until: "", expired: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			waiver := expiringWaiver(tc.until)
			if tc.until == "" {
				waiver.Reviewed = ""
			}
			assertWaiverState(t, waiver, tc.expired)
		})
	}
}

// TestScorecardWaiverExpiry_ExpiredLineNamesKeyDateTrigger pins the
// waiver_expired message: it names the key, the date and the trigger with
// the way out. A trigger-less waiver drops the parenthetical instead of
// inventing a trigger. The clock-free validation accepts the waiver: an
// expired waiver is well-formed, only the clock-aware checks report it.
func TestScorecardWaiverExpiry_ExpiredLineNamesKeyDateTrigger(t *testing.T) {
	t.Parallel()

	expired := expiringWaiver(waiverTestYesterday)
	want := "scorecard.waivers[idempotency]: waiver expired on 2026-02-28 " +
		"(trigger: multi-instance replay requirement appears); " +
		"renew it with a new reviewed date or remove it"

	violations := configWithWaiver(expired).ScorecardWaiverViolationsAt(waiverTestNow())
	assertSingleExpiredViolation(t, violations)
	if got := violations[0].Err.Error(); !strings.Contains(got, want) {
		t.Errorf("violation = %q, want it to contain %q", got, want)
	}

	err := ValidateScorecardWaiversAt([]ScorecardWaiver{expired}, waiverTestNow())
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("ValidateScorecardWaiversAt = %v, want the expired line", err)
	}
	if err := ValidateScorecardWaivers([]ScorecardWaiver{expired}); err != nil {
		t.Errorf("an expired waiver is well-formed, ValidateScorecardWaivers = %v", err)
	}

	bare := expired
	bare.Trigger = ""
	violations = configWithWaiver(bare).ScorecardWaiverViolationsAt(waiverTestNow())
	if len(violations) != 1 || !strings.Contains(violations[0].Err.Error(),
		"waiver expired on 2026-02-28; renew it with a new reviewed date or remove it") {
		t.Errorf("trigger-less expired line = %+v", violations)
	}
}

// TestScorecardWaiverExpiry_ExpiredIsHardInThePolicyCheck pins that the
// policy check fails on an expired waiver the way it fails on any policy
// violation that stands alone: the result is the violation itself, with
// its own code and family, and it matches both the policy sentinel and the
// waiver sentinel.
func TestScorecardWaiverExpiry_ExpiredIsHardInThePolicyCheck(t *testing.T) {
	t.Parallel()

	cfg := configWithWaiver(expiringWaiver(waiverTestYesterday))

	err := cfg.CheckPolicyAt(waiverTestNow())
	if err == nil || !strings.Contains(err.Error(), "waiver expired on 2026-02-28") {
		t.Fatalf("CheckPolicyAt = %v, want the expired line", err)
	}
	if !errors.Is(err, ErrPolicy) || !errors.Is(err, ErrScorecardWaiver) {
		t.Errorf("the violation must match ErrPolicy and ErrScorecardWaiver, got %v", err)
	}
	if got := errorfamily.Code(err); got != "cqrs_lint.waiver_expired" {
		t.Errorf("code = %q, want cqrs_lint.waiver_expired", got)
	}
	if got := errorfamily.Classify(err); got != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection", got)
	}
}

// TestScorecardWaiverExpiry_ExpiredIsJoinedBesideOtherViolations pins the
// shape CheckPolicy has always returned for several violations: one
// orchestration error under cqrs_lint.scorecard_policy_violations, with
// every violation still reachable through errors.Is.
func TestScorecardWaiverExpiry_ExpiredIsJoinedBesideOtherViolations(t *testing.T) {
	t.Parallel()

	cfg := configWithWaiver(expiringWaiver(waiverTestYesterday))
	cfg.Rules.Disable = []string{"F004"}

	err := cfg.CheckPolicyAt(waiverTestNow())
	if got := errorfamily.Code(err); got != "cqrs_lint.scorecard_policy_violations" {
		t.Errorf("code = %q, want the joined cqrs_lint.scorecard_policy_violations", got)
	}
	if got := errorfamily.Classify(err); got != errorfamily.Orchestration {
		t.Errorf("family = %v, want Orchestration", got)
	}
	if !errors.Is(err, ErrLockedRule) || !errors.Is(err, ErrScorecardWaiver) ||
		!strings.Contains(err.Error(), "waiver expired on 2026-02-28") {
		t.Errorf("every violation must stay reachable, got %v", err)
	}
}

// TestScorecardWaiverExpiry_Loaders pins the config-file surface: the
// reviewed and until keys parse, an expired waiver stays readable (so the
// policy command can list it) while the policy-checked loaders refuse it,
// and the existing loader names read the real clock.
func TestScorecardWaiverExpiry_Loaders(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeConfig(t, dir, `{"scorecard": {"waivers": [{"key": "idempotency", "reason": "r",
		"reviewed": "2026-01-15", "until": "2026-02-28"}]}}`)

	cfg, found, err := ReadProjectPolicyConfig(dir)
	if err != nil || !found || len(cfg.Scorecard.Waivers) != 1 {
		t.Fatalf("ReadProjectPolicyConfig = (found %t, %v), want one waiver", found, err)
	}
	waiver := cfg.Scorecard.Waivers[0]
	if waiver.Reviewed != waiverTestReviewed || waiver.Until != waiverTestYesterday {
		t.Errorf("dates must parse, got reviewed %q until %q", waiver.Reviewed, waiver.Until)
	}

	// 2026-02-28 lies in the past for every real clock too, so the
	// delegating names refuse the config the same way without a sleep.
	_, found, err = LoadProjectConfigAt(dir, waiverTestNow())
	assertPolicyRefusal(t, found, err, "cqrs_lint.config_policy_violation")
	_, found, err = LoadProjectConfig(dir)
	assertPolicyRefusal(t, found, err, "cqrs_lint.config_policy_violation")
	_, found, err = LoadProjectPolicyAt(dir, waiverTestNow())
	assertPolicyRefusal(t, found, err, "cqrs_lint.scorecard_policy_violation")
	_, found, err = LoadProjectPolicy(dir)
	assertPolicyRefusal(t, found, err, "cqrs_lint.scorecard_policy_violation")
}

// assertPolicyRefusal asserts that a loader found the config and refused it
// with the given error-family code.
func assertPolicyRefusal(t *testing.T, found bool, err error, code string) {
	t.Helper()

	if !found || errorfamily.Code(err) != code {
		t.Errorf("load = (found %t, %v), want found and code %s", found, err, code)
	}
}
