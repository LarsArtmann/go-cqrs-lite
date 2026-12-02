package analyzer

import (
	"errors"
	"os"
	"slices"
	"testing"
)

// violatingConfig disables two locked rules without a waiver and records a
// refused reason: three violations, so the all-violations readers have
// something to list where CheckPolicy reports the first.
const violatingConfig = `{
	"rules": {
		"disable": ["F005", "S003"],
		"disable-reasons": {"F005": "everything is schema v1"}
	}
}`

// TestReadProjectConfig_ReturnsViolatingConfig pins the point of the reader:
// LoadProjectConfig refuses this config, ReadProjectConfig hands it back.
func TestReadProjectConfig_ReturnsViolatingConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeConfig(t, dir, violatingConfig)

	if _, _, err := LoadProjectConfig(dir); !errors.Is(err, ErrPolicy) {
		t.Fatalf("LoadProjectConfig must refuse the config, got %v", err)
	}

	cfg, found, err := ReadProjectConfig(dir)
	if err != nil || !found {
		t.Fatalf("ReadProjectConfig = found %v, err %v; want the config and no error", found, err)
	}
	if !slices.Contains(cfg.Rules.Disable, "F005") || !slices.Contains(cfg.Rules.Disable, "S003") {
		t.Errorf("the returned config must keep both disables, got %v", cfg.Rules.Disable)
	}
}

// TestReadProjectConfig_NoConfigFile pins the missing-file contract.
func TestReadProjectConfig_NoConfigFile(t *testing.T) {
	t.Parallel()

	if _, found, err := ReadProjectConfig(t.TempDir()); found || err != nil {
		t.Errorf("ReadProjectConfig on a dir without a config = found %v, err %v; want false, nil", found, err)
	}
}

// TestReadProjectPolicyConfig_QuiietRead pins the quiet reader: the same
// config comes back with no policy check and no rule-key warning, and a
// missing file reports found=false.
func TestReadProjectPolicyConfig_QuietRead(t *testing.T) {
	t.Parallel()

	cfg, found, err := ReadProjectPolicyConfig(t.TempDir())
	if found || err != nil {
		t.Fatalf("no config file: found %v, err %v; want false, nil", found, err)
	}

	dir := t.TempDir()
	writeConfig(t, dir, violatingConfig)

	cfg, found, err = ReadProjectPolicyConfig(dir)
	if err != nil || !found {
		t.Fatalf("ReadProjectPolicyConfig = found %v, err %v; want the config and no error", found, err)
	}
	if violations := cfg.PolicyViolations(); len(violations) == 0 {
		t.Fatal("the quietly read config must still list its violations through PolicyViolations")
	}
}

// TestPolicyViolations_ListsEveryViolation pins the all-violations view and
// its error sentinels: every locked disable and the refused reason appear,
// and each violation matches the sentinel its class belongs to.
func TestPolicyViolations_ListsEveryViolation(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeConfig(t, dir, violatingConfig)

	cfg, _, err := ReadProjectConfig(dir)
	if err != nil {
		t.Fatal(err)
	}

	violations := cfg.PolicyViolations()
	if len(violations) != 3 {
		t.Fatalf(
			"got %d violations, want 3 (two locked disables, one refused reason):\n%v",
			len(violations),
			violations,
		)
	}

	var locked, refused int
	for _, v := range violations {
		switch {
		case errors.Is(v, ErrLockedRule):
			locked++
		case errors.Is(v, ErrRefusedReason):
			refused++
		}
		if !errors.Is(v, ErrPolicy) {
			t.Errorf("violation %v must match ErrPolicy", v)
		}
	}
	if locked != 2 || refused != 1 {
		t.Errorf("got %d locked and %d refused violations, want 2 and 1", locked, refused)
	}

	if err := cfg.CheckPolicy(); !errors.Is(err, ErrRefusedReason) || !errors.Is(err, ErrLockedRule) {
		t.Errorf("CheckPolicy must join every violation, got %v", err)
	}
}

// TestLoadProjectPolicy_ValidatesAncestorStructure pins the stricter
// ancestor read: a structurally invalid ancestor config is an error, not a
// silent skip.
func TestLoadProjectPolicy_ValidatesAncestorStructure(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeConfig(t, dir, `{"preset": "no-such-preset"}`)

	if _, found, err := LoadProjectPolicy(dir); !found || err == nil {
		t.Errorf("an unknown preset in an ancestor config must be an error, got found %v, err %v", found, err)
	}
	if err := os.Remove(dir + string(os.PathSeparator) + ConfigFileName); err != nil {
		t.Fatal(err)
	}
	if _, found, err := LoadProjectPolicy(dir); found || err != nil {
		t.Errorf("no config file: found %v, err %v; want false, nil", found, err)
	}
}
