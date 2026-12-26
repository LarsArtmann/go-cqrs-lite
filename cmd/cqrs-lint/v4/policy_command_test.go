package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// TestPolicyCommand_ListsEveryViolation pins the point of the command: one
// run names every violation, where the lint run stops at the first.
func TestPolicyCommand_ListsEveryViolation(t *testing.T) {
	dir := tempDirWithConfig(t, `{
		"rules": {
			"disable": ["S003", "F004"],
			"disable-reasons": {"S003": "the store only runs on localhost"}
		}
	}`)

	out, err := runPolicy(t, dir)
	if !errors.Is(err, errPolicyViolations) {
		t.Fatalf("violations must fail the command, got %v", err)
	}

	for _, want := range []string{
		"owner policy: 3 violation(s) in " + dir,
		"[effective] " + dir + ": owner policy: refused reason in disable-reasons for S003",
		"[effective] " + dir + ": owner policy: locked rule S003 (missing-event-signing) is disabled",
		"[effective] " + dir + ": owner policy: locked rule F004 (no-prometheus-metrics) is disabled",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output must contain %q, got:\n%s", want, out)
		}
	}
}

// TestPolicyCommand_CleanConfigPasses pins the clean verdict and the exit 0.
func TestPolicyCommand_CleanConfigPasses(t *testing.T) {
	dir := tempDirWithConfig(t, `{"rules": {"disable": ["A009"]}}`)

	out, err := runPolicy(t, dir)
	if err != nil {
		t.Fatalf("a clean config must pass, got %v", err)
	}
	if !strings.Contains(out, "owner policy: no violations in "+dir) {
		t.Errorf("output must report the clean verdict, got:\n%s", out)
	}
}

// TestPolicyCommand_ReportsExpiredScorecardWaiver pins the gate on an
// expired scorecard waiver: the command prints the line naming key, date
// and trigger and fails; the same config with a future until date passes.
// The fixture dates are relative to the real clock the command reads, so
// the test never sleeps.
func TestPolicyCommand_ReportsExpiredScorecardWaiver(t *testing.T) {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	expired := tempDirWithConfig(t, scorecardWaiverConfig(t, yesterday))
	out, err := runPolicy(t, expired)
	if !errors.Is(err, errPolicyViolations) {
		t.Fatalf("an expired waiver must fail the command, got %v", err)
	}
	expiredLine := "scorecard.waivers[idempotency]: waiver expired on " + yesterday +
		" (trigger: multi-instance replay requirement appears); renew it with a new reviewed date or remove it"
	for _, want := range []string{"[effective] " + expired + ": owner policy: ", expiredLine} {
		if !strings.Contains(out, want) {
			t.Errorf("output must contain %q, got:\n%s", want, out)
		}
	}

	clean := tempDirWithConfig(
		t, scorecardWaiverConfig(t, time.Now().AddDate(1, 0, 0).Format("2006-01-02")),
	)
	out, err = runPolicy(t, clean)
	if err != nil {
		t.Fatalf("a waiver with a future until date must pass, got %v", err)
	}
	if !strings.Contains(out, "owner policy: no violations in "+clean) {
		t.Errorf("output must report the clean verdict, got:\n%s", out)
	}
}

