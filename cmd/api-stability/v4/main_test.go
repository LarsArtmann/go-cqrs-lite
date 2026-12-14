package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestEveryGoModDirIsInModulesList asserts that every directory containing a
// go.mod (except examples, integration, the root workspace, and this tool's own
// module) appears in the modules slice. This catches the class of omission
// where a published module ships without its API surface being tracked.
func TestEveryGoModDirIsInModulesList(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")

	// Build a set of tracked module paths for O(1) lookup.
	tracked := make(map[string]struct{}, len(modules))
	for _, m := range modules {
		tracked[m] = struct{}{}
	}

	// Directories that are intentionally excluded from the api-stability gate.
	excluded := map[string]string{
		".":                                      "root workspace go.mod",
		"cmd/api-stability/v4":                   "the api-stability tool itself (circular)",
		"cmd/cqrs-lint/v4/testdata/typedfixture": "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/scanfixture":  "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/busfixture":   "cqrs-lint bus-protocol test fixture (replace-based consumer, not a product module)",
		"integration/v4":                         "workspace-only cross-module tests (published graph not self-contained)",
		"example/getting-started":                "example application",
		"example/mesh-demo":                      "example application",
		"example/goal-shaped-app":                "example application",
		"example/graph-native":                   "example application",
		"example/metaengine-quickstart":          "example application",
		"example/readme-quickstart":              "example application",
		"example/scheduler-engine-status":        "example application",
		"example/scheduler-otel-status":          "example application",
		"example/standard-topology":              "example application",
		"example/taskmanager":                    "example application",
	}

	err := filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}
		// Skip hidden dirs, vendor, and the gitignored build/ scratch tree.
		if isSkippedModuleDir(projectRoot, path, info) {
			return filepath.SkipDir
		}
		// Check for go.mod in this directory.
		if _, err := os.Stat(filepath.Join(path, "go.mod")); os.IsNotExist(err) {
			return nil // no go.mod here, keep walking
		} else if err != nil {
			return err // walk error
		}
		rel, err := filepath.Rel(projectRoot, path)
		if err != nil {
			return err
		}
		if reason, ok := excluded[rel]; ok {
			t.Logf("excluding %s (%s)", rel, reason)

			return nil
		}
		if _, ok := tracked[rel]; !ok {
			t.Errorf("directory %q has a go.mod but is NOT in the modules list in main.go — "+
				"add it to the modules slice so its API surface is tracked", rel)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}
}

// isSkippedModuleDir reports whether a directory is outside the module
// universe: .git, vendor, scratch, any dot-directory, or the repo-root
// build/ tree (gitignored scratch; a probe go.mod left there must not count).
func isSkippedModuleDir(projectRoot, path string, info os.FileInfo) bool {
	name := info.Name()

	return name == ".git" || name == "vendor" || name == "scratch" ||
		path == filepath.Join(projectRoot, "build") ||
		(len(name) > 0 && name[0] == '.' && path != projectRoot)
}

// walkGoModDirs visits every project directory containing a go.mod, applying
// the standard skip set (.git, vendor, dot-directories, the build/ scratch
// tree) and rel-path normalization. Shared by the flake/layers/arch-lint
// consistency tests.
func walkGoModDirs(t *testing.T, projectRoot string, visit func(rel string)) {
	t.Helper()

	err := filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}
		if isSkippedModuleDir(projectRoot, path, info) {
			return filepath.SkipDir
		}
		if _, statErr := os.Stat(filepath.Join(path, "go.mod")); os.IsNotExist(statErr) {
			return nil
		} else if statErr != nil {
			return statErr
		}
		rel, relErr := filepath.Rel(projectRoot, path)
		if relErr != nil {
			return relErr
		}
		visit(rel)

		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}
}

// parseFlakeListSet extracts the quoted strings of a `name = [ ... ];` block
// from flake.nix content.
func parseFlakeListSet(t *testing.T, flake, listName string) map[string]struct{} {
	t.Helper()

	startIdx := strings.Index(flake, listName+" = [")
	if startIdx < 0 {
		t.Fatalf("could not find %q in flake.nix", listName+" = [")
	}
	endIdx := strings.Index(flake[startIdx:], "];")
	if endIdx < 0 {
		t.Fatalf("could not find closing '];' for %s in flake.nix", listName)
	}
	block := flake[startIdx : startIdx+endIdx]

	quoteRe := regexp.MustCompile(`"([^"]+)"`)
	set := make(map[string]struct{})
	for _, m := range quoteRe.FindAllStringSubmatch(block, -1) {
		set[m[1]] = struct{}{}
	}
	if len(set) == 0 {
		t.Fatalf("failed to parse any entries from %s in flake.nix", listName)
	}

	return set
}

