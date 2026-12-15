package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

const (
	policyReason      = "signed journal ships with the audit module"
	policyWaiverRules = `"rules": {"disable": ["S003"], "disable-reasons": {"S003": "` + policyReason + `"}}`
	policyWaiverJSON  = `"policy": {"owner-waivers": [{"rule": "S003", "reason": "audit module lands 2027-01"}]}`
)

func TestCheckOwnerPolicy_LocalWaiverCoversLockedDisable(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, analyzer.ConfigFileName), "{"+policyWaiverRules+", "+policyWaiverJSON+"}")

	cfg := &AppConfig{
		Path: dir,
		Rules: analyzer.RulesConfig{
			Disable:        []string{"S003"},
			DisableReasons: map[string]string{"S003": policyReason},
		},
		Policy: analyzer.PolicySettings{OwnerWaivers: []analyzer.OwnerWaiver{
			{Rule: "S003", Reason: "audit module lands 2027-01"},
		}},
	}

	if err := checkOwnerPolicy(cfg); err != nil {
		t.Fatalf("a locally waived locked disable passes, got %v", err)
	}
}

func TestCheckOwnerPolicy_LockedDisableWithoutWaiverFails(t *testing.T) {
	t.Parallel()

	cfg := &AppConfig{Path: t.TempDir(), Rules: analyzer.RulesConfig{Disable: []string{"F032"}}}

	err := checkOwnerPolicy(cfg)
	if !errors.Is(err, analyzer.ErrLockedRule) {
		t.Fatalf("want a locked-rule error, got %v", err)
	}
	if !strings.Contains(err.Error(), "F032") {
		t.Errorf("the error must name the rule, got %v", err)
	}
}

func TestCheckOwnerPolicy_AncestorWaiverInheritsToModule(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, analyzer.ConfigFileName), `{
		"rules": {
			"disable": ["D002", "F032"],
			"disable-reasons": {"F032": "catalog render lands with the docs site"}
		},
		"policy": {"owner-waivers": [{"rule": "F032", "reason": "owner accepted 2026-12-01"}]}
	}`)
	module := filepath.Join(root, "services", "api")
	if err := os.MkdirAll(module, 0o700); err != nil {
		t.Fatal(err)
	}

	inherited := analyzer.RulesConfig{
		Disable:        []string{"D002", "F032"},
		DisableReasons: map[string]string{"F032": "catalog render lands with the docs site"},
	}
	if err := checkOwnerPolicy(&AppConfig{Path: module, Rules: inherited}); err != nil {
		t.Fatalf("an ancestor waiver covers the ancestor disable in a module, got %v", err)
	}
}

func TestCheckOwnerPolicy_ViolatingAncestorFails(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, analyzer.ConfigFileName), `{"rules": {"disable": ["S002"]}}`)
	module := filepath.Join(root, "lib")
	if err := os.MkdirAll(module, 0o700); err != nil {
		t.Fatal(err)
	}

	err := checkOwnerPolicy(&AppConfig{Path: module})
	if !errors.Is(err, analyzer.ErrLockedRule) || !strings.Contains(err.Error(), root) {
		t.Fatalf("an ancestor's violation must name the ancestor file, got %v", err)
	}
}

// TestRun_LockedDisableFailsTheLint is the gate contract end to end: a config
// that disables a locked rule makes the lint exit non-zero before any finding
// is reported. NOT parallel: it changes the working directory.
func TestRun_LockedDisableFailsTheLint(t *testing.T) {
	dir := policySampleModule(t)
	writeFile(t, filepath.Join(dir, analyzer.ConfigFileName), `{"rules": {"disable": ["S003"]}}`)

	t.Chdir(dir)

	err := run(context.Background(), loadPolicyConfig(t, dir))
	if !errors.Is(err, analyzer.ErrLockedRule) {
		t.Fatalf("run() must fail on a locked disable, got %v", err)
	}
}

