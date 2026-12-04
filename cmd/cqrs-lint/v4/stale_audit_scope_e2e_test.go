package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// staleScopeModule writes a loadable two-package module: one package imports
// go-cqrs-lite (via a replace to the repo, so no network is needed), the
// probe package does NOT and carries a stale //cqrs-lint:ignore(C023)
// directive. Issue #178: that directive used to be invisible to both
// --fail-on-stale-suppressions and doctor --audit-suppressions because the
// audit scope was actx.GoFiles, which the loader fills only from
// cqrs-importing packages. Returns the module dir and the probe file path.
func staleScopeModule(t *testing.T) (dir string, probeFile string) {
	t.Helper()

	repoRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	gomod := `module fixture

go 1.26

require github.com/larsartmann/go-cqrs-lite/event/v4 v4.0.0

replace github.com/larsartmann/go-cqrs-lite/event/v4 => ` + repoRoot + `/event/v4
`

	mainSrc := `package main

import "github.com/larsartmann/go-cqrs-lite/event/v4"

func main() {
	_ = event.New
}
`
	probeSrc := `package probe

// cqrs-lint:ignore(C023) stale on purpose, verification of the gate.

func Probe() {}
`

	dir = t.TempDir()
	probeFile = filepath.Join(dir, "probe", "probe.go")

	files := map[string]string{
		"go.mod":                           gomod,
		"main.go":                          mainSrc,
		filepath.Join("probe", "probe.go"): probeSrc,
	}

	for name, content := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	tidy.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("fixture go mod tidy: %v\n%s", err, out)
	}

	return dir, probeFile
}

// TestLint_FailOnStaleSuppressions_SeesNonCQRSPackages pins issue #178 on the
// lint gate: the stale directive in the probe package (no cqrs import) must
// fail the run even though the analyzer attributes no GoFiles to it. Driven
// through run() directly, the way run_test.go drives lint runs.
func TestLint_FailOnStaleSuppressions_SeesNonCQRSPackages(t *testing.T) {
	dir, _ := staleScopeModule(t)

	t.Setenv("GOWORK", "off")

	cfg := &AppConfig{Path: dir, FailOnStaleSuppressions: true}

	err := run(t.Context(), cfg)
	if !errors.Is(err, errStaleSuppressions) {
		t.Fatalf("stale directive outside cqrs packages must fail the run, got: %v", err)
	}
}

// TestDoctor_AuditSuppressions_CountsNonCQRSPackages pins issue #178 on the
// doctor audit: the probe directive must be counted and listed.
func TestDoctor_AuditSuppressions_CountsNonCQRSPackages(t *testing.T) {
	dir, _ := staleScopeModule(t)
	cli := newTestCLI(t)

	var out string
	out = captureStdout(t, func() {
		if aerr := cli.ExecuteWithArgs(t.Context(), []string{
			"doctor", "--audit-suppressions", "--path", dir,
		}); aerr != nil {
			t.Errorf("doctor --audit-suppressions must succeed, got: %v", aerr)
		}
	})

	if !strings.Contains(out, "C023") {
		t.Errorf("audit must list the probe directive C023, got:\n%s", out)
	}

	if !strings.Contains(out, "probe.go") {
		t.Errorf("audit must name the probe file, got:\n%s", out)
	}
}

// TestDoctor_FailOnStaleSuppressions_FailsForNonCQRSPackages re-uses the JSON
// doctor path so the CI gate variant of the same fix is pinned: the audit
// must be printed AND the doctor must fail.
func TestDoctor_FailOnStaleSuppressions_FailsForNonCQRSPackages(t *testing.T) {
	dir, _ := staleScopeModule(t)
	cli := newTestCLI(t)

	var err error
	out := captureStdout(t, func() {
		err = cli.ExecuteWithArgs(t.Context(), []string{
			"doctor", "--format", "json", "--fail-on-stale-suppressions", "--path", dir,
		})
	})

	if !errors.Is(err, errSuppressionAudit) {
		t.Fatalf("probe directive must fail doctor --fail-on-stale-suppressions, got: %v", err)
	}

	if !strings.Contains(out, `"stale": 1`) {
		t.Errorf("JSON audit must count the probe directive as stale, got:\n%s", out)
	}
}
