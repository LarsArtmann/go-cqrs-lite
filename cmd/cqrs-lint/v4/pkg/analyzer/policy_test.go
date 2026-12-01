package analyzer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// withPolicyClock pins the waiver-expiry clock for one test.
func withPolicyClock(t *testing.T, now time.Time) {
	t.Helper()

	old := policyNow
	policyNow = func() time.Time { return now }
	t.Cleanup(func() { policyNow = old })
}

func TestCheckPolicy_LockedRuleDisabledWithoutWaiverFails(t *testing.T) {
	t.Parallel()

	err := ProjectConfig{Rules: RulesConfig{Disable: []string{"D002", " s003 "}}}.CheckPolicy()
	if !errors.Is(err, ErrPolicy) || !errors.Is(err, ErrLockedRule) {
		t.Fatalf("want a locked-rule policy error, got %v", err)
	}

	for _, want := range []string{"S003", "missing-event-signing", "every journal is signed", "owner-waivers"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error must name %q and the fix, got:\n%s", want, err)
		}
	}
}

func TestCheckPolicy_FreeRuleDisabledPasses(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Rules: RulesConfig{Disable: []string{"D002", "P012", "A009"}}}
	if err := cfg.CheckPolicy(); err != nil {
		t.Fatalf("a free rule stays freely disableable, got %v", err)
	}
}

func TestCheckPolicy_EveryLockedRuleIsEnforced(t *testing.T) {
	t.Parallel()

	want := []string{"D013", "E021", "F003", "F004", "F005", "F007", "F032", "S002", "S003", "S006"}
	if got := LockedRuleIDs(); !slices.Equal(got, want) {
		t.Fatalf("locked rule set = %v, want the ten rules of ADR-0170 %v", got, want)
	}

	for _, id := range want {
		if !IsLockedRule(strings.ToLower(id)) {
			t.Errorf("%s must be locked, case-insensitively", id)
		}

		err := (ProjectConfig{Rules: RulesConfig{Disable: []string{id}}}).CheckPolicy()
		if !errors.Is(err, ErrLockedRule) {
			t.Errorf("disabling %s must violate the policy, got %v", id, err)
		}
	}

	if IsLockedRule("") || IsLockedRule("D002") {
		t.Error("an empty or unlocked ID must not report locked")
	}
}

func TestCheckPolicy_WaivedLockedRulePassesWithReason(t *testing.T) {
	cfg := ProjectConfig{
		Rules: RulesConfig{
			Disable:        []string{"S003"},
			DisableReasons: map[string]string{"s003": "signed journal ships with the audit module"},
		},
		Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "audit module lands 2027-01", Until: "2027-02-01"}}},
	}
	withPolicyClock(t, time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC))

	if err := cfg.CheckPolicy(); err != nil {
		t.Fatalf("a waived, reasoned disable passes, got %v", err)
	}
}

func TestCheckPolicy_WaivedWithoutDisableReasonFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{
		Rules:  RulesConfig{Disable: []string{"S003"}},
		Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "audit module lands 2027-01"}}},
	}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrLockedRule) || !strings.Contains(err.Error(), "disable-reasons") {
		t.Fatalf("a waived disable still needs its reason recorded, got %v", err)
	}
}

func TestCheckPolicy_WaiverForFreeRuleFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "D002", Reason: "x"}}}}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrPolicy) || !strings.Contains(err.Error(), "not locked") {
		t.Fatalf("a waiver for a free rule is an error, got %v", err)
	}
}

func TestCheckPolicy_WaiverNeedsReasonAndSingleEntry(t *testing.T) {
	t.Parallel()

	empty := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "  "}}}}
	if err := empty.CheckPolicy(); !errors.Is(err, ErrLockedRule) {
		t.Errorf("an empty waiver reason must fail, got %v", err)
	}

	twin := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{
		{Rule: "S003", Reason: "a"}, {Rule: "s003", Reason: "b"},
	}}}
	if err := twin.CheckPolicy(); !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("a repeated waiver must fail, got %v", err)
	}
}

func TestCheckPolicy_WaiverExpiry(t *testing.T) {
	withPolicyClock(t, time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC))

	live := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "a", Until: "2027-03-10"}}}}
	if err := live.CheckPolicy(); err != nil {
		t.Errorf("a waiver until today holds, got %v", err)
	}

	expired := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "a", Until: "2027-03-09"}}}}
	err := expired.CheckPolicy()
	if !errors.Is(err, ErrLockedRule) || !strings.Contains(err.Error(), "expired on 2027-03-09") {
		t.Errorf("an expired waiver must fail, got %v", err)
	}

	malformed := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{{Rule: "S003", Reason: "a", Until: "March"}}}}
	if err := malformed.CheckPolicy(); !strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Errorf("a non-date expiry must fail, got %v", err)
	}
}