// TestRun_WaivedLockedDisableLints confirms the waiver is the way out.
func TestRun_WaivedLockedDisableLints(t *testing.T) {
	dir := policySampleModule(t)
	writeFile(t, filepath.Join(dir, analyzer.ConfigFileName), "{"+policyWaiverRules+", "+policyWaiverJSON+"}")

	t.Chdir(dir)

	if err := run(context.Background(), loadPolicyConfig(t, dir)); err != nil {
		t.Fatalf("run() with a waived disable must lint, got %v", err)
	}
}

// policySampleModule writes a Go module with no source files and pins the
// environment so it loads standalone.
func policySampleModule(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module policysample\n\ngo 1.27\n")

	t.Setenv("GOWORK", "off")

	return dir
}

// loadPolicyConfig builds the lint configuration the way the command loader
// does for a config in the current working directory.
func loadPolicyConfig(t *testing.T, dir string) *AppConfig {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, analyzer.ConfigFileName))
	if err != nil {
		t.Fatal(err)
	}

	cfg := &AppConfig{Path: dir, Quiet: true}
	if _, err := (JSONCLoader{}).Load(data, cfg); err != nil {
		t.Fatal(err)
	}

	return cfg
}

// TestCheckOwnerPolicy_SubdirectoryTargetDoesNotDoubleMergeRootWaivers is
// the issue 206 regression: linting a monorepo subdirectory, the root config
// is both the effective config (bound from the cwd) and an ancestor of the
// target, so its owner waivers reached the check twice and every one was
// reported as a duplicate. The shared waiver must count once, while a
// genuine duplicate inside one config stays a violation.
func TestCheckOwnerPolicy_SubdirectoryTargetDoesNotDoubleMergeRootWaivers(t *testing.T) {
	t.Parallel()

	root := policyWaiverTree(t)

	// A subdirectory target linted from the root carries the root config's
	// owner waivers in the effective config, and the ancestor walk finds the
	// same config again; the shared waiver must count once.
	target := loadPolicyConfig(t, root)
	target.Path = filepath.Join(root, "internal", "journal", "cqrs")
	if n := waiverDuplicateCount(t, target); n != 0 {
		t.Errorf("subdirectory target reported %d duplicate waivers, want 0", n)
	}

	// The root target, whose config is not its own ancestor, stays clean.
	if err := checkOwnerPolicy(loadPolicyConfig(t, root)); err != nil {
		t.Fatalf("the root target must stay clean, got %v", err)
	}

	// A genuine duplicate, two entries for one rule inside ONE config, is
	// still reported; the ancestor-merge deduplication must not hide it.
	writeFile(t, filepath.Join(root, analyzer.ConfigFileName),
		`{"policy": {"owner-waivers": [{"rule": "F004", "reason": "metrics ship with every process"}, {"rule": "F004", "reason": "a second waiver for the same rule"}]}}`)
	if n := waiverDuplicateCount(t, loadPolicyConfig(t, root)); n == 0 {
		t.Error("two owner waivers for F004 in one config must be reported as a duplicate")
	}
}

// policyWaiverTree builds the scratch tree of the issue's repro: a root
// config waiving two locked rules and a subdirectory package beneath it,
// and returns the root.
func policyWaiverTree(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, analyzer.ConfigFileName), `{"policy": {"owner-waivers": [{"rule": "F004", "reason": "metrics ship with every process"}, {"rule": "F032", "reason": "catalog docs are generated"}]}}`)
	sub := filepath.Join(root, "internal", "journal", "cqrs")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(sub, "go.mod"), "module journalsample/internal/journal/cqrs\n\ngo 1.27\n")
	writeFile(t, filepath.Join(sub, "journal.go"), "package cqrs\n")

	return root
}

// waiverDuplicateCount lists the target's owner-policy violations and counts
// its waiver duplicates, failing the test when the ancestor walk errors.
func waiverDuplicateCount(t *testing.T, cfg *AppConfig) int {
	t.Helper()

	violations, err := policyViolations(cfg)
	if err != nil {
		t.Fatal(err)
	}

	duplicates := 0
	for _, v := range violations {
		if v.Kind == policy.KindWaiverDuplicate {
			duplicates++
		}
	}

	return duplicates
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
