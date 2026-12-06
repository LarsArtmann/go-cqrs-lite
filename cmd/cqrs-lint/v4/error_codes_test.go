package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/suppression"
)

const staleDirectiveSource = "package other\n\n//cqrs-lint:ignore(D003)\nfunc nothing() {}\n"

func assertCode(t *testing.T, err error, code string, family errorfamily.Family) {
	t.Helper()

	if err == nil {
		t.Fatalf("want error with code %s, got nil", code)
	}

	if got := errorfamily.Code(err); got != code {
		t.Errorf("code = %q, want %q (err: %v)", got, code, err)
	}

	if got := errorfamily.Classify(err); got != family {
		t.Errorf("family = %v, want %v (err: %v)", got, family, err)
	}
}

func chainHasCode(err error, code string) bool {
	if err == nil {
		return false
	}

	if errorfamily.Code(err) == code {
		return true
	}

	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, child := range joined.Unwrap() {
			if chainHasCode(child, code) {
				return true
			}
		}

		return false
	}

	return chainHasCode(errors.Unwrap(err), code)
}

func TestErrorCodes(t *testing.T) {
	t.Run("main", testErrorCodesMain)
	t.Run("run", testErrorCodesRun)
	t.Run("run/scope", testErrorCodesScope)
	t.Run("doctor_audit", testErrorCodesDoctorAudit)
	t.Run("policy_command", testErrorCodesPolicyCommand)
	t.Run("policy_check", testErrorCodesPolicyCheck)
	t.Run("scorecard_command", testErrorCodesScorecardCommand)
	t.Run("scorecard_command/direct", testErrorCodesScorecardDirect)
	t.Run("deleted_cwd", testErrorCodesDeletedCwd)
}

func testErrorCodesMain(t *testing.T) {
	t.Parallel()

	findings := []finding.Finding{{Severity: finding.SeverityError}}
	err := shouldExitWithError(&AppConfig{}, findings)
	assertCode(t, err, "cqrs_lint.findings_with_errors", errorfamily.Rejection)

	if !errors.Is(err, errFindingsWithErrors) {
		t.Errorf("errors.Is(errFindingsWithErrors) = false for %v", err)
	}

	if advisory := shouldExitWithError(&AppConfig{FPSuspects: true}, findings); advisory != nil {
		t.Errorf("advisory mode must not fail, got %v", advisory)
	}
}

func testErrorCodesRun(t *testing.T) {
	runErr := func(cfg *AppConfig) error {
		cfg.Path = "."
		cfg.Quiet = true

		return run(context.Background(), cfg)
	}

	err := runErr(&AppConfig{MinConfidence: "bogus"})
	assertCode(t, err, "cqrs_lint.invalid_min_confidence", errorfamily.Rejection)

	err = withClosedStdout(t, func() error { return runErr(&AppConfig{Format: "sarif"}) })
	assertCode(t, err, "cqrs_lint.output_findings", errorfamily.Infrastructure)

	err = handleLoadErrors(&AppConfig{Quiet: true}, &analyzer.AnalysisContext{})
	assertCode(t, err, "cqrs_lint.nothing_to_lint", errorfamily.Rejection)

	if !errors.Is(err, errAbortClean) {
		t.Errorf("errors.Is(errAbortClean) = false for %v", err)
	}
}

func liveDirective(t *testing.T, actx *analyzer.AnalysisContext) suppression.SuppressionAuditEntry {
	t.Helper()

	for _, gf := range actx.GoFiles {
		if filepath.Base(gf.Path) == "svc.go" {
			return suppression.SuppressionAuditEntry{
				File: gf.Path, Line: 7, Rule: "D006", Status: suppression.AuditStale,
			}
		}
	}

	t.Fatal("fixture must contain svc.go")

	return suppression.SuppressionAuditEntry{}
}

func withClosedStdout(t *testing.T, fn func() error) error {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	saved := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = saved; _ = r.Close() }()

	_ = w.Close()

	return fn()
}