func TestCheckPolicy_RefusedWaiverReasonFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Policy: PolicySettings{OwnerWaivers: []OwnerWaiver{
		{Rule: "S003", Reason: "single-user laptop, signing buys nothing"},
	}}}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrRefusedReason) || !strings.Contains(err.Error(), "single-user") {
		t.Fatalf("a refused reason is not accepted by a waiver, got %v", err)
	}
}

func TestCheckPolicy_LockedRuleDemotedToInfoFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Rules: RulesConfig{SeverityOverrides: map[string]string{"F032": "info", "D002": "info"}}}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrLockedRule) || !strings.Contains(err.Error(), "F032") {
		t.Fatalf("demoting a locked rule to info is a disable by another name, got %v", err)
	}

	raised := ProjectConfig{Rules: RulesConfig{SeverityOverrides: map[string]string{"F032": "error"}}}
	if err := raised.CheckPolicy(); err != nil {
		t.Errorf("raising a locked rule is allowed, got %v", err)
	}
}

func TestCheckPolicy_RefusedDisableReasonOnFreeRuleFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Rules: RulesConfig{
		Disable:        []string{"P012"},
		DisableReasons: map[string]string{"P012": "LUKS protects the WAL on every host"},
	}}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrRefusedReason) || !strings.Contains(err.Error(), "disable-reasons for P012") {
		t.Fatalf("a refused reason is rejected on any rule, got %v", err)
	}
}

func TestCheckPolicy_RefusedScorecardWaiverReasonFails(t *testing.T) {
	t.Parallel()

	cfg := ProjectConfig{Scorecard: ScorecardSettings{Waivers: []ScorecardWaiver{
		{Key: "otel", Reason: "Single-user localhost tool; the journal is the observability surface"},
	}}}

	err := cfg.CheckPolicy()
	if !errors.Is(err, ErrRefusedReason) || !strings.Contains(err.Error(), "scorecard waiver for otel") {
		t.Fatalf("a refused reason is rejected in a scorecard waiver, got %v", err)
	}
}

func TestCheckPolicy_RefusedClassesAreListed(t *testing.T) {
	t.Parallel()

	want := []string{"locality", "single-user", "full-disk-encryption", "schema-v1", "synchronous-dispatch"}
	if got := RefusedReasonClasses(); !slices.Equal(got, want) {
		t.Fatalf("refused classes = %v, want %v", got, want)
	}
}

func TestLoadProjectConfig_EnforcesPolicy(t *testing.T) {
	t.Parallel()

	_, _, err := LoadProjectConfig(t.TempDir())
	if err != nil {
		t.Fatalf("no config file must pass, got %v", err)
	}

	dir := t.TempDir()
	writeConfig(t, dir, `{"rules": {"disable": ["F005"], "disable-reasons": {"F005": "every event is schema v1"}}}`)

	_, _, err = LoadProjectConfig(dir)
	if !errors.Is(err, ErrPolicy) {
		t.Fatalf("the embedded path must refuse a locked disable, got %v", err)
	}
	if !strings.Contains(err.Error(), ConfigFileName) {
		t.Errorf("the error must name the config file, got %v", err)
	}
}

func TestLoadParentRulesConfig_EnforcesAncestorPolicy(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeConfig(t, root, `{"rules": {"disable": ["S002", "D002"]}}`)
	module := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "b"), 0o700); err != nil {
		t.Fatal(err)
	}
	module = filepath.Join(root, "a", "b")

	_, err := LoadParentRulesConfig(module)
	if !errors.Is(err, ErrLockedRule) {
		t.Fatalf("an ancestor's locked disable must fail the walk, got %v", err)
	}

	_, found, err := LoadProjectPolicy(root)
	if !found || !errors.Is(err, ErrLockedRule) {
		t.Fatalf("the ancestor itself must fail its own policy check: found=%v err=%v", found, err)
	}

	_, found, err = LoadProjectPolicy(filepath.Join(root, "empty"))
	if err != nil || found {
		t.Fatalf("a directory without a config has no policy: found=%v err=%v", found, err)
	}
}

// TestPresets_RespectOwnerPolicy pins that no preset violates the policy it
// would be checked against, and that the framework alias is its library.
func TestPresets_RespectOwnerPolicy(t *testing.T) {
	t.Parallel()

	library, ok := PresetDefinitions[PresetLibrary]
	if !ok {
		t.Fatal("library preset missing")
	}

	for name, def := range PresetDefinitions {
		if err := (ProjectConfig{Rules: def.Rules}).CheckPolicy(); err != nil {
			t.Errorf("preset %q violates the owner policy: %v", name, err)
		}

		if def.MinSeverity != "" {
			t.Errorf("preset %q sets a severity floor %q; presets carry facts only", name, def.MinSeverity)
		}
	}

	if twin := PresetDefinitions[PresetLibraryFramework]; twin.Rules.Disable == nil || !slices.Equal(twin.Rules.Disable, library.Rules.Disable) ||
		twin.MinSeverity != library.MinSeverity || len(twin.Rules.SeverityOverrides) != len(library.Rules.SeverityOverrides) {
		t.Error("library-framework must be identical to library")
	}
}
