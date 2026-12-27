package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

const doctorSeam = "test.example/app.System.Dispatch"

// doctorSeamSources has two dispatch sites through the seam and one around
// it; the seam's own body hands the command to the engine's dispatcher,
// which is the seam at work, not a bypass.
func doctorSeamSources() map[string]string {
	return map[string]string{
		"app.go": `package app

import "context"

type System struct{}

func (s *System) Dispatch(ctx context.Context, cmd RenameCmd) error {
	return s.CommandDispatcher().Dispatch(ctx, cmd)
}
`,
		"handler.go": `package handler

import (
	"context"

	"test.example/app"
)

type Handler struct {
	sys    *app.System
	engine *Engine
}

func (h *Handler) first(ctx context.Context, cmd RenameCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}

func (h *Handler) second(ctx context.Context, cmd RenameCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}

func (h *Handler) third(ctx context.Context, cmd RenameCmd) error {
	return h.engine.Dispatch(ctx, cmd)
}
`,
	}
}

// TestDoctorDispatchSeam_Text pins the text fact: the declared seam and the
// dispatch sites through it and around it, and nothing without the key.
func TestDoctorDispatchSeam_Text(t *testing.T) {
	t.Parallel()

	actx := analyzer.BuildContextFromSource(t, doctorSeamSources())

	declared := &AppConfig{Rules: analyzer.RulesConfig{DispatchSeam: doctorSeam}}
	buf := &bytes.Buffer{}
	renderDoctorDispatchSeam(buf, declared, actx)

	out := buf.String()
	for _, want := range []string{"DISPATCH SEAM", doctorSeam, "2 through the seam", "1 bypass"} {
		if !strings.Contains(out, want) {
			t.Errorf("doctor text must contain %q, got:\n%s", want, out)
		}
	}

	if strings.Contains(out, "never called") {
		t.Errorf("a called seam must not warn, got:\n%s", out)
	}

	plain := &AppConfig{}
	buf.Reset()
	renderDoctorDispatchSeam(buf, plain, actx)
	if buf.Len() != 0 {
		t.Errorf("no declared seam must print nothing, got:\n%s", buf.String())
	}
}

// TestDoctorDispatchSeam_NeverCalledWarns pins the warning for a seam that
// resolves to zero call sites in the project.
func TestDoctorDispatchSeam_NeverCalledWarns(t *testing.T) {
	t.Parallel()

	actx := analyzer.BuildContextFromSource(t, doctorSeamSources())

	gone := &AppConfig{Rules: analyzer.RulesConfig{DispatchSeam: "test.example/app.Nowhere.Dispatch"}}
	buf := &bytes.Buffer{}
	renderDoctorDispatchSeam(buf, gone, actx)

	out := buf.String()
	for _, want := range []string{"WARNING", "test.example/app.Nowhere.Dispatch", "is never called here: check the name"} {
		if !strings.Contains(out, want) {
			t.Errorf("never-called warning must contain %q, got:\n%s", want, out)
		}
	}
}

// TestDoctorDispatchSeam_JSON pins the additive JSON fact and that the
// report is unchanged without the key.
func TestDoctorDispatchSeam_JSON(t *testing.T) {
	t.Parallel()

	actx := analyzer.BuildContextFromSource(t, doctorSeamSources())

	declared := &AppConfig{Rules: analyzer.RulesConfig{DispatchSeam: doctorSeam}}
	report := buildDoctorJSONReport(declared, actx)
	if report.DispatchSeam == nil {
		t.Fatal("a declared seam must add the dispatchSeam fact to the JSON report")
	}

	fact := report.DispatchSeam
	if fact.Declared != doctorSeam || fact.Through != 2 || fact.Bypass != 1 || fact.NeverCalled || fact.Invalid {
		t.Errorf("dispatchSeam fact = %+v, want declared %s, 2 through, 1 bypass, called, valid", fact, doctorSeam)
	}

	data, err := json.Marshal(report, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}

	for _, want := range []string{`"dispatchSeam"`, `"through": 2`, `"bypass": 1`, `"declared": "test.example/app.System.Dispatch"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("JSON report must contain %s, got:\n%s", want, data)
		}
	}

	plain := buildDoctorJSONReport(&AppConfig{}, actx)
	if plain.DispatchSeam != nil {
		t.Errorf("no declared seam must leave the JSON report unchanged, got %+v", plain.DispatchSeam)
	}
}

// TestDoctorDispatchSeam_JSONNeverCalledAndInvalid pins the two edge facts.
func TestDoctorDispatchSeam_JSONNeverCalledAndInvalid(t *testing.T) {
	t.Parallel()

	actx := analyzer.BuildContextFromSource(t, doctorSeamSources())

	gone := buildDoctorJSONReport(
		&AppConfig{Rules: analyzer.RulesConfig{DispatchSeam: "test.example/app.Nowhere.Dispatch"}},
		actx,
	)
	if gone.DispatchSeam == nil || !gone.DispatchSeam.NeverCalled || gone.DispatchSeam.Through != 0 {
		t.Errorf("never-called seam fact = %+v, want neverCalled with zero sites", gone.DispatchSeam)
	}

	invalid := buildDoctorJSONReport(
		&AppConfig{Rules: analyzer.RulesConfig{DispatchSeam: "Dispatch"}},
		actx,
	)
	if invalid.DispatchSeam == nil || !invalid.DispatchSeam.Invalid || invalid.DispatchSeam.Declared != "Dispatch" {
		t.Errorf("invalid seam fact = %+v, want invalid with the raw declared value", invalid.DispatchSeam)
	}
}