func testErrorCodesScope(t *testing.T) {
	t.Parallel()

	_, err := buildContextForScope("bogus", ".")
	assertCode(t, err, "cqrs_lint.invalid_scope_value", errorfamily.Rejection)

	if !errors.Is(err, errInvalidScope) {
		t.Errorf("errors.Is(errInvalidScope) = false for %v", err)
	}

	assertCode(t, errInvalidScope, "cqrs_lint.invalid_scope", errorfamily.Rejection)
}

func testErrorCodesDoctorAudit(t *testing.T) {
	staleActx, cleanup := analyzer.BuildContextFromTempFiles(t, map[string]string{"stale.go": staleDirectiveSource})
	defer cleanup()

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := &AppConfig{}

	_, err := computeSuppressionAudit(canceled, cfg, staleActx)
	assertCode(t, err, "cqrs_lint.suppression_audit_pipeline", errorfamily.Infrastructure)

	liveActx, liveCleanup := analyzer.BuildContextFromTempFiles(t, map[string]string{"svc.go": pruneVerifySources})
	defer liveCleanup()
	removed := []suppression.SuppressionAuditEntry{liveDirective(t, liveActx)}

	err = verifyPruneRemovedNothingLive(canceled, cfg, liveActx, removed)
	assertCode(t, err, "cqrs_lint.suppression_audit_prune_verify_rerun", errorfamily.Infrastructure)

	err = verifyPruneRemovedNothingLive(context.Background(), cfg, liveActx, removed)
	assertCode(t, err, "cqrs_lint.pruned_suppressions_still_live", errorfamily.Rejection)

	if !errors.Is(err, errSuppressionAudit) {
		t.Errorf("errors.Is(errSuppressionAudit) = false for %v", err)
	}

	err = failOnStaleSuppressions(context.Background(), cfg, staleActx)
	assertCode(t, err, "cqrs_lint.stale_suppressions_found_doctor", errorfamily.Rejection)

	result, _, err := runPipeline(context.Background(), cfg, rules.RegisterAll(staleActx))
	if err != nil {
		t.Fatalf("runPipeline: %v", err)
	}

	err = failRunOnStaleSuppressions(staleActx, result)
	assertCode(t, err, "cqrs_lint.stale_suppressions_found", errorfamily.Rejection)

	if !errors.Is(err, errStaleSuppressions) {
		t.Errorf("errors.Is(errStaleSuppressions) = false for %v", err)
	}
}

func testErrorCodesPolicyCommand(t *testing.T) {
	const violating = `{"rules": {"disable": ["F004"]}}`
	const count = "cqrs_lint.policy_command_violation_count"
	const sentinel = "cqrs_lint.policy_command_violations"

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			out, err := runPolicyFormat(t, format, violating)
			assertCode(t, err, count, errorfamily.Rejection)

			if !errors.Is(err, errPolicyViolations) || !chainHasCode(err, sentinel) {
				t.Errorf("the count must wrap the violations sentinel, got %v", err)
			}

			if !strings.Contains(out, "F004") {
				t.Errorf("the %s report must name the violation, got %q", format, out)
			}
		})
	}

	err := runCLI(t, newTestCLI(t), []string{"policy", "--path", tempDirWithConfig(t, "{not json")})
	assertCode(t, err, "cqrs_lint.policy_command_load_config", errorfamily.Infrastructure)
}

func runPolicyFormat(t *testing.T, format, config string) (string, error) {
	t.Helper()

	cli := newTestCLI(t)
	var err error
	args := []string{"policy", "--path", tempDirWithConfig(t, config), "--format", format}
	out := captureStdout(t, func() { err = cli.ExecuteWithArgs(context.Background(), args) })

	return out, err
}

