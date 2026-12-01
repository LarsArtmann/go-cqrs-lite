package policy

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// pinClock freezes the waiver-expiry clock for one test.
func pinClock(t *testing.T, now time.Time) {
	t.Helper()

	old := Now
	Now = func() time.Time { return now }
	t.Cleanup(func() { Now = old })
}

func TestCheck_LockedRuleDisabledWithoutWaiverFails(t *testing.T) {
	t.Parallel()

	err := Check([]string{"D002", " s003 "}, nil, nil, nil, nil)
	if !errors.Is(err, Err) || !errors.Is(err, ErrLocked) {
		t.Fatalf("want a locked-rule policy error, got %v", err)
	}

	for _, want := range []string{"S003", "missing-event-signing", "every journal is signed", "owner-waivers"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error must name %q and the fix, got:\n%s", want, err)
		}
	}
}

func TestCheck_FreeRuleDisabledPasses(t *testing.T) {
	t.Parallel()

	if err := Check([]string{"D002", "P012", "A009"}, nil, nil, nil, nil); err != nil {
		t.Fatalf("a free rule stays freely disableable, got %v", err)
	}
}

func TestCheck_EveryLockedRuleIsEnforced(t *testing.T) {
	t.Parallel()

	want := []string{"D013", "E021", "F003", "F004", "F005", "F007", "F032", "S002", "S003", "S006"}
	if got := LockedIDs(); !slices.Equal(got, want) {
		t.Fatalf("locked rule set = %v, want the ten rules of ADR-0170 %v", got, want)
	}

	for _, id := range want {
		if !IsLocked(strings.ToLower(id)) {
			t.Errorf("%s must be locked, case-insensitively", id)
		}

		if err := Check([]string{id}, nil, nil, nil, nil); !errors.Is(err, ErrLocked) {
			t.Errorf("disabling %s must violate the policy, got %v", id, err)
		}
	}

	if IsLocked("") || IsLocked("D002") {
		t.Error("an empty or unlocked ID must not report locked")
	}
}

func TestCheck_WaivedLockedRulePassesWithReason(t *testing.T) {
	pinClock(t, time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC))

	err := Check(
		[]string{"S003"},
		map[string]string{"s003": "signed journal ships with the audit module"},
		nil,
		[]Waiver{{Rule: "S003", Reason: "audit module lands 2027-01", Until: "2027-02-01"}},
		nil,
	)
	if err != nil {
		t.Fatalf("a waived, reasoned disable passes, got %v", err)
	}
}

func TestCheck_WaivedWithoutDisableReasonFails(t *testing.T) {
	t.Parallel()

	err := Check([]string{"S003"}, nil, nil, []Waiver{{Rule: "S003", Reason: "audit module lands 2027-01"}}, nil)
	if !errors.Is(err, ErrLocked) || !strings.Contains(err.Error(), "disable-reasons") {
		t.Fatalf("a waived disable still needs its reason recorded, got %v", err)
	}
}

func TestCheck_WaiverForFreeRuleFails(t *testing.T) {
	t.Parallel()

	err := Check(nil, nil, nil, []Waiver{{Rule: "D002", Reason: "x"}}, nil)
	if !errors.Is(err, Err) || !strings.Contains(err.Error(), "not locked") {
		t.Fatalf("a waiver for a free rule is an error, got %v", err)
	}
}

func TestCheck_WaiverNeedsReasonAndSingleEntry(t *testing.T) {
	t.Parallel()

	empty := Check(nil, nil, nil, []Waiver{{Rule: "S003", Reason: "  "}}, nil)
	if !errors.Is(empty, ErrLocked) {
		t.Errorf("an empty waiver reason must fail, got %v", empty)
	}

	twin := Check(nil, nil, nil, []Waiver{{Rule: "S003", Reason: "a"}, {Rule: "s003", Reason: "b"}}, nil)
	if !strings.Contains(twin.Error(), "duplicate") {
		t.Errorf("a repeated waiver must fail, got %v", twin)
	}
}

func TestCheck_WaiverExpiry(t *testing.T) {
	pinClock(t, time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC))

	waive := func(until string) error {
		return Check(nil, nil, nil, []Waiver{{Rule: "S003", Reason: "a", Until: until}}, nil)
	}

	if err := waive("2027-03-10"); err != nil {
		t.Errorf("a waiver until today holds, got %v", err)
	}

	if err := waive(
		"2027-03-09",
	); !errors.Is(err, ErrLocked) ||
		!strings.Contains(err.Error(), "expired on 2027-03-09") {
		t.Errorf("an expired waiver must fail, got %v", err)
	}

	if err := waive("March"); !strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Errorf("a non-date expiry must fail, got %v", err)
	}
}

func TestCheck_RefusedWaiverReasonFails(t *testing.T) {
	t.Parallel()

	err := Check(nil, nil, nil, []Waiver{{Rule: "S003", Reason: "single-user laptop, signing buys nothing"}}, nil)
	if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "single-user") {
		t.Fatalf("a refused reason is not accepted by a waiver, got %v", err)
	}
}

func TestCheck_LockedRuleDemotedToInfoFails(t *testing.T) {
	t.Parallel()

	err := Check(nil, nil, map[string]string{"F032": "info", "D002": "info"}, nil, nil)
	if !errors.Is(err, ErrLocked) || !strings.Contains(err.Error(), "F032") {
		t.Fatalf("demoting a locked rule to info is a disable by another name, got %v", err)
	}

	if err := Check(nil, nil, map[string]string{"F032": "error"}, nil, nil); err != nil {
		t.Errorf("raising a locked rule is allowed, got %v", err)
	}
}

func TestCheck_RefusedReasonsInEveryField(t *testing.T) {
	t.Parallel()

	const refused = "LUKS protects the WAL on every host"

	err := Check([]string{"P012"}, map[string]string{"P012": refused}, nil, nil, nil)
	if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "disable-reasons for P012") {
		t.Fatalf("a refused reason is rejected on any rule, got %v", err)
	}

	err = Check(nil, nil, nil, nil, []string{refused})
	if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "scorecard waiver") {
		t.Fatalf("a refused reason is rejected in a scorecard waiver, got %v", err)
	}
}

func TestRefusedReason_ClassesAreListed(t *testing.T) {
	t.Parallel()

	want := []string{"locality", "single-user", "full-disk-encryption", "schema-v1", "synchronous-dispatch"}
	if got := RefusedReasonClasses(); !slices.Equal(got, want) {
		t.Fatalf("refused classes = %v, want %v", got, want)
	}

	if _, _, hit := refusedReason("  "); hit {
		t.Error("an empty reason is a missing reason, not a refused one")
	}
}
