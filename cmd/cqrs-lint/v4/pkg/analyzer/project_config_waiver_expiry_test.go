package analyzer

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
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
// counts until the given date.
func expiringWaiver(until string) ScorecardWaiver {
	return ScorecardWaiver{
		Key:      "idempotency",
		Reason:   "single-process dispatch, no redelivery",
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
// policy check fails on an expired waiver with the same line, and that the
// result matches both the policy sentinel and the waiver sentinel.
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

	// The owner-policy violations are still reported beside it.
	cfg.Rules.Disable = []string{"F004"}
	if err := cfg.CheckPolicyAt(waiverTestNow()); !errors.Is(err, ErrLockedRule) ||
		!strings.Contains(err.Error(), "waiver expired on 2026-02-28") {
		t.Errorf("every violation must be reported, got %v", err)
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
	loaders := map[string]func(string) (ProjectConfig, bool, error){
		"LoadProjectConfigAt": func(dir string) (ProjectConfig, bool, error) {
			return LoadProjectConfigAt(dir, waiverTestNow())
		},
		"LoadProjectConfig": LoadProjectConfig,
	}
	for name, load := range loaders {
		_, found, err := load(dir)
		if !found || errorfamily.Code(err) != "cqrs_lint.config_policy_violation" {
			t.Errorf("%s = (found %t, %v), want a policy violation", name, found, err)
		}
	}
	if _, found, err := LoadProjectPolicyAt(dir, waiverTestNow()); !found ||
		errorfamily.Code(err) != "cqrs_lint.scorecard_policy_violation" {
		t.Errorf("LoadProjectPolicyAt = (found %t, %v), want a policy violation", found, err)
	}
	if _, found, err := LoadProjectPolicy(dir); !found || err == nil {
		t.Errorf("LoadProjectPolicy = (found %t, %v), want the expired waiver refused", found, err)
	}
}

// TestScorecardWaiverExpiry_JSONFields pins the additive wire shape: the
// reviewed and until keys carry the dates and are omitted when absent.
func TestScorecardWaiverExpiry_JSONFields(t *testing.T) {
	t.Parallel()

	dated, err := json.Marshal(expiringWaiver(waiverTestFuture))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"reviewed":"2026-01-15"`, `"until":"2026-12-31"`, `"key":"idempotency"`} {
		if !strings.Contains(string(dated), want) {
			t.Errorf("dated waiver = %s, want it to contain %s", dated, want)
		}
	}

	plain, err := json.Marshal(ScorecardWaiver{Key: "graph", Reason: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(plain); strings.Contains(got, "reviewed") || strings.Contains(got, "until") {
		t.Errorf("a waiver without dates must omit both keys, got %s", got)
	}

	var parsed ScorecardWaiver
	if err := json.Unmarshal(dated, &parsed); err != nil || parsed.Until != waiverTestFuture ||
		parsed.Reviewed != waiverTestReviewed {
		t.Errorf("round trip = %+v, %v", parsed, err)
	}
}

// TestScorecardWaiverExpiry_DateFaults pins the two clock-free violations
// and the three places they surface: validation, the policy check and the
// config read.
func TestScorecardWaiverExpiry_DateFaults(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		code   string
		kind   policy.Kind
		waiver ScorecardWaiver
		want   []string
	}{
		{
			name: "unparsable reviewed", code: "cqrs_lint.waiver_date_invalid",
			kind:   KindScorecardWaiverDateInvalid,
			waiver: ScorecardWaiver{Key: "graph", Reason: "r", Reviewed: "31.12.2026"},
			want:   []string{"scorecard.waivers[graph]", "reviewed", "31.12.2026"},
		},
		{
			name: "unparsable until", code: "cqrs_lint.waiver_date_invalid",
			kind:   KindScorecardWaiverDateInvalid,
			waiver: ScorecardWaiver{Key: "graph", Reason: "r", Reviewed: "2026-01-15", Until: "2026/03/01"},
			want:   []string{"scorecard.waivers[graph]", "until", "2026/03/01"},
		},
		{
			name: "until without reviewed", code: "cqrs_lint.waiver_until_without_reviewed",
			kind:   KindScorecardWaiverUntilWithoutReviewed,
			waiver: ScorecardWaiver{Key: "graph", Reason: "r", Until: waiverTestFuture},
			want:   []string{"scorecard.waivers[graph]", "reviewed"},
		},
		{
			name: "reviewed after until", code: "cqrs_lint.waiver_date_invalid",
			kind:   KindScorecardWaiverDateInvalid,
			waiver: ScorecardWaiver{Key: "graph", Reason: "r", Reviewed: "2026-05-01", Until: "2026-01-31"},
			want:   []string{"scorecard.waivers[graph]", "reviewed", "2026-05-01", "until", "2026-01-31"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertDateFault(t, tc.waiver, tc.code, tc.kind, tc.want)
		})
	}
}

// assertDateFault checks one clock-free date fault where it surfaces.
func assertDateFault(
	t *testing.T,
	waiver ScorecardWaiver,
	code string,
	kind policy.Kind,
	want []string,
) {
	t.Helper()

	err := ValidateScorecardWaivers([]ScorecardWaiver{waiver})
	assertConfigRejection(t, err, code, []error{ErrScorecardWaiver, ErrPolicy})
	assertContainsAll(t, err.Error(), want)

	violations := configWithWaiver(waiver).ScorecardWaiverViolationsAt(waiverTestNow())
	if len(violations) != 1 || violations[0].Kind != kind || violations[0].Key != "graph" {
		t.Fatalf("violations = %+v, want one %s of graph", violations, kind)
	}
	if err := configWithWaiver(waiver).CheckPolicyAt(waiverTestNow()); errorfamily.Code(err) != code {
		t.Errorf("CheckPolicyAt = %v, want code %s", err, code)
	}

	dir := t.TempDir()
	writeConfig(t, dir, fmt.Sprintf(`{"scorecard": {"waivers": [%s]}}`, waiverJSON(t, waiver)))
	_, _, err = ReadProjectConfig(dir)
	assertConfigRejection(t, err, "cqrs_lint.config_invalid_scorecard_waivers", []error{ErrScorecardWaiver})
}

// waiverJSON renders one waiver as the JSON object a config file carries.
func waiverJSON(t *testing.T, waiver ScorecardWaiver) string {
	t.Helper()

	data, err := json.Marshal(waiver)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// assertContainsAll asserts that s contains every want.
func assertContainsAll(t *testing.T, s string, want []string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("%q must contain %q", s, w)
		}
	}
}