func testErrorCodesPolicyCheck(t *testing.T) {
	root := tempDirWithConfig(t, `{"rules": {"disable": ["F004"]}}`)
	target := filepath.Join(root, "services", "api")
	mkdirAll(t, target)

	err := checkOwnerPolicy(&AppConfig{Path: target})
	assertCode(t, err, "cqrs_lint.policy_check_violations", errorfamily.Orchestration)

	if !chainHasCode(err, "cqrs_lint.policy_check_ancestor_violation") {
		t.Errorf("the joined error must carry the ancestor violation, got %v", err)
	}

	clean := &AppConfig{Path: tempDirWithConfig(t, `{"rules": {"disable": ["A009"]}}`)}
	if err := checkOwnerPolicy(clean); err != nil {
		t.Errorf("a clean config must pass the owner policy, got %v", err)
	}

	unreadable := t.TempDir()
	mkdirAll(t, filepath.Join(unreadable, ".cqrs-lint.json", "x"))
	noop := func(string, analyzer.ProjectConfig, bool) error { return nil }

	err = forEachAncestorConfig(filepath.Join(unreadable, "sub"), noop)
	assertCode(t, err, "cqrs_lint.policy_check_read_ancestor_config", errorfamily.Infrastructure)
}

func testErrorCodesScorecardCommand(t *testing.T) {
	const gateCode = "cqrs_lint.scorecard_command_below_threshold_gate"
	const baseCode = "cqrs_lint.scorecard_command_below_threshold"

	err := runCLI(t, newTestCLI(t), []string{"scorecard", "--path", tempDirWithConfig(t, "{not json")})
	assertCode(t, err, "cqrs_lint.scorecard_command_preset", errorfamily.Rejection)

	err = runCLI(t, newTestCLI(t), []string{"scorecard", "--path", t.TempDir(), "--scorecard-threshold", "100"})
	assertCode(t, err, gateCode, errorfamily.Rejection)

	if !chainHasCode(err, baseCode) || !errors.Is(err, errScorecardBelowThreshold) {
		t.Errorf("the gate must wrap the threshold sentinel, got %v", err)
	}
}

func testErrorCodesScorecardDirect(t *testing.T) {
	actx, err := analyzer.BuildContext(t.TempDir())
	if err != nil {
		t.Fatalf("BuildContext on an empty dir: %v", err)
	}

	base := func() *AppConfig { return &AppConfig{Path: t.TempDir(), Format: "json"} }

	cfg := base()
	cfg.ScorecardSettings.Waivers = []analyzer.ScorecardWaiver{{Key: "bogus", Reason: "r"}}
	err = runScorecard(context.Background(), cfg, actx, 0)
	assertCode(t, err, "cqrs_lint.scorecard_command_compute", errorfamily.Rejection)

	cfg = base()
	cfg.ScorecardSettings.Modules = map[string]bool{"bogus": true}
	err = runScorecard(context.Background(), cfg, actx, 0)
	assertCode(t, err, "cqrs_lint.scorecard_command_module_pins_apply", errorfamily.Rejection)

	err = runScorecard(
		context.Background(),
		&AppConfig{Path: tempDirWithConfig(t, "{not json"), Format: "json"},
		actx,
		0,
	)
	assertCode(t, err, "cqrs_lint.scorecard_command_module_pins", errorfamily.Rejection)
}

func testErrorCodesDeletedCwd(t *testing.T) {
	cases := []struct {
		name string
		code string
		call func(t *testing.T) error
	}{
		{
			"policy_check_resolve_path", "cqrs_lint.policy_check_resolve_path",
			func(*testing.T) error {
				return forEachAncestorConfig("rel", func(string, analyzer.ProjectConfig, bool) error {
					return nil
				})
			},
		},
		{
			"run_load_packages", "cqrs_lint.load_packages",
			func(*testing.T) error { return run(context.Background(), &AppConfig{Path: "rel", Quiet: true}) },
		},
		{
			"scorecard_command_load_packages", "cqrs_lint.scorecard_command_load_packages",
			func(t *testing.T) error { return runCLI(t, newTestCLI(t), []string{"scorecard", "--path", "rel"}) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deleteCwd(t)
			assertCode(t, tc.call(t), tc.code, errorfamily.Infrastructure)
		})
	}
}

func mkdirAll(t *testing.T, dir string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
}

func deleteCwd(t *testing.T) {
	t.Helper()

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o700); err != nil {
		t.Fatal(err)
	}

	t.Chdir(gone)

	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.Chdir(old) })
}