// TestEveryGoModDirIsInTestModules asserts that every directory containing a
// go.mod (except examples, the root workspace, and integration) appears in the
// testModules list in flake.nix. This catches the class of omission where a
// module ships without being built, tested, or linted in CI — the exact bug
// that left 8 modules silently untested in the 2026-08-09 session.
func TestEveryGoModDirIsInTestModules(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")

	// Parse testModules from flake.nix (quoted entries of the list block).
	flakeBytes, err := os.ReadFile(filepath.Join(projectRoot, "flake.nix"))
	if err != nil {
		t.Fatalf("read flake.nix: %v", err)
	}
	testModules := parseFlakeListSet(t, string(flakeBytes), "testModules")

	// Directories intentionally excluded (same set as the Nix check-modules app
	// and TestEveryGoModDirIsInModulesList).
	excluded := map[string]string{
		".":                                      "root workspace go.mod",
		"cmd/api-stability/v4":                   "the api-stability tool itself (circular)",
		"cmd/cqrs-lint/v4/testdata/typedfixture": "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/scanfixture":  "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/busfixture":   "cqrs-lint bus-protocol test fixture (replace-based consumer, not a product module)",
		"integration/v4":                         "workspace-only cross-module tests",
		"example/getting-started":                "example application",
		"example/mesh-demo":                      "example application",
		"example/goal-shaped-app":                "example application",
		"example/graph-native":                   "example application",
		"example/metaengine-quickstart":          "example application",
		"example/readme-quickstart":              "example application",
		"example/scheduler-engine-status":        "example application",
		"example/scheduler-otel-status":          "example application",
		"example/standard-topology":              "example application",
		"example/taskmanager":                    "example application",
	}

	walkGoModDirs(t, projectRoot, func(rel string) {
		if reason, ok := excluded[rel]; ok {
			t.Logf("excluding %s (%s)", rel, reason)

			return
		}
		// Check direct match or parent coverage (e.g., event/v4/eventtest
		// is covered by "event" in testModules).
		if _, ok := testModules[rel]; ok {
			return
		}
		for mod := range testModules {
			if strings.HasPrefix(rel, mod+"/") {
				return
			}
		}
		t.Errorf("directory %q has a go.mod but is NOT in testModules in flake.nix — "+
			"add it so CI builds, tests, and lints it", rel)
	})
}

func TestAPISurfaceCheck(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")
	goldenPath := filepath.Join(projectRoot, "docs", "api_surface.txt")

	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		t.Skip("golden file does not exist; run with --update first")
	}

	ctx := context.Background()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Env = os.Environ()
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("API surface check failed:\n%s", out)
	}

	t.Logf("%s", out)
}

// TestToolCompiles is an always-run guard that builds the api-stability tool
// itself. Unlike TestAPISurfaceCheck (which is skipped when the golden is
// missing), this test runs unconditionally and catches compile breakage, e.g.
// a deleted helper function referenced by main.go, before it silently breaks
// every downstream API-surface verification.
func TestToolCompiles(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cmd := exec.CommandContext(ctx, "go", "build", ".")
	cmd.Env = os.Environ()
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("api-stability tool does not compile:\n%s", out)
	}
}

func TestAPISurfaceUpdateIdempotent(t *testing.T) {
	// Serial: writes the golden file. Must not overlap with TestAPISurfaceCheck
	// which reads the golden file concurrently.

	projectRoot := filepath.Join(".", "..", "..", "..")
	goldenPath := filepath.Join(projectRoot, "docs", "api_surface.txt")

	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		t.Skip("golden file does not exist; run with --update first")
	}

	original, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}

	ctx := context.Background()
	cmd := exec.CommandContext(ctx, "go", "run", ".", "--update")
	cmd.Env = os.Environ()
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update run failed: %s\n%s", err, out)
	}

	updated, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read updated golden: %v", err)
	}

	if string(original) != string(updated) {
		t.Errorf("golden file changed after update — API surface is not stable")
		if err := os.WriteFile(goldenPath, original, 0o600); err != nil {
			t.Logf("failed to restore golden: %v", err)
		}
	}
}

