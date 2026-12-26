package rules_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules"
)

// TestIntegration_Taskmanager runs all rules against the example/taskmanager project
// and verifies that findings are produced and the pipeline doesn't crash.
func TestIntegration_Taskmanager(t *testing.T) {
	t.Parallel()

	projectRoot := findProjectRoot(t)
	tmPath := filepath.Join(projectRoot, "example", "taskmanager")

	actx, err := analyzer.BuildContext(tmPath)
	if err != nil {
		t.Fatalf("BuildContext(%s): %v", tmPath, err)
	}

	if len(actx.GoFiles) == 0 {
		t.Skip("no Go files found in taskmanager example (may not be in workspace)")
	}

	detectors := rules.RegisterAll(actx)
	if len(detectors) == 0 {
		t.Fatal("expected at least one detector registered")
	}

	totalFindings := 0
	for _, det := range detectors {
		findings, err := det.Detect(t.Context())
		if err != nil {
			t.Errorf("detector %s: %v", det.Name(), err)

			continue
		}
		totalFindings += len(findings)
	}

	if totalFindings == 0 {
		t.Log(
			"no findings — taskmanager may be very clean, or detectors may not match its patterns",
		)
	}

	t.Logf("ran %d detectors, found %d total findings", len(detectors), totalFindings)
}

// taskmanagerGoldenProfile is the expected finding profile for example/taskmanager.
// It pins the rule→count map so that any change in finding behavior (new FP,
// lost detection, count drift) is caught as a test failure.
// Update with CQRS_LINT_UPDATE_GOLDEN=1 go test -run TestIntegration_TaskmanagerExpectedFindings ./pkg/rules/.
var taskmanagerGoldenProfile = map[string]int{
	// A032: 2 since the 2026-10-11 waves — taskmanager modernized at its
	// boundaries (NewAssigneeID in http.go, branching-flow:ignore on the
	// AssignmentJob wire form), so three plain-string fields became branded.
	"A032": 2,
	"B004": 1,
	"B005": 1,
	// B032: 12 since 2026-11-26 — the rule landed 2026-11-25 (28db93fe7)
	// after this profile was pinned and while this test still skipped; the
	// 12 non-test command.New calls carry no tracing option, which is the
	// rule's real pattern.
	"B032": 12,
	// C009: 3 since 2026-10-12 — the bare `Must` helper exemption (issue #64,
	// commit 46187d98a) silences taskmanager's generic Must[T]; the raw
	// detector count is must.go:23 plus the two features.go panics (their
	// //cqrs-lint:ignore comments apply at CLI level, not detector level).
	"C009": 3,
	"C013": 1,
	"C015": 1,
	"C023": 6,
	"C026": 2,
	// C044 left the golden 2026-11-03: the rule's first real catch healed the
	// three taskmanager leaks it had pinned (two event payloads + one HTTP
	// JSON id now use .Get()), and the strengthening (nested whitelist,
	// marker check) added no new findings there. It fired 3 since the C044
	// wave (2026-10-24, b78476219) — which landed without a golden update.
	// Zero-fire entries cannot live here: the LOST check below reads absence
	// from byRule as regression.
	"D013": 1,
	"E003": 1,
	"E014": 1,
	// E026: 1 since 2026-12-26 — the rule landed in the semantic-rules wave
	// with 2 (handlePatchTask, handleTaskSubresource); the return-aware path
	// count removed handleTaskSubresource, whose second dispatch sits behind
	// an early return (one command per request). handlePatchTask runs three
	// dispatch sites on one path, which is the rule's real pattern.
	"E026": 1,
	// 2026-12-23, conversion-constant resolution: the scanner now resolves
	// `const evt = event.Type("x")`, so taskmanager's eleven emissions are
	// analyzed for the first time and the catalog coaching became visible
	// (the example registers no catalog): E004 per emitted type, B026 (no
	// catalog import), F002, F005, F008. All INFO and all true.
	"B026": 1,
	"E004": 11,
	"F002": 1,
	"F005": 1,
	"F008": 1,
	"F004": 1,
	"F009": 1,
	"F013": 1,
	"F021": 2,
	// F026 left the golden 2026-11-06 (issue #115): the rule now coaches only
	// CURSOR-paginated scans, and taskmanager's api_list_tasks is a one-shot
	// filtered Scan — a prefetch cache would pay its doubled fetch for no
	// benefit there, so the finding was a false positive, not a regression.
	"F028": 1,
	"F031": 1,
	// F032: 1 since 2026-11-03 — taskmanager is a real consumer using
	// system+metaengine with no catalog/systemcatalog import, so the
	// mandatory-documentation rule fires exactly once (anchored at the first
	// library import). Wiring systemcatalog into the example is rowed in the
	// backlog; until then this pin records honest detector behavior.
	"F032": 1,
	"S010": 1,
	// V003 left the profile 2026-11-26: since issue #129 the rule resolves
	// "latest" from the module proxy and stays silent in test binaries
	// (latestMinorFromProxy), so its rows can no longer be produced here.
	// V006 (divergent-module-pins) intentionally absent: the 2026-10-03
	// per-module-tags rework fires only on the SAME module pinned to
	// different versions across MULTIPLE go.mod files; taskmanager is a
	// single-module project, so it can never fire here. Cross-file
	// divergence coverage lives in v002_v006_test.go.
}

