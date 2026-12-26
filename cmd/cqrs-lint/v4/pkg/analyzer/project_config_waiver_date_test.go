package analyzer

import (
	"encoding/json/v2"
	"fmt"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// TestScorecardWaiverDate_JSONFields pins the additive wire shape: the
// reviewed and until keys carry the dates and are omitted when absent.
func TestScorecardWaiverDate_JSONFields(t *testing.T) {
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

// TestScorecardWaiverDate_Faults pins the two clock-free violations and the
// three places they surface: validation, the policy check and the config
// read. Every message names the key and the offending field.
func TestScorecardWaiverDate_Faults(t *testing.T) {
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
			kind: KindScorecardWaiverDateInvalid,
			waiver: ScorecardWaiver{
				Key: "graph", Reason: "r", Reviewed: "2026-01-15", Until: "2026/03/01",
			},
			want: []string{"scorecard.waivers[graph]", "until", "2026/03/01"},
		},
		{
			name: "until without reviewed", code: "cqrs_lint.waiver_until_without_reviewed",
			kind: KindScorecardWaiverUntilWithoutReviewed,
			waiver: ScorecardWaiver{
				Key: "graph", Reason: "r", Until: waiverTestFuture,
			},
			want: []string{"scorecard.waivers[graph]", "reviewed"},
		},
		{
			name: "reviewed after until", code: "cqrs_lint.waiver_date_invalid",
			kind: KindScorecardWaiverDateInvalid,
			waiver: ScorecardWaiver{
				Key: "graph", Reason: "r", Reviewed: "2026-05-01", Until: "2026-01-31",
			},
			want: []string{"scorecard.waivers[graph]", "reviewed", "2026-05-01", "until", "2026-01-31"},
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
