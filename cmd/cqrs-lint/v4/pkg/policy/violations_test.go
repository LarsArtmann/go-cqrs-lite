package policy

import (
	"errors"
	"testing"
)

// TestViolations_ReportsEveryViolation pins that one pass lists every fault
// with its class, rule and location, in check order, where Check reports
// only the first.
func TestViolations_ReportsEveryViolation(t *testing.T) {
	t.Parallel()

	disabled := []string{"S003", "F004", "D002"}
	reasons := map[string]string{"P012": "runs on localhost behind the dev proxy"}
	overrides := map[string]string{"D013": "info", "P012": "error"}
	waivers := []Waiver{
		{Rule: "P012", Reason: "not locked, so this waiver does nothing"},
		{Rule: "S003", Reason: "signed journal lands with the audit module", Until: "2999-01-01"},
		{Rule: "F005", Reason: "expired long ago", Until: "2020-01-01"},
	}
	waivedReasons := []string{"no redelivery in this process"}

	got := Violations(disabled, reasons, overrides, waivers, waivedReasons)

	want := []struct {
		kind  Kind
		rule  string
		where string
	}{
		{KindWaiverNotLocked, "P012", "policy.owner-waivers"},
		{KindWaiverExpired, "F005", "owner-waiver for F005"},
		{KindRefusedReason, "P012", "disable-reasons for P012"},
		{KindRefusedReason, "", "scorecard waiver"},
		{KindWaivedNoReason, "S003", "rules.disable-reasons"},
		{KindLockedDisable, "F004", "rules.disable"},
		{KindLockedDemotion, "D013", "rules.severity-overrides"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d violations, want %d:\n%v", len(got), len(want), got)
	}

	for i, w := range want {
		v := got[i]
		if v.Kind != w.kind || v.Rule != w.rule || v.Where != w.where {
			t.Errorf("violation %d = %s %q %q, want %s %q %q", i, v.Kind, v.Rule, v.Where, w.kind, w.rule, w.where)
		}
		if !errors.Is(v, Err) {
			t.Errorf("violation %d must wrap Err, got %v", i, v)
		}
	}

	if got[2].Reason != reasons["P012"] || got[2].Class != "locality" {
		t.Errorf("refused reason must carry its text and class, got %q / %q", got[2].Reason, got[2].Class)
	}

	if got[5].Kind == KindLockedDisable && !errors.Is(got[5], ErrLocked) {
		t.Errorf("a locked disable must wrap ErrLocked, got %v", got[5])
	}

	if !errors.Is(got[3], ErrRefused) {
		t.Errorf("a refused reason must wrap ErrRefused, got %v", got[3])
	}
}

// TestViolations_CleanConfigIsEmpty pins that a config without a fault
// yields no violation at all.
func TestViolations_CleanConfigIsEmpty(t *testing.T) {
	t.Parallel()

	got := Violations(
		[]string{"D002", "S003"},
		map[string]string{"S003": "signed journal lands with the audit module"},
		map[string]string{"P012": "error"},
		[]Waiver{{Rule: "S003", Reason: "signed journal lands with the audit module"}},
		nil,
	)
	if len(got) != 0 {
		t.Fatalf("a clean config must yield no violations, got %v", got)
	}
}

// TestCheck_IsTheFirstViolation pins the relation between the two entry
// points over shapes that used to short-circuit: Check returns exactly the
// first violation, and nil exactly when there is none.
func TestCheck_IsTheFirstViolation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		disabled  []string
		reasons   map[string]string
		overrides map[string]string
		waivers   []Waiver
		waived    []string
	}{
		{
			name: "clean",
		},
		{
			name:     "two locked disables",
			disabled: []string{"F004", "S003"},
		},
		{
			name:      "faulty waiver, refused reason and a demotion",
			disabled:  []string{"S003"},
			reasons:   map[string]string{"S003": "localhost only"},
			overrides: map[string]string{"D013": "info"},
			waivers:   []Waiver{{Rule: "S003", Reason: "stale", Until: "2020-01-01"}},
		},
		{
			name:     "duplicate waiver",
			disabled: []string{"F005"},
			waivers: []Waiver{
				{Rule: "F005", Reason: "first"},
				{Rule: "f005", Reason: "second"},
			},
		},
		{
			name:     "waived without a disable reason",
			disabled: []string{"E021"},
			waivers:  []Waiver{{Rule: "E021", Reason: "declared in the catalog"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			check := Check(tc.disabled, tc.reasons, tc.overrides, tc.waivers, tc.waived)
			all := Violations(tc.disabled, tc.reasons, tc.overrides, tc.waivers, tc.waived)

			switch {
			case len(all) == 0 && check != nil:
				t.Fatalf("Check = %v with no violation listed", check)
			case len(all) > 0 && check == nil:
				t.Fatalf("Check = nil with %d violations listed", len(all))
			case len(all) > 0 && check.Error() != all[0].Error():
				t.Fatalf("Check = %q, want the first violation %q", check, all[0])
			}
		})
	}
}

// TestViolations_KindPerFault pins one config shape per waiver fault, so
// every Kind has a named, exclusive owner in this file.
func TestViolations_KindPerFault(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		waivers  []Waiver
		wantKind Kind
		wantRule string
	}{
		{
			name:     "duplicate",
			waivers:  []Waiver{{Rule: "F005", Reason: "first"}, {Rule: "F005", Reason: "second"}},
			wantKind: KindWaiverDuplicate,
			wantRule: "F005",
		},
		{
			name:     "no reason",
			waivers:  []Waiver{{Rule: "F005"}},
			wantKind: KindWaiverNoReason,
			wantRule: "F005",
		},
		{
			name:     "bad until",
			waivers:  []Waiver{{Rule: "F005", Reason: "r", Until: "soon"}},
			wantKind: KindWaiverBadUntil,
			wantRule: "F005",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := Violations(nil, nil, nil, tc.waivers, nil)
			if len(got) != 1 {
				t.Fatalf("got %d violations, want exactly one:\n%v", len(got), got)
			}
			if got[0].Kind != tc.wantKind || got[0].Rule != tc.wantRule {
				t.Errorf("violation = %s %q, want %s %q", got[0].Kind, got[0].Rule, tc.wantKind, tc.wantRule)
			}
		})
	}
}