// TestIntegration_TaskmanagerExpectedFindings runs all rules against example/taskmanager
// and verifies the end-to-end finding profile matches a golden snapshot.
// Catches regressions: new false positives, lost detections, and count drift.
// No critical-severity findings or detector errors are allowed.
func TestIntegration_TaskmanagerExpectedFindings(t *testing.T) {
	t.Parallel()

	projectRoot := findProjectRoot(t)
	tmPath := filepath.Join(projectRoot, "example", "taskmanager")

	actx, err := analyzer.BuildContext(tmPath)
	if err != nil {
		t.Fatalf("BuildContext(%s): %v", tmPath, err)
	}

	if len(actx.GoFiles) == 0 {
		t.Fatalf("no Go files found in taskmanager example at %s — the profile gate cannot run", tmPath)
	}

	detectors := rules.RegisterAll(actx)

	byRule := make(map[string]int)

	for _, det := range detectors {
		findings, detErr := det.Detect(t.Context())
		if detErr != nil {
			t.Errorf("detector %s returned error: %v", det.Name(), detErr)
			continue
		}

		for _, f := range findings {
			byRule[string(f.Rule)]++

			if f.Severity == finding.SeverityCritical {
				t.Errorf("unexpected Critical finding from %s: %s", f.Rule, f.Message)
			}
		}
	}

	if os.Getenv("CQRS_LINT_UPDATE_GOLDEN") == "1" {
		ruleIDs := make([]string, 0, len(byRule))
		for r := range byRule {
			ruleIDs = append(ruleIDs, r)
		}
		sort.Strings(ruleIDs)

		t.Log("paste this into taskmanagerGoldenProfile:")
		for _, r := range ruleIDs {
			t.Logf("\t%q: %d,", r, byRule[r])
		}

		return
	}

	// Check for rules that appeared or disappeared.
	for rule, count := range byRule {
		expected, ok := taskmanagerGoldenProfile[rule]
		if !ok {
			t.Errorf("NEW finding %q fired %d time(s) — not in golden profile. "+
				"If this is an intentional change, update with CQRS_LINT_UPDATE_GOLDEN=1", rule, count)
			continue
		}
		if count != expected {
			t.Errorf("finding count drift for %q: got %d, golden expects %d — "+
				"update with CQRS_LINT_UPDATE_GOLDEN=1", rule, count, expected)
		}
	}

	for rule, expected := range taskmanagerGoldenProfile {
		if _, ok := byRule[rule]; !ok {
			t.Errorf("LOST finding %q was expected %d time(s) but did not fire — "+
				"a rule may have regressed", rule, expected)
		}
	}

	total := 0
	for _, count := range byRule {
		total += count
	}

	t.Logf("total: %d findings across %d rules", total, len(byRule))
}

