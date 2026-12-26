package analyzer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

type errorCodeCase struct {
	code      string
	sentinels []error
	content   string
}

func configReadErrorCases() []errorCodeCase {
	return []errorCodeCase{
		{"cqrs_lint.config_parse_failed", nil, "{"},
		{"cqrs_lint.config_unknown_preset", []error{errUnknownPreset}, `{"preset": "no-such-preset"}`},
		{
			"cqrs_lint.config_invalid_scorecard_waivers",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"waivers": [{"key": "", "reason": "r"}]}}`,
		},
		{
			"cqrs_lint.config_invalid_scorecard_waivers",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"waivers": [{"key": "graph", "reason": "r"}, {"key": "graph", "reason": "r"}]}}`,
		},
		{
			"cqrs_lint.config_invalid_scorecard_waivers",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"waivers": [{"key": "not-a-module", "reason": "r"}]}}`,
		},
		{
			"cqrs_lint.config_invalid_scorecard_waivers",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"waivers": [{"key": "graph", "reason": "  "}]}}`,
		},
		{
			"cqrs_lint.config_invalid_scorecard_waivers",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"waivers": [{"key": "graph", "reason": "r", "reviewed": "31.12.2026"}]}}`,
		},
		{
			"cqrs_lint.config_invalid_module_pins",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"modules": {"not-a-module": true}}}`,
		},
		{
			"cqrs_lint.config_invalid_module_pins",
			[]error{ErrScorecardWaiver},
			`{"scorecard": {"modules": {"graph": false}}}`,
		},
	}
}

func assertConfigRejection(t *testing.T, err error, code string, sentinels []error) {
	t.Helper()

	if got := errorfamily.Code(err); got != code {
		t.Errorf("code = %q, want %q (error: %v)", got, code, err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection (error: %v)", got, err)
	}

	for _, s := range sentinels {
		if !errors.Is(err, s) {
			t.Errorf("error must wrap its sentinel %v, got %v", s, err)
		}
	}
}

func TestErrorCodes_ReadProjectConfig(t *testing.T) {
	t.Parallel()

	for i, tc := range configReadErrorCases() {
		t.Run(fmt.Sprintf("%s/%d", tc.code, i), func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeConfig(t, dir, tc.content)

			_, found, err := ReadProjectConfig(dir)
			if err == nil || !found {
				t.Fatalf("ReadProjectConfig = (found %t, %v), want an error for %s", found, err, tc.code)
			}

			assertConfigRejection(t, err, tc.code, tc.sentinels)
		})
	}
}

func TestErrorCodes_ConfigReadFailed(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ConfigFileName), 0o755); err != nil {
		t.Fatal(err)
	}

	for name, read := range map[string]func(string) (ProjectConfig, bool, error){
		"ReadProjectConfig":       ReadProjectConfig,
		"LoadProjectConfig":       LoadProjectConfig,
		"ReadProjectPolicyConfig": ReadProjectPolicyConfig,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, found, err := read(dir)
			if err == nil || !found {
				t.Fatalf("found %t, err %v: want a read error", found, err)
			}

			assertConfigRejection(t, err, "cqrs_lint.config_read_failed", nil)
		})
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func TestErrorCodes_ConfigDirResolveFailed(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	requireNoError(t, os.Mkdir(gone, 0o755))
	t.Chdir(gone)
	requireNoError(t, os.RemoveAll(gone))

	if _, err := os.Getwd(); err == nil {
		t.Fatal("the working directory must be gone for this path to be reachable")
	}

	_, err := LoadParentRulesConfig(".")
	if err == nil {
		t.Fatal("LoadParentRulesConfig = nil error, want a resolve error")
	}

	assertConfigRejection(t, err, "cqrs_lint.config_dir_resolve_failed", nil)
}

type validatorCase struct {
	code    string
	waivers []ScorecardWaiver
	pins    map[string]bool
}