// TestTagContentMatchesChangelog verifies that every released version section
// in CHANGELOG.md has at least one corresponding git tag. This catches the
// "updated CHANGELOG but forgot to tag" drift scenario. It also verifies that
// the latest tagged version has a CHANGELOG entry ("tagged but didn't update
// CHANGELOG").
func TestTagContentMatchesChangelog(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")

	changelogBytes, err := os.ReadFile(filepath.Join(projectRoot, "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG: %v", err)
	}

	// Extract all ## [vX.Y.Z] version sections from CHANGELOG.
	versionRe := regexp.MustCompile(`## \[(v\d+\.\d+\.\d+)\]`)
	matches := versionRe.FindAllStringSubmatch(string(changelogBytes), -1)
	if len(matches) == 0 {
		t.Fatal("no version sections found in CHANGELOG.md")
	}

	changelogVersions := make(map[string]bool, len(matches))
	for _, m := range matches {
		changelogVersions[m[1]] = true
	}

	// Get all git tags matching */v* pattern.
	tagCmd := exec.CommandContext(
		context.Background(),
		"git",
		"-C",
		projectRoot,
		"tag",
		"-l",
		"*/v*",
	)
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("git tag list: %v", err)
	}

	// Extract the version suffix from each module tag (e.g., "event/v4.0.4" → "v4.0.4").
	tagVersionRe := regexp.MustCompile(`/((?:v)\d+\.\d+\.\d+)$`)
	taggedVersions := make(map[string]int)
	for line := range strings.SplitSeq(strings.TrimSpace(string(tagOut)), "\n") {
		if line == "" {
			continue
		}
		if m := tagVersionRe.FindStringSubmatch(line); m != nil {
			taggedVersions[m[1]]++
		}
	}

	if len(taggedVersions) == 0 {
		t.Fatal("no module version tags found in git")
	}

	// Every CHANGELOG version must have at least one tag.
	for ver := range changelogVersions {
		if taggedVersions[ver] == 0 {
			t.Errorf("CHANGELOG has ## [%s] but zero git tags at that version — "+
				"did you forget to tag the release?", ver)
		}
	}

	// Train-section threshold (release-tooling tail; recalibrated 2026-10-03):
	// a section that declares its module count ("(N modules: ...)", the
	// per-module version wave convention) is checked against its own
	// declaration — fewer tags than declared cars is an abandoned train.
	// Legacy sections without a declaration keep the flat <5 floor
	// (calibrated 2026-09-25). Either way, <10 logs the aspiration toward
	// full coordinated waves without failing.
	latestChangelogVer := matches[0][1]
	n := taggedVersions[latestChangelogVer]
	declared := declaredModuleCount(string(changelogBytes), latestChangelogVer)
	switch {
	case declared > 0 && n < declared:
		t.Errorf("latest CHANGELOG version %s declares %d modules but has "+
			"only %d tags at that version (the release train left its cars behind)",
			latestChangelogVer, declared, n)
	case declared == 0 && n < 5:
		t.Errorf("latest CHANGELOG version %s has only %d module tags "+
			"(<5 — the release train left its cars behind)",
			latestChangelogVer, n)
	case n < 10:
		t.Logf("NOTE: latest CHANGELOG version %s has %d module tags "+
			"(aspiration >=10 for full coordinated waves; small waves are legal)",
			latestChangelogVer, n)
	}
}

// declaredModuleCount extracts the "(N modules: ...)" declaration from a
// version section, returning 0 for legacy sections that do not declare one.
func declaredModuleCount(changelog, version string) int {
	headerRe := regexp.MustCompile(`## \[` + regexp.QuoteMeta(version) + `\][^\n]*\n`)
	loc := headerRe.FindStringIndex(changelog)
	if loc == nil {
		return 0
	}
	body := changelog[loc[1]:]
	if next := strings.Index(body, "\n## ["); next >= 0 {
		body = body[:next]
	}
	declRe := regexp.MustCompile(`\((\d+) modules?:`)
	d := declRe.FindStringSubmatch(body)
	if d == nil {
		return 0
	}
	n, err := strconv.Atoi(d[1])
	if err != nil {
		return 0
	}

	return n
}

