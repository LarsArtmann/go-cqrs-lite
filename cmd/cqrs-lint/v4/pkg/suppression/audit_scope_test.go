package suppression_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/suppression"
)

func TestAuditScopeFiles_UnionsAndDedupes(t *testing.T) {
	got := suppression.AuditScopeFiles(
		[]string{"/m/internal/store/store.go"},
		[][]string{
			{"/m/internal/store/store.go", "/m/cmd/app/main.go"},
			{"/m/probe/probe.go"},
		},
		"",
	)

	want := []string{"/m/cmd/app/main.go", "/m/internal/store/store.go", "/m/probe/probe.go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAuditScopeFiles_FiltersOutsideRoot(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "m", "sub")
	got := suppression.AuditScopeFiles(
		nil,
		[][]string{
			{filepath.Join(root, "a.go"), filepath.Join(string(filepath.Separator), "m", "b.go")},
			{filepath.Join(root, "c.go")},
		},
		root,
	)

	want := []string{filepath.Join(root, "a.go"), filepath.Join(root, "c.go")}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAuditScopeFiles_RootPrefixFileIsExcluded(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "m")
	got := suppression.AuditScopeFiles(
		nil,
		[][]string{{root + "-sibling" + string(filepath.Separator) + "x.go", filepath.Join(root, "in.go")}},
		root,
	)

	want := []string{filepath.Join(root, "in.go")}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAuditScopeFiles_EmptyRootKeepsAll(t *testing.T) {
	got := suppression.AuditScopeFiles(nil, [][]string{{"relative.go"}}, "")
	if len(got) != 1 || got[0] != "relative.go" {
		t.Fatalf("got %v, want [relative.go]", got)
	}
}
