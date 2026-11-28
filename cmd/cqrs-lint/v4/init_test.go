package main

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// TestGenerateInitConfigDefaultProducesValidJSON verifies the default (no
// preset) config loads into AppConfig without error and contains the expected
// core knobs. This replaces the old TestPresetConfigsLoadIntoAppConfig which
// iterated over hardcoded JSON string templates.
func TestGenerateInitConfigDefaultProducesValidJSON(t *testing.T) {
	t.Parallel()

	content, err := generateInitConfig("")
	if err != nil {
		t.Fatalf("generateInitConfig(\"\") failed: %v", err)
	}

	var cfg AppConfig
	cleaned := stripJSONComments([]byte(content))
	err = json.Unmarshal(cleaned, &cfg,
		json.MatchCaseInsensitiveNames(true))
	if err != nil {
		t.Fatalf("default config does not load into AppConfig: %v\nconfig:\n%s",
			err, content)
	}

	if cfg.MinSeverity != "info" {
		t.Errorf("expected min-severity=info, got %q", cfg.MinSeverity)
	}
	if cfg.MinConfidence != "low" {
		t.Errorf("expected min-confidence=low, got %q", cfg.MinConfidence)
	}
	if cfg.Format != "text" {
		t.Errorf("expected format=text, got %q", cfg.Format)
	}

	// The skeleton advertises the waiver mechanism (commented example): a
	// user discovering scorecard.waivers via init should not need the docs.
	if !strings.Contains(content, "scorecard") || !strings.Contains(content, "waivers") {
		t.Errorf(
			"default skeleton should carry a commented scorecard.waivers example:\n%s",
			content,
		)
	}
}

// TestGenerateInitConfigAllValidPresets verifies every named preset produces
// JSON that loads into AppConfig and carries the preset name.
func TestGenerateInitConfigAllValidPresets(t *testing.T) {
	t.Parallel()

	for _, name := range analyzer.ValidPresetNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			content, err := generateInitConfig(name)
			if err != nil {
				t.Fatalf("generateInitConfig(%q) failed: %v", name, err)
			}

			var cfg AppConfig
			cleaned := stripJSONComments([]byte(content))
			err = json.Unmarshal(cleaned, &cfg,
				json.MatchCaseInsensitiveNames(true))
			if err != nil {
				t.Fatalf("preset %q config does not load into AppConfig: %v\nconfig:\n%s",
					name, err, content)
			}

			if string(cfg.Preset) != name {
				t.Errorf("preset %q: expected preset=%q in loaded config, got %q",
					name, name, cfg.Preset)
			}
		})
	}
}

// TestGenerateInitConfigUnknownPresetErrors verifies that an unknown preset
// name returns a helpful error listing the available presets.
func TestGenerateInitConfigUnknownPresetErrors(t *testing.T) {
	t.Parallel()

	_, err := generateInitConfig("server")
	if err == nil {
		t.Fatal("expected error for unknown preset 'server', got nil")
	}
	if !strings.Contains(err.Error(), "unknown preset") {
		t.Errorf("expected 'unknown preset' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "local-cli") {
		t.Errorf("expected available presets in error, got: %v", err)
	}
}

// TestGenerateInitConfigPresetsSetNoSeverityFloor verifies that no preset
// hides findings behind a severity floor. Until ADR-0170 (2026-11-28) the
// local-cli preset wrote min-severity "warning", which silenced every info
// finding for local tools.
func TestGenerateInitConfigPresetsSetNoSeverityFloor(t *testing.T) {
	t.Parallel()

	content, err := generateInitConfig("local-cli")
	if err != nil {
		t.Fatalf("generateInitConfig(local-cli) failed: %v", err)
	}
	if strings.Contains(content, "min-severity") {
		t.Errorf("local-cli config should NOT include min-severity\ngot: %s", content)
	}

	// Presets without a severity floor should NOT include min-severity.
	content, err = generateInitConfig("production")
	if err != nil {
		t.Fatalf("generateInitConfig(production) failed: %v", err)
	}
	if strings.Contains(content, "min-severity") {
		t.Errorf("production config should NOT include min-severity\ngot: %s", content)
	}
}

// TestGenerateInitConfigV5ReadyCarriesSeverityOverrides verifies the
// v5-ready preset's generated config keeps the V007 severity override after
// JSONC comment stripping and AppConfig loading.
func TestGenerateInitConfigV5ReadyCarriesSeverityOverrides(t *testing.T) {
	t.Parallel()

	content, err := generateInitConfig("v5-ready")
	if err != nil {
		t.Fatalf("generateInitConfig(v5-ready) failed: %v", err)
	}

	var cfg AppConfig
	cleaned := stripJSONComments([]byte(content))
	if err := json.Unmarshal(cleaned, &cfg, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatalf("config does not load into AppConfig: %v\nconfig:\n%s", err, content)
	}

	if got := cfg.Rules.SeverityOverrides["V007"]; got != "error" {
		t.Errorf(
			"generated v5-ready config must override V007 to error, got %q\nconfig:\n%s",
			got,
			content,
		)
	}
}