func normalizeLayerKey(key string) string {
	return strings.ReplaceAll(strings.Trim(key, `"`), " / ", "/")
}

// TestExceptionsAreMinimal verifies that every EXCEPTIONS entry in
// scripts/check-module-layers.sh is actually necessary. An exception is dead
// in two cases:
//
//  1. Layer-incompatible: dep_layer <= mod_layer (same/lower-layer deps don't
//     trigger violations).
//  2. Indirect-only: the dep is marked "// indirect" in the module's go.mod.
//     The script's awk filter skips lines containing "//", so the dep never
//     reaches the exception lookup. An indirect-only exception is dead weight
//     AND a trap: if the dep is promoted to direct later, the exception would
//     silently suppress a real layer violation.
//
// This prevents the schema->snapshot, transport/http->testutil, and
// query/command->snapshot class of stale entries.
func TestExceptionsAreMinimal(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")
	scriptPath := filepath.Join(projectRoot, "scripts", "check-module-layers.sh")

	scriptBytes, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read layer check script: %v", err)
	}
	script := string(scriptBytes)

	// Parse LAYER[<mod>]=<number> — skip comment lines.
	layerRe := regexp.MustCompile(`^\s*LAYER\[([^\]]+)\]=(\d+)\s*$`)
	layers := make(map[string]int)
	for line := range strings.SplitSeq(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := layerRe.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[2])
			// Keys are plain module paths (storage/memory, cmd/cqrs-gen). The
			// ReplaceAll is defensive: it keeps parsing correct even if someone
			// reintroduces spaced keys (LAYER[storage / memory]), which the shell
			// coverage check would reject anyway.
			normalizedKey := normalizeLayerKey(m[1])
			layers[normalizedKey] = n
		}
	}
	if len(layers) == 0 {
		t.Fatal("failed to parse any LAYER entries from check-module-layers.sh")
	}

	// Parse EXCEPTIONS[<mod>]="<dep1> <dep2> ..."
	excRe := regexp.MustCompile(`^\s*EXCEPTIONS\[([^\]]+)\]="([^"]+)"`)
	type exception struct {
		module string
		dep    string
		reason string
	}
	var dead []exception
	for line := range strings.SplitSeq(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		m := excRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		module := normalizeLayerKey(m[1])
		modLayer, ok := layers[module]
		if !ok {
			t.Errorf("EXCEPTIONS[%s] references module not in LAYER map", module)

			continue
		}
		for dep := range strings.FieldsSeq(m[2]) {
			depLayer, ok := layers[dep]
			if !ok {
				t.Errorf("EXCEPTIONS[%s] references dep %q not in LAYER map", module, dep)

				continue
			}

			// Case 1: dep_layer <= mod_layer — no violation possible.
			if depLayer <= modLayer {
				dead = append(dead, exception{
					module: module,
					dep:    dep,
					reason: fmt.Sprintf(
						"dep_layer %d <= mod_layer %d — no violation is triggered",
						depLayer, modLayer),
				})

				continue
			}

			// Case 2: dep is indirect-only in module's go.mod — the script's
			// awk filter (line 318: !/\/\//) skips it, so the exception never
			// fires. This is a sleeping trap: if promoted to direct, the
			// exception silently suppresses a real violation.
			gomodPath := filepath.Join(projectRoot, module, "go.mod")
			gomodBytes, err := os.ReadFile(gomodPath)
			if err != nil {
				t.Errorf("EXCEPTIONS[%s] references module with unreadable go.mod: %v", module, err)

				continue
			}
			// Build the import-path prefix for this dep and check if it only
			// appears with // indirect.
			depImportPath := "github.com/larsartmann/go-cqrs-lite/" + dep
			lines := strings.SplitSeq(string(gomodBytes), "\n")
			directFound := false
			for gomodLine := range lines {
				if !strings.Contains(gomodLine, depImportPath) {
					continue
				}
				if !strings.Contains(gomodLine, "// indirect") {
					directFound = true

					break
				}
			}
			if !directFound {
				dead = append(dead, exception{
					module: module,
					dep:    dep,
					reason: fmt.Sprintf(
						"%q is indirect-only in %s/go.mod — the awk filter "+
							"(line 318) skips // lines so this exception never "+
							"fires; it would silently suppress a real violation "+
							"if the dep is promoted to direct",
						dep, module),
				})
			}
		}
	}

	for _, d := range dead {
		t.Errorf("EXCEPTIONS[%s] lists %q — %s; remove this stale exception entry",
			d.module, d.dep, d.reason)
	}
}

