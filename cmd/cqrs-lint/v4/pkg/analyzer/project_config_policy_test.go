package analyzer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadProjectConfig_EnforcesPolicy(t *testing.T) {
	t.Parallel()

	if _, _, err := LoadProjectConfig(t.TempDir()); err != nil {
		t.Fatalf("no config file must pass, got %v", err)
	}

	dir := t.TempDir()
	writeConfig(t, dir, `{"rules": {"disable": ["F005"], "disable-reasons": {"F005": "every event is schema v1"}}}`)

	_, _, err := LoadProjectConfig(dir)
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
	module := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(module, 0o700); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadParentRulesConfig(module); !errors.Is(err, ErrLockedRule) {
		t.Fatalf("an ancestor's locked disable must fail the walk, got %v", err)
	}

	if _, found, err := LoadProjectPolicy(root); !found || !errors.Is(err, ErrLockedRule) {
		t.Fatalf("the ancestor itself must fail its own policy check: found=%v err=%v", found, err)
	}

	if _, found, err := LoadProjectPolicy(filepath.Join(root, "empty")); err != nil || found {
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

	twin := PresetDefinitions[PresetLibraryFramework]
	if twin.Rules.Disable == nil || !slices.Equal(twin.Rules.Disable, library.Rules.Disable) ||
		twin.MinSeverity != library.MinSeverity || len(twin.Rules.SeverityOverrides) != len(library.Rules.SeverityOverrides) {
		t.Error("library-framework must be identical to library")
	}
}