func validatorCases() []validatorCase {
	return []validatorCase{
		{"cqrs_lint.waiver_empty_key", []ScorecardWaiver{{Key: "", Reason: "r"}}, nil},
		{
			"cqrs_lint.waiver_duplicate_key",
			[]ScorecardWaiver{{Key: "graph", Reason: "r"}, {Key: "graph", Reason: "r"}},
			nil,
		},
		{"cqrs_lint.waiver_unknown_module_key", []ScorecardWaiver{{Key: "not-a-module", Reason: "r"}}, nil},
		{"cqrs_lint.waiver_no_reason", []ScorecardWaiver{{Key: "graph"}}, nil},
		{
			"cqrs_lint.waiver_date_invalid",
			[]ScorecardWaiver{{Key: "graph", Reason: "r", Reviewed: "31.12.2026"}},
			nil,
		},
		{
			"cqrs_lint.waiver_date_invalid",
			[]ScorecardWaiver{{Key: "graph", Reason: "r", Reviewed: "2026-05-01", Until: "2026-01-31"}},
			nil,
		},
		{
			"cqrs_lint.waiver_until_without_reviewed",
			[]ScorecardWaiver{{Key: "graph", Reason: "r", Until: "2026-12-31"}},
			nil,
		},
		{"cqrs_lint.scorecard_pin_unknown_module_key", nil, map[string]bool{"not-a-module": true}},
		{"cqrs_lint.scorecard_pin_false_unsupported", nil, map[string]bool{"graph": false}},
	}
}

func TestErrorCodes_ScorecardWaiverSentinel(t *testing.T) {
	t.Parallel()

	if got := errorfamily.Code(ErrScorecardWaiver); got != "cqrs_lint.waiver_invalid" {
		t.Errorf("code = %q, want cqrs_lint.waiver_invalid", got)
	}

	if got := errorfamily.Classify(ErrScorecardWaiver); got != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection", got)
	}

	if !errors.Is(ErrScorecardWaiver, ErrScorecardWaiver) {
		t.Errorf("sentinel must match itself with errors.Is, got %v", ErrScorecardWaiver)
	}
}

func TestErrorCodes_ScorecardValidators(t *testing.T) {
	t.Parallel()

	for i, tc := range validatorCases() {
		t.Run(fmt.Sprintf("%s/%d", tc.code, i), func(t *testing.T) {
			t.Parallel()

			err := ValidateScorecardWaivers(tc.waivers)
			if tc.waivers == nil {
				err = ValidateScorecardModulePins(tc.pins)
			}

			if err == nil {
				t.Fatalf("validator = nil, want an error for %s", tc.code)
			}

			assertConfigRejection(t, err, tc.code, []error{ErrScorecardWaiver})
		})
	}
}

const lockedDisableConfig = `{"rules": {"disable": ["F004"]}}`

func policyLoaderCases() map[string]struct {
	code string
	load func(string) (PolicySettings, bool, error)
} {
	return map[string]struct {
		code string
		load func(string) (PolicySettings, bool, error)
	}{
		"cqrs_lint.config_policy_violation":    {"cqrs_lint.config_policy_violation", loadPolicySettingsViaLoad},
		"cqrs_lint.scorecard_policy_violation": {"cqrs_lint.scorecard_policy_violation", LoadProjectPolicy},
	}
}

func TestErrorCodes_PolicyWrappers(t *testing.T) {
	t.Parallel()

	for name, tc := range policyLoaderCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeConfig(t, dir, lockedDisableConfig)

			_, found, err := tc.load(dir)
			if err == nil || !found {
				t.Fatalf("found %t, err %v: want a policy violation", found, err)
			}

			if !errors.Is(err, ErrLockedRule) || !strings.Contains(err.Error(), "F004") {
				t.Errorf("the locked-disable cause must stay reachable, got %v", err)
			}

			assertConfigRejection(t, err, tc.code, []error{ErrPolicy, ErrLockedRule})
		})
	}
}

func loadPolicySettingsViaLoad(dir string) (PolicySettings, bool, error) {
	_, found, err := LoadProjectConfig(dir)

	return PolicySettings{}, found, err
}
