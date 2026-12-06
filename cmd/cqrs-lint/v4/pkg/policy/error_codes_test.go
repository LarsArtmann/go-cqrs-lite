package policy

import (
	"errors"
	"fmt"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

type errorCodeConfig struct {
	disabled  []string
	reasons   map[string]string
	overrides map[string]string
	waivers   []Waiver
	waived    []string
}

type errorCodeCase struct {
	code      string
	kind      Kind
	sentinels []error
	cfg       errorCodeConfig
}

func errorCodeViolationCases() []errorCodeCase {
	return []errorCodeCase{
		{
			"cqrs_lint.policy_locked_disable", KindLockedDisable,
			[]error{ErrLocked},
			errorCodeConfig{disabled: []string{"F004"}},
		},
		{
			"cqrs_lint.policy_waiver_not_locked", KindWaiverNotLocked, nil,
			errorCodeConfig{waivers: []Waiver{{Rule: "P012", Reason: "not locked"}}},
		},
		{
			"cqrs_lint.policy_waiver_duplicate", KindWaiverDuplicate, nil,
			errorCodeConfig{waivers: []Waiver{{Rule: "F005", Reason: "first"}, {Rule: "f005", Reason: "second"}}},
		},
		{
			"cqrs_lint.policy_waiver_no_reason", KindWaiverNoReason,
			[]error{ErrLocked},
			errorCodeConfig{waivers: []Waiver{{Rule: "F005", Reason: "  "}}},
		},
		{
			"cqrs_lint.policy_waiver_bad_until", KindWaiverBadUntil,
			[]error{ErrLocked},
			errorCodeConfig{waivers: []Waiver{{Rule: "F005", Reason: "accepted", Until: "soon"}}},
		},
		{
			"cqrs_lint.policy_waiver_expired", KindWaiverExpired,
			[]error{ErrLocked},
			errorCodeConfig{waivers: []Waiver{{Rule: "F005", Reason: "accepted", Until: "2020-01-01"}}},
		},
		{
			"cqrs_lint.policy_refused_reason", KindRefusedReason,
			[]error{ErrRefused},
			errorCodeConfig{reasons: map[string]string{"P012": "runs on localhost behind the dev proxy"}},
		},
		{
			"cqrs_lint.policy_refused_reason", KindRefusedReason,
			[]error{ErrRefused},
			errorCodeConfig{waived: []string{"no redelivery in this process"}},
		},
		{
			"cqrs_lint.policy_refused_reason", KindRefusedReason,
			[]error{ErrRefused},
			errorCodeConfig{waivers: []Waiver{{Rule: "F005", Reason: "schema v1 only"}}},
		},
		{
			"cqrs_lint.policy_waived_no_reason",
			KindWaivedNoReason,
			[]error{ErrLocked},
			errorCodeConfig{
				disabled: []string{"E021"},
				waivers:  []Waiver{{Rule: "E021", Reason: "declared in the catalog"}},
			},
		},
		{
			"cqrs_lint.policy_locked_demotion", KindLockedDemotion,
			[]error{ErrLocked},
			errorCodeConfig{overrides: map[string]string{"D013": "info"}},
		},
	}
}

func theOneViolation(t *testing.T, c errorCodeConfig) (error, Kind) {
	t.Helper()

	all := Violations(c.disabled, c.reasons, c.overrides, c.waivers, c.waived)
	if len(all) != 1 {
		t.Fatalf("want exactly one violation, got %d: %v", len(all), all)
	}

	first := Check(c.disabled, c.reasons, c.overrides, c.waivers, c.waived)
	if first == nil || first.Error() != all[0].Error() {
		t.Fatalf("Check = %v, want the listed violation %v", first, all[0])
	}

	return first, all[0].Kind
}

func assertPolicyRejection(t *testing.T, err error, code string, sentinels ...error) {
	t.Helper()

	if got := errorfamily.Code(err); got != code {
		t.Errorf("code = %q, want %q (error: %v)", got, code, err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection (error: %v)", got, err)
	}

	if !errors.Is(err, Err) {
		t.Errorf("error must wrap Err, got %v", err)
	}

	for _, s := range sentinels {
		if !errors.Is(err, s) {
			t.Errorf("error must wrap its sentinel %v, got %v", s, err)
		}
	}
}

func TestErrorCodes_Sentinels(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		sentinel error
		code     string
	}{
		{"policy violation", Err, "cqrs_lint.policy_violation"},
		{"policy locked", ErrLocked, "cqrs_lint.policy_locked"},
		{"policy refused", ErrRefused, "cqrs_lint.policy_refused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := errorfamily.Code(tc.sentinel); got != tc.code {
				t.Errorf("code = %q, want %q", got, tc.code)
			}

			if got := errorfamily.Classify(tc.sentinel); got != errorfamily.Rejection {
				t.Errorf("family = %v, want Rejection", got)
			}

			if !errors.Is(tc.sentinel, tc.sentinel) {
				t.Errorf("sentinel must match itself with errors.Is, got %v", tc.sentinel)
			}
		})
	}
}

func TestErrorCodes_Violations(t *testing.T) {
	t.Parallel()

	for i, tc := range errorCodeViolationCases() {
		t.Run(fmt.Sprintf("%s/%d", tc.kind, i), func(t *testing.T) {
			t.Parallel()

			err, kind := theOneViolation(t, tc.cfg)
			if kind != tc.kind {
				t.Errorf("kind = %s, want %s", kind, tc.kind)
			}

			assertPolicyRejection(t, err, tc.code, tc.sentinels...)
		})
	}
}