// TestLayerScriptKeysMapToModules asserts that every module key referenced by
// scripts/check-module-layers.sh (LAYER keys, DEP_BUDGET keys, EXCEPTIONS keys
// and dep values, TEST_INFRA_MODULES entries) points at a directory containing
// a go.mod. The script silently skips keys whose go.mod is missing, so a
// deleted module quietly drops out of layer and budget enforcement. This test
// catches that drift.
func TestLayerScriptKeysMapToModules(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")
	scriptBytes, err := os.ReadFile(filepath.Join(projectRoot, "scripts", "check-module-layers.sh"))
	if err != nil {
		t.Fatalf("read layer check script: %v", err)
	}

	keyRe := regexp.MustCompile(`^(LAYER|DEP_BUDGET|EXCEPTIONS)\[([^\]]+)\]`)
	excValRe := regexp.MustCompile(`^EXCEPTIONS\[[^\]]+\]="([^"]+)"`)
	infraRe := regexp.MustCompile(`^TEST_INFRA_MODULES="([^"]+)"`)

	keys := make(map[string]struct{})
	for line := range strings.SplitSeq(string(scriptBytes), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if m := keyRe.FindStringSubmatch(line); m != nil {
			keys[normalizeLayerKey(m[2])] = struct{}{}
		}
		if m := excValRe.FindStringSubmatch(line); m != nil {
			for dep := range strings.FieldsSeq(m[1]) {
				keys[dep] = struct{}{}
			}
		}
		if m := infraRe.FindStringSubmatch(line); m != nil {
			for mod := range strings.FieldsSeq(m[1]) {
				keys[mod] = struct{}{}
			}
		}
	}
	if len(keys) == 0 {
		t.Fatal("failed to parse any module keys from check-module-layers.sh")
	}

	for key := range keys {
		if _, err := os.Stat(filepath.Join(projectRoot, key, "go.mod")); os.IsNotExist(err) {
			t.Errorf("check-module-layers.sh references %q but %s/go.mod does not exist; "+
				"remove the stale entry (module deleted, or it is a package inside a "+
				"module and needs no LAYER/DEP_BUDGET entry)", key, key)
		} else if err != nil {
			t.Fatalf("stat %s/go.mod: %v", key, err)
		}
	}
}

// TestEveryModuleHasLayerEntry asserts the reverse direction of
// TestLayerScriptKeysMapToModules: every directory containing a go.mod (except
// test-infra modules, examples, integration, and the root workspace) has a
// LAYER[...] entry in scripts/check-module-layers.sh. A module without a LAYER
// key silently skips cross-module layer enforcement — the script never errors
// on a module it simply does not know about.
func TestEveryModuleHasLayerEntry(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")
	scriptBytes, err := os.ReadFile(filepath.Join(projectRoot, "scripts", "check-module-layers.sh"))
	if err != nil {
		t.Fatalf("read layer check script: %v", err)
	}

	layerKeys := make(map[string]struct{})
	infra := make(map[string]struct{})
	layerRe := regexp.MustCompile(`^LAYER\[([^\]]+)\]`)
	infraRe := regexp.MustCompile(`^TEST_INFRA_MODULES="([^"]+)"`)

	for line := range strings.SplitSeq(string(scriptBytes), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if m := layerRe.FindStringSubmatch(line); m != nil {
			layerKeys[normalizeLayerKey(m[1])] = struct{}{}
		}
		if m := infraRe.FindStringSubmatch(line); m != nil {
			for mod := range strings.FieldsSeq(m[1]) {
				infra[mod] = struct{}{}
			}
		}
	}
	if len(layerKeys) == 0 {
		t.Fatal("failed to parse any LAYER keys from check-module-layers.sh")
	}

	excluded := map[string]bool{
		".":              true, // root workspace go.mod
		"integration/v4": true, // workspace-only cross-module tests
	}

	walkGoModDirs(t, projectRoot, func(rel string) {
		if excluded[rel] {
			return
		}
		if _, isInfra := infra[rel]; isInfra {
			return
		}
		if strings.HasPrefix(rel, "example/") {
			return
		}
		if _, ok := layerKeys[rel]; !ok {
			t.Errorf("module %q has a go.mod but no LAYER entry in check-module-layers.sh — "+
				"it silently skips layer enforcement; add LAYER[%s]=<tier>", rel, rel)
		}
	})
}