// TestIntegration_RegisterCritical verifies --fast mode detectors are a subset of all detectors.
func TestIntegration_RegisterCritical(t *testing.T) {
	t.Parallel()

	projectRoot := findProjectRoot(t)
	tmPath := filepath.Join(projectRoot, "example", "taskmanager")

	actx, err := analyzer.BuildContext(tmPath)
	if err != nil {
		t.Fatalf("BuildContext: %v", err)
	}

	if len(actx.GoFiles) == 0 {
		t.Skip("no Go files found")
	}

	all := rules.RegisterAll(actx)
	critical := rules.RegisterCritical(actx)

	if len(critical) >= len(all) {
		t.Errorf(
			"critical detectors (%d) should be fewer than all detectors (%d)",
			len(critical),
			len(all),
		)
	}
}

// TestIntegration_FilterByCategory verifies category filtering works.
func TestIntegration_FilterByCategory(t *testing.T) {
	t.Parallel()

	projectRoot := findProjectRoot(t)
	tmPath := filepath.Join(projectRoot, "example", "taskmanager")

	actx, err := analyzer.BuildContext(tmPath)
	if err != nil {
		t.Fatalf("BuildContext: %v", err)
	}

	if len(actx.GoFiles) == 0 {
		t.Skip("no Go files found")
	}

	all := rules.RegisterAll(actx)
	filtered := rules.FilterByCategory(all, []string{"correctness"})

	if len(filtered) == 0 {
		t.Fatal("expected at least one correctness detector")
	}

	for _, d := range filtered {
		cat := rules.AllRules()
		found := false
		for _, r := range cat {
			if r.ID == d.Name()[:len(r.ID)] || (len(d.Name()) >= 4 && d.Name()[:4] == r.ID) {
				if r.Category == "correctness" {
					found = true

					break
				}
			}
		}
		if !found {
			t.Errorf("detector %s should be in correctness category", d.Name())
		}
	}
}

// TestIntegration_FilterByRuleIDs verifies individual rule ID filtering works.
func TestIntegration_FilterByRuleIDs(t *testing.T) {
	t.Parallel()

	projectRoot := findProjectRoot(t)
	tmPath := filepath.Join(projectRoot, "example", "taskmanager")

	actx, err := analyzer.BuildContext(tmPath)
	if err != nil {
		t.Fatalf("BuildContext: %v", err)
	}

	if len(actx.GoFiles) == 0 {
		t.Skip("no Go files found")
	}

	all := rules.RegisterAll(actx)
	filtered := rules.FilterByRuleIDs(all, []string{"C001", "C002"})

	if len(filtered) != 2 {
		t.Fatalf("expected 2 detectors for C001,C002, got %d", len(filtered))
	}

	if !strings.HasPrefix(filtered[0].Name(), "C001") {
		t.Errorf("first detector should be C001, got %s", filtered[0].Name())
	}
}

// TestUnit_FilterByRuleIDs verifies individual rule ID filtering works without needing a real project.
func TestUnit_FilterByRuleIDs(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main`,
	})
	all := rules.RegisterAll(ctx)
	if len(all) == 0 {
		t.Fatal("expected detectors from RegisterAll")
	}

	filtered := rules.FilterByRuleIDs(all, []string{"C001", "C002"})
	if len(filtered) != 2 {
		t.Fatalf("expected 2 detectors for C001,C002, got %d", len(filtered))
	}

	for _, d := range filtered {
		if !strings.HasPrefix(d.Name(), "C00") {
			t.Errorf("detector %s should start with C00", d.Name())
		}
	}
}

// TestUnit_IsRuleID tests the rule ID detection function.
func TestUnit_IsRuleID(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"C001", true},
		{"A019", true},
		{"S003", true},
		{"E007", true},
		{"B015", true},
		{"D005", true},
		{"correctness", false},
		{"api", false},
		{"C01", false},
		{"c001", true},
		{"", false},
	}
	for _, tt := range tests {
		if got := rules.IsRuleID(tt.input); got != tt.want {
			t.Errorf("IsRuleID(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func findProjectRoot(t *testing.T) string {
	t.Helper()

	// cwd is cmd/cqrs-lint/v4/pkg/rules — five levels below the repo root.
	// One level too high resolved to cmd/, where example/taskmanager does not
	// exist, and every taskmanager test here SKIPped instead of comparing.
	root, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatal(err)
	}

	return root
}