// TestPolicyCommand_ExpiredScorecardWaiverReadsTheClockSeam pins the seam
// under the command: with the clock fixed on the until date the waiver
// holds, one day later the violation is listed in the effective scope and
// the lint run's gate fails on it.
func TestPolicyCommand_ExpiredScorecardWaiverReadsTheClockSeam(t *testing.T) {
	t.Parallel()

	cfg := &AppConfig{
		Path: t.TempDir(),
		ScorecardSettings: analyzer.ScorecardSettings{
			Waivers: []analyzer.ScorecardWaiver{{
				Key: "idempotency", Reason: "the durable outbox assigns unique delivery IDs",
				Reviewed: "2026-01-15", Until: "2026-03-31",
			}},
		},
	}

	onTheDay := time.Date(2026, time.March, 31, 23, 0, 0, 0, time.UTC)
	if violations, err := policyViolationsAt(cfg, onTheDay); err != nil || len(violations) != 0 {
		t.Fatalf("until today must hold, got %+v (%v)", violations, err)
	}

	dayAfter := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	violations, err := policyViolationsAt(cfg, dayAfter)
	if err != nil || len(violations) != 1 {
		t.Fatalf("the day after until must list one violation, got %+v (%v)", violations, err)
	}
	v := violations[0]
	if v.Scope != scopeEffective || v.Kind != analyzer.KindScorecardWaiverExpired ||
		v.Where != "scorecard.waivers[idempotency]" ||
		!strings.Contains(v.Message, "waiver expired on 2026-03-31") {
		t.Errorf("violation = %+v, want the expired idempotency waiver in the effective scope", v)
	}
	if err := checkOwnerPolicyAt(cfg, dayAfter); !errors.Is(err, analyzer.ErrScorecardWaiver) {
		t.Errorf("the lint run's gate must fail on it, got %v", err)
	}
}

// scorecardWaiverConfig builds a config with one idempotency waiver,
// reviewed two days before the real clock and counting until the given date.
func scorecardWaiverConfig(t *testing.T, until string) string {
	t.Helper()

	waiver := analyzer.ScorecardWaiver{
		Key:      "idempotency",
		Reason:   "the durable outbox assigns every command a unique delivery ID",
		Trigger:  "multi-instance replay requirement appears",
		Reviewed: time.Now().AddDate(0, 0, -2).Format("2006-01-02"),
		Until:    until,
	}
	data, err := json.Marshal(analyzer.ScorecardSettings{Waivers: []analyzer.ScorecardWaiver{waiver}})
	if err != nil {
		t.Fatal(err)
	}

	return `{"scorecard": ` + string(data) + `}`
}

// TestPolicyCommand_ListsAncestorViolations pins that a violating ancestor
// config is named with its own file, beside the effective configuration.
func TestPolicyCommand_ListsAncestorViolations(t *testing.T) {
	root := tempDirWithConfig(t, `{"rules": {"disable": ["F004"]}}`)
	dir := filepath.Join(root, "services", "api")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	out, err := runPolicy(t, dir)
	if !errors.Is(err, errPolicyViolations) {
		t.Fatalf("an ancestor violation must fail the command, got %v", err)
	}

	ancestor := "[ancestor] " + filepath.Join(root, analyzer.ConfigFileName) +
		": owner policy: locked rule F004 (no-prometheus-metrics) is disabled"
	if !strings.Contains(out, ancestor) {
		t.Errorf("output must name the ancestor file, got:\n%s", out)
	}

	// The ancestor's disable reaches the module, so the effective view
	// reports it too, at the lint path.
	effective := "[effective] " + dir + ": owner policy: locked rule F004"
	if !strings.Contains(out, effective) {
		t.Errorf("output must report the inherited disable at the lint path, got:\n%s", out)
	}
}