// TestGoArchLintConfigsAreValid verifies that every .go-arch-lint.yml in the
// repo is well-formed: contains version/components/deps sections, and every
// component's `in:` path resolves to a real directory. This prevents stale
// configs after package renames or deletions.
func TestGoArchLintConfigsAreValid(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")

	var configs []string
	err := filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			if info.Name() == ".go-arch-lint.yml" {
				configs = append(configs, path)
			}

			return nil
		}
		name := info.Name()
		if name == ".git" || name == "vendor" {
			return filepath.SkipDir
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}
	if len(configs) == 0 {
		t.Fatal("no .go-arch-lint.yml files found — expected at least the root config")
	}

	inRe := regexp.MustCompile(`in:\s+(\S+)`)

	for _, cfgPath := range configs {
		rel, _ := filepath.Rel(projectRoot, cfgPath)
		raw, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Errorf("%s: read failed: %v", rel, err)

			continue
		}
		content := string(raw)

		if !strings.Contains(content, "version:") {
			t.Errorf("%s: missing 'version:' section", rel)
		}
		if !strings.Contains(content, "components:") {
			t.Errorf("%s: missing 'components:' section", rel)
		}
		if !strings.Contains(content, "deps:") {
			t.Errorf("%s: missing 'deps:' section", rel)
		}

		// Extract and validate every `in: <path>` component path.
		moduleDir := filepath.Dir(cfgPath)
		for _, m := range inRe.FindAllStringSubmatch(content, -1) {
			inPath := strings.TrimSpace(m[1])
			// Strip go-arch-lint glob suffixes (e.g., "event/**" → "event").
			globIdx := strings.Index(inPath, "/**")
			if globIdx >= 0 {
				inPath = inPath[:globIdx]
			}
			if inPath == "" {
				continue
			}
			fullPath := filepath.Join(moduleDir, inPath)
			if info, err := os.Stat(fullPath); err != nil || !info.IsDir() {
				t.Errorf("%s: component path %q does not resolve to a directory (%s)",
					rel, m[1], fullPath)
			}
		}
	}
}

// TestMultiPackageModulesHaveArchLintConfig verifies that every Go module with
// 3+ production packages (directories with non-test .go files) has a
// .go-arch-lint.yml. This prevents the intra-module enforcement gap from
// recurring as new packages are added to a module.
func TestMultiPackageModulesHaveArchLintConfig(t *testing.T) {
	t.Parallel()

	projectRoot := filepath.Join(".", "..", "..", "..")

	excluded := map[string]string{
		".":                             "root workspace go.mod",
		"cmd/api-stability/v4":          "this tool itself",
		"integration/v4":                "workspace-only cross-module tests",
		"example/getting-started":       "example application",
		"example/mesh-demo":             "example application",
		"example/goal-shaped-app":       "example application",
		"example/graph-native":          "example application",
		"example/metaengine-quickstart": "example application",
		"example/readme-quickstart":     "example application",
		"example/standard-topology":     "example application",
		"example/taskmanager":           "example application",
	}

	walkGoModDirs(t, projectRoot, func(rel string) {
		if reason, ok := excluded[rel]; ok {
			t.Logf("excluding %s (%s)", rel, reason)

			return
		}

		if pkgDirs := countProductionPackages(filepath.Join(projectRoot, rel)); pkgDirs >= 3 {
			if _, err := os.Stat(
				filepath.Join(projectRoot, rel, ".go-arch-lint.yml"),
			); os.IsNotExist(
				err,
			) {
				t.Errorf("module %s has %d production packages but no .go-arch-lint.yml — "+
					"add one to enforce intra-module package dependencies", rel, pkgDirs)
			}
		}
	})
}

