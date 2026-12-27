package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// The dates the scorecard expiry tests judge waivers against. The clock is
// fixed at 2026-03-01, so 2026-02-28 is yesterday.
const (
	scorecardWaiverYesterday = "2026-02-28"
	scorecardWaiverToday     = "2026-03-01"
	scorecardWaiverFuture    = "2026-12-31"
)

// scorecardWaiverNow is the fixed clock of the scorecard expiry tests.
func scorecardWaiverNow() time.Time {
	return time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
}

// expiringGraphWaiver is one graph waiver, reviewed in January, that counts
// until the given date.
func expiringGraphWaiver(until string) analyzer.ScorecardWaiver {
	return analyzer.ScorecardWaiver{
		Key:      "graph",
		Reason:   "no traversal-heavy read models in this domain",
		Trigger:  "variable-depth queries appear",
		Reviewed: "2026-01-15",
		Until:    until,
	}
}

// computeWithWaiverAt computes the scorecard of a project that adopts
// nothing, with one waiver, at the fixed clock.
func computeWithWaiverAt(
	t *testing.T,
	waiver analyzer.ScorecardWaiver,
	now time.Time,
) ScorecardResult {
	t.Helper()

	result, err := ComputeScorecardWithWaiversAt(
		analyzer.DefaultCatalog, absentUsage(),
		analyzer.FeatureProfile{}, analyzer.PresetNone,
		[]analyzer.ScorecardWaiver{waiver}, now,
	)
	if err != nil {
		t.Fatalf("ComputeScorecardWithWaiversAt: %v", err)
	}

	return result
}

// moduleKeys lists the keys of one partition.
func moduleKeys(rows []ScorecardModule) []string {
	keys := make([]string, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, row.Key)
	}

	return keys
}

// TestComputeScorecardWithWaivers_ExpiryStates pins the scorecard side of
// the clock seam at a fixed date: a future until date waives, until
// yesterday is expired (not waived, listed), until today still holds, and
// a waiver without dates waives as before.
func TestComputeScorecardWithWaivers_ExpiryStates(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		until   string
		expired bool
	}{
		{name: "until in the future", until: scorecardWaiverFuture, expired: false},
		{name: "until yesterday", until: scorecardWaiverYesterday, expired: true},
		{name: "until today", until: scorecardWaiverToday, expired: false},
		{name: "no dates", until: "", expired: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			waiver := expiringGraphWaiver(tc.until)
			if tc.until == "" {
				waiver.Reviewed = ""
			}
			result := computeWithWaiverAt(t, waiver, scorecardWaiverNow())

			if tc.expired {
				assertGraphExpired(t, result)

				return
			}
			if result.Summary.WaivedCount != 1 || len(result.Waived) != 1 ||
				result.Waived[0].Key != "graph" {
				t.Errorf("graph must be waived, got waived %+v", result.Waived)
			}
			if len(result.ExpiredWaivers) != 0 {
				t.Errorf("ExpiredWaivers = %+v, want none", result.ExpiredWaivers)
			}
		})
	}
}

// assertGraphExpired asserts that the graph waiver is expired in result:
// the row is back in MISSING with its real status, nothing is waived, and
// the waiver is listed with its recorded fields.
func assertGraphExpired(t *testing.T, result ScorecardResult) {
	t.Helper()

	if result.Summary.WaivedCount != 0 || len(result.Waived) != 0 {
		t.Errorf("an expired waiver waives nothing, got waived %+v", result.Waived)
	}
	if keys := moduleKeys(result.Missing); !containsKey(keys, "graph") {
		t.Errorf("graph must return to MISSING, got %v", keys)
	}
	if len(result.ExpiredWaivers) != 1 {
		t.Fatalf("ExpiredWaivers = %+v, want the graph waiver", result.ExpiredWaivers)
	}

	got := result.ExpiredWaivers[0]
	if got.Key != "graph" || got.Status != "missing" || got.Waived {
		t.Errorf("expired record = %+v, want graph back to missing and not waived", got)
	}
	if got.Reason != "no traversal-heavy read models in this domain" ||
		got.Trigger != "variable-depth queries appear" ||
		got.Reviewed != "2026-01-15" || got.Until != scorecardWaiverYesterday {
		t.Errorf("expired record must repeat the waiver, got %+v", got)
	}
}

// containsKey reports whether keys holds key.
func containsKey(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}

	return false
}

// TestComputeScorecardWithWaivers_ExpiredWaiverCountsAgain pins the grade
// math: an expired waiver leaves the denominator exactly as if there were
// no waiver, and its evidence carries the way out.
func TestComputeScorecardWithWaivers_ExpiredWaiverCountsAgain(t *testing.T) {
	t.Parallel()

	baseline := ComputeScorecard(
		analyzer.DefaultCatalog, absentUsage(),
		analyzer.FeatureProfile{}, analyzer.PresetNone,
	)
	result := computeWithWaiverAt(t, expiringGraphWaiver(scorecardWaiverYesterday), scorecardWaiverNow())

	if result.Summary.RelevantTotal != baseline.Summary.RelevantTotal ||
		result.Summary.CoveragePercent != baseline.Summary.CoveragePercent ||
		result.Summary.Grade != baseline.Summary.Grade {
		t.Errorf("summary = %+v, want the no-waiver summary %+v", result.Summary, baseline.Summary)
	}

	evidence := result.ExpiredWaivers[0].Evidence
	for _, want := range []string{
		"no traversal-heavy read models in this domain",
		"revisit when: variable-depth queries appear",
		"expired on 2026-02-28",
		"reviewed 2026-01-15",
		"renew it with a new reviewed date or remove it",
	} {
		if !strings.Contains(evidence, want) {
			t.Errorf("evidence %q must contain %q", evidence, want)
		}
	}
}

