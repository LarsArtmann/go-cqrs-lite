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