// countProductionPackages counts a module's production packages: distinct
// directories with non-test .go files, excluding testdata and any nested
// module's subtree.
func countProductionPackages(moduleDir string) int {
	// Find nested go.mod directories to exclude from package count.
	nestedMods := make(map[string]bool)
	_ = filepath.Walk(moduleDir, func(sub string, subInfo os.FileInfo, subErr error) error {
		if subErr != nil {
			return subErr
		}
		if sub == moduleDir {
			return nil
		}
		if _, e := os.Stat(filepath.Join(sub, "go.mod")); e == nil {
			nestedMods[sub] = true
		}

		return nil
	})

	pkgDirs := make(map[string]bool)
	_ = filepath.Walk(moduleDir, func(sub string, subInfo os.FileInfo, subErr error) error {
		if subErr != nil {
			return subErr
		}
		if subInfo.IsDir() {
			return nil
		}
		name := subInfo.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		if strings.Contains(sub, "/testdata/") {
			return nil
		}
		// Skip files inside nested modules.
		for nested := range nestedMods {
			if strings.HasPrefix(sub, nested+"/") {
				return nil
			}
		}
		pkgDirs[filepath.Dir(sub)] = true

		return nil
	})

	return len(pkgDirs)
}

// TestEveryModuleGoSumIsTidy runs `go mod tidy -diff` (GOWORK=off, no-write)
// in every module directory and fails on any go.mod/go.sum drift. This pins
// the missing-go.sum-hash class as a repo-level fact: a go.mod edited without
// its go.sum update builds fine under a warm module cache but breaks every
// cold-cache consumer or CI leg (the pgx v5.11.0 `/go.mod` hash class, found
// live 2026-09-11). `nix run .#check-modsums` runs the same gate as a flake
// app; this test extends coverage to plain per-module `go test` runs.
//
// Skipped under -short (the sweep costs minutes on a cold module cache);
// the fast loops keep the check via `nix run .#verify` (check-modsums leg).
func TestEveryModuleGoSumIsTidy(t *testing.T) {
	if testing.Short() {
		t.Skip("modsum sweep skipped in -short; run nix run .#check-modsums for the fast path")
	}

	projectRoot := filepath.Join(".", "..", "..", "..")

	// Same exclusion set as TestEveryGoModDirIsInModulesList.
	excluded := map[string]string{
		".":                                      "root workspace go.mod",
		"cmd/api-stability/v4":                   "the api-stability tool itself (circular)",
		"cmd/cqrs-lint/v4/testdata/typedfixture": "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/scanfixture":  "cqrs-lint typed-path test fixture (replace-based consumer, not a product module)",
		"cmd/cqrs-lint/v4/testdata/busfixture":   "cqrs-lint bus-protocol test fixture (replace-based consumer, not a product module)",
		"integration/v4":                         "workspace-only cross-module tests (published graph not self-contained)",
		"example/getting-started":                "example application",
		"example/mesh-demo":                      "example application",
		"example/goal-shaped-app":                "example application",
		"example/graph-native":                   "example application",
		"example/metaengine-quickstart":          "example application",
		"example/readme-quickstart":              "example application",
		"example/scheduler-engine-status":        "example application",
		"example/scheduler-otel-status":          "example application",
		"example/standard-topology":              "example application",
		"example/taskmanager":                    "example application",
	}

	goworkOff := append(os.Environ(), "GOWORK=off")

	err := filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}
		name := info.Name()
		if name == ".git" || name == "vendor" || name == "scratch" ||
			(len(name) > 0 && name[0] == '.' && path != projectRoot) {
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(path, "go.mod")); os.IsNotExist(err) {
			return nil
		} else if err != nil {
			return err
		}
		rel, err := filepath.Rel(projectRoot, path)
		if err != nil {
			return err
		}
		if reason, ok := excluded[rel]; ok {
			t.Logf("excluding %s (%s)", rel, reason)

			return nil
		}

		cmd := exec.Command("go", "mod", "tidy", "-diff")
		cmd.Dir = filepath.Join(projectRoot, rel)
		cmd.Env = goworkOff
		if out, cmdErr := cmd.CombinedOutput(); cmdErr != nil {
			t.Errorf("module %s: go.mod/go.sum not tidy (cold-cache builds will fail); "+
				"run GOWORK=off go mod tidy in that module and commit both files. Output:\n%s",
				rel, out)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}
}
