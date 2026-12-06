package toolspec

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

// TestDetectHoldsNonConsumerConfigToPolicy pins CLI parity (found by the
// BuildFlow end-to-end run of 2026-12-01): a module that imports no
// go-cqrs-lite has nothing to lint, but its config is still held to the
// owner policy. The CLI fails the same file, so the embedded path must
// too; before this, a host silently honored a locked disable.
func TestDetectHoldsNonConsumerConfigToPolicy(t *testing.T) {
	t.Parallel()

	dir := writeNonConsumerModule(t)
	writeNonConsumerConfig(t, dir, `{"rules": {"disable": ["S003"]}}`)
	ctx := finding.WithWorkingDir(context.Background(), dir)

	_, err := Spec().Detect.Detect(ctx)
	if err == nil {
		t.Fatalf("a locked disable in a non-consumer config must fail Detect, got nil")
	}
	if !errors.Is(err, policy.ErrLocked) || !errors.Is(err, policy.Err) || !strings.Contains(err.Error(), "S003") {
		t.Fatalf(
			"a locked disable in a non-consumer config must fail Detect with a locked policy error naming S003, got %v",
			err,
		)
	}
}

// TestDetectHoldsNonConsumerAncestorToPolicy pins the ancestor half of the
// same parity: a locked disable in the config above a non-consumer module
// fails the embedded path like the CLI.
func TestDetectHoldsNonConsumerAncestorToPolicy(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeNonConsumerConfig(t, root, `{"rules": {"disable": ["F004"]}}`)
	dir := filepath.Join(root, "app")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeNonConsumerModuleAt(t, dir)
	ctx := finding.WithWorkingDir(context.Background(), dir)

	_, err := Spec().Detect.Detect(ctx)
	if err == nil {
		t.Fatalf("a locked disable in an ancestor config must fail Detect, got nil")
	}
	if !errors.Is(err, policy.ErrLocked) || !errors.Is(err, policy.Err) || !strings.Contains(err.Error(), "F004") {
		t.Fatalf(
			"a locked disable in an ancestor config must fail Detect with a locked policy error naming F004, got %v",
			err,
		)
	}
}

// TestDetectPassesNonConsumerWithCleanConfig pins that the policy gate on
// the non-consumer path adds no failure of its own: a free disable or no
// config at all stays the clean, finding-free verdict of issue #42.
func TestDetectPassesNonConsumerWithCleanConfig(t *testing.T) {
	t.Parallel()

	for name, config := range map[string]string{
		"free disable": `{"rules": {"disable": ["A009"]}}`,
		"no config":    "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := writeNonConsumerModule(t)
			writeNonConsumerConfig(t, dir, config)
			ctx := finding.WithWorkingDir(context.Background(), dir)

			findings, err := Spec().Detect.Detect(ctx)
			if err != nil {
				t.Fatalf("non-consumer Detect must not error: %v", err)
			}
			if len(findings) != 0 {
				t.Fatalf("non-consumer Detect must return zero findings, got: %+v", findings)
			}
		})
	}
}

// writeNonConsumerModule writes a go-cqrs-lite-free module into a fresh
// temp directory and returns it.
func writeNonConsumerModule(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeNonConsumerModuleAt(t, dir)

	return dir
}

// writeNonConsumerModuleAt writes a go-cqrs-lite-free module into dir.
func writeNonConsumerModuleAt(t *testing.T, dir string) {
	t.Helper()

	gomod := `module nonconsumer

go 1.26`
	src := `package main

import "strings"

func shout(s string) string { return strings.ToUpper(s) }`

	for name, content := range map[string]string{"go.mod": gomod, "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// writeNonConsumerConfig writes a .cqrs-lint.json into dir; an empty config
// writes none.
func writeNonConsumerConfig(t *testing.T, dir, config string) {
	t.Helper()

	if config == "" {
		return
	}
	if err := os.WriteFile(
		filepath.Join(dir, ".cqrs-lint.json"),
		[]byte(config),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
}