// TestPolicyCommand_JSONIsAnArray pins the machine-readable surface: a
// deterministic array with one object per violation, and [] when clean.
func TestPolicyCommand_JSONIsAnArray(t *testing.T) {
	dir := tempDirWithConfig(t, `{
		"rules": {
			"disable": ["S003", "F004"],
			"disable-reasons": {"S003": "the store only runs on localhost"}
		}
	}`)

	cli := newTestCLI(t)
	out := captureStdout(t, func() {
		if err := cli.ExecuteWithArgs(
			context.Background(),
			[]string{"policy", "--path", dir, "--format", "json"},
		); !errors.Is(
			err,
			errPolicyViolations,
		) {
			t.Errorf("violations must fail the command, got %v", err)
		}
	})

	var got []policyViolation
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output must be a JSON array of violations, got %v:\n%s", err, out)
	}
	if len(got) != 3 {
		t.Fatalf("got %d violations, want 3:\n%s", len(got), out)
	}

	kinds := make([]string, len(got))
	for i, v := range got {
		kinds[i] = string(v.Kind)
		if v.Scope != scopeEffective || v.Path != dir {
			t.Errorf(
				"violation %d must sit in the effective scope at %s, got %s %s",
				i,
				dir,
				v.Scope,
				v.Path,
			)
		}
	}
	want := []string{
		string(policy.KindRefusedReason),
		string(policy.KindLockedDisable),
		string(policy.KindLockedDisable),
	}
	if !slices.Equal(kinds, want) {
		t.Errorf("kinds = %v, want %v", kinds, want)
	}
	if got[0].Rule != "S003" || got[0].Class != "locality" ||
		got[0].Reason != "the store only runs on localhost" {
		t.Errorf("the refused reason must carry rule, class and text, got %+v", got[0])
	}

	clean := tempDirWithConfig(t, `{}`)
	cli = newTestCLI(t)
	out = captureStdout(t, func() {
		if err := cli.ExecuteWithArgs(
			context.Background(),
			[]string{"policy", "--path", clean, "--format", "json"},
		); err != nil {
			t.Errorf("a clean config must pass, got %v", err)
		}
	})
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("a clean target must print an empty array, got %q", out)
	}
	if !jsontext.Value([]byte(strings.TrimSpace(out))).IsValid() {
		t.Errorf("output must be valid JSON, got %q", out)
	}
}

// TestPolicyCommand_RejectsUnsupportedFormat pins that the command accepts
// exactly its own vocabulary and names it.
func TestPolicyCommand_RejectsUnsupportedFormat(t *testing.T) {
	cli := newTestCLI(t)
	err := runCLI(t, cli, []string{"policy", "--path", t.TempDir(), "--format", "sarif"})
	if err == nil || !strings.Contains(err.Error(), "text, json") {
		t.Fatalf("an unsupported format must be rejected with the vocabulary, got %v", err)
	}
}

// TestPolicyCommand_RejectsLintOnlyFlags pins the scoping contract: the
// lint-run flags are unknown on the policy command.
func TestPolicyCommand_RejectsLintOnlyFlags(t *testing.T) {
	for _, flag := range []string{"--fix", "--fast", "--scorecard"} {
		cli := newTestCLI(t)
		err := runCLI(t, cli, []string{"policy", "--path", t.TempDir(), flag})
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "unknown flag") {
			t.Errorf("policy %s: expected unknown-flag error, got %v", flag, err)
		}
	}
}

// runPolicy runs the policy command over dir in the text format and returns
// its output with its error.
func runPolicy(t *testing.T, dir string) (string, error) {
	t.Helper()

	cli := newTestCLI(t)
	var err error
	out := captureStdout(t, func() {
		err = cli.ExecuteWithArgs(context.Background(), []string{"policy", "--path", dir})
	})

	return out, err
}

// TestPolicyCommand_BindsTargetFromConfiglessCwd pins the regression the
// other policy tests could not see: they run with the package directory as
// cwd, which carries its own .cqrs-lint.json, so the lint run's foreign-cwd
// rebind happened to fire. From a directory WITHOUT a config (a CI runner,
// a scratch dir, the fleet census) nothing rebinds, and the command used to
// judge tag defaults and report a false clean.
func TestPolicyCommand_BindsTargetFromConfiglessCwd(t *testing.T) {
	dir := tempDirWithConfig(t, `{
		"rules": {
			"disable": ["S003"],
			"disable-reasons": {"S003": "the store only runs on localhost"}
		}
	}`)

	t.Chdir(t.TempDir())

	cli := newTestCLI(t)
	var err error
	out := captureStdout(t, func() {
		err = cli.ExecuteWithArgs(context.Background(), []string{"policy", "--path", dir})
	})
	if !errors.Is(err, errPolicyViolations) {
		t.Fatalf("the target's config must be judged from a config-less cwd, got err %v, output:\n%s", err, out)
	}
	for _, want := range []string{"refused reason in disable-reasons for S003", "locked rule S003"} {
		if !strings.Contains(out, want) {
			t.Errorf("output must contain %q, got:\n%s", want, out)
		}
	}
}