// TestComputeScorecardWithWaivers_ExpiredWaiverNamesTheRealRow pins that an
// expired waiver is listed whatever the row's real state is, and is not
// refused the way waiving a used or irrelevant module is: it waives nothing,
// so there is nothing to refuse.
func TestComputeScorecardWithWaivers_ExpiredWaiverNamesTheRealRow(t *testing.T) {
	t.Parallel()

	waiver := expiringGraphWaiver(scorecardWaiverYesterday)

	t.Run("used module", func(t *testing.T) {
		t.Parallel()

		usage := absentUsage()
		usage["graph"] = analyzer.ModuleUsage{Key: "graph", Status: analyzer.UsageImported}
		result, err := ComputeScorecardWithWaiversAt(
			analyzer.DefaultCatalog, usage,
			analyzer.FeatureProfile{}, analyzer.PresetNone,
			[]analyzer.ScorecardWaiver{waiver}, scorecardWaiverNow(),
		)
		if err != nil {
			t.Fatalf("an expired waiver on a used module must not be refused, got %v", err)
		}
		if len(result.Used) != 1 || len(result.ExpiredWaivers) != 1 ||
			result.ExpiredWaivers[0].Status != "used" {
			t.Errorf("used = %+v expired = %+v", result.Used, result.ExpiredWaivers)
		}
	})

	t.Run("irrelevant module", func(t *testing.T) {
		t.Parallel()

		waiver := expiringGraphWaiver(scorecardWaiverYesterday)
		waiver.Key = "watermill"
		result, err := ComputeScorecardWithWaiversAt(
			analyzer.DefaultCatalog, absentUsage(),
			analyzer.FeatureProfile{HasServer: false, ServerLocal: false},
			analyzer.PresetLocalCLI,
			[]analyzer.ScorecardWaiver{waiver}, scorecardWaiverNow(),
		)
		if err != nil {
			t.Fatalf("an expired waiver on an irrelevant module must not be refused, got %v", err)
		}
		if len(result.ExpiredWaivers) != 1 || result.ExpiredWaivers[0].Status != "n/a" {
			t.Errorf("expired = %+v, want the watermill row as n/a", result.ExpiredWaivers)
		}
	})
}

// TestComputeScorecardWithWaivers_DelegatesToTheRealClock pins that the
// existing name reads the real clock: a waiver that ran out in 2020 is
// expired without any sleep, and one that runs out in 2999 still waives.
func TestComputeScorecardWithWaivers_DelegatesToTheRealClock(t *testing.T) {
	t.Parallel()

	pastWaiver := expiringGraphWaiver("2020-01-01")
	pastWaiver.Reviewed = "2019-06-01"
	past, err := ComputeScorecardWithWaivers(
		analyzer.DefaultCatalog, absentUsage(),
		analyzer.FeatureProfile{}, analyzer.PresetNone,
		[]analyzer.ScorecardWaiver{pastWaiver},
	)
	if err != nil || len(past.ExpiredWaivers) != 1 || past.Summary.WaivedCount != 0 {
		t.Errorf("a 2020 waiver must be expired, got %+v (%v)", past.ExpiredWaivers, err)
	}

	future, err := ComputeScorecardWithWaivers(
		analyzer.DefaultCatalog, absentUsage(),
		analyzer.FeatureProfile{}, analyzer.PresetNone,
		[]analyzer.ScorecardWaiver{expiringGraphWaiver("2999-12-31")},
	)
	if err != nil || future.Summary.WaivedCount != 1 || len(future.ExpiredWaivers) != 0 {
		t.Errorf("a 2999 waiver must waive, got waived %+v expired %+v (%v)",
			future.Waived, future.ExpiredWaivers, err)
	}
}

// TestRunScorecardThenPolicy_RendersBeforeThePolicyVerdict pins the order
// under the scorecard command: with an expired waiver the table is rendered
// first and the policy verdict is returned afterwards; a failing render
// returns its own error.
func TestRunScorecardThenPolicy_RendersBeforeThePolicyVerdict(t *testing.T) {
	t.Parallel()

	expired := &AppConfig{
		Path: t.TempDir(),
		ScorecardSettings: analyzer.ScorecardSettings{
			Waivers: []analyzer.ScorecardWaiver{{
				Key: "idempotency", Reason: "the durable outbox assigns unique delivery IDs",
				Reviewed: "2020-01-15", Until: "2020-03-31",
			}},
		},
	}
	var calls []string
	err := runScorecardThenPolicy(expired, func() error {
		calls = append(calls, "render")
		return nil
	})
	if !errors.Is(err, analyzer.ErrScorecardWaiver) {
		t.Errorf("an expired waiver must still return the policy verdict, got %v", err)
	}
	if len(calls) != 1 {
		t.Errorf("the scorecard must be rendered before the verdict, calls %v", calls)
	}

	renderErr := errors.New("render failed")
	err = runScorecardThenPolicy(expired, func() error { return renderErr })
	if !errors.Is(err, renderErr) {
		t.Errorf("a failing render returns its own error, got %v", err)
	}
}
