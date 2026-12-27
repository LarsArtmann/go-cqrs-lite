package analyzer

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestParseDispatchSeam_ValidForms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  DispatchSeam
	}{
		{
			name:  "function form",
			value: "github.com/larsartmann/crm/internal/app.Dispatch",
			want:  DispatchSeam{PkgPath: "github.com/larsartmann/crm/internal/app", Name: "Dispatch"},
		},
		{
			name:  "method form",
			value: "github.com/larsartmann/crm/internal/app.System.Dispatch",
			want: DispatchSeam{
				PkgPath: "github.com/larsartmann/crm/internal/app",
				Type:    "System",
				Name:    "Dispatch",
			},
		},
		{
			name:  "surrounding whitespace is trimmed",
			value: "  example.com/x/v4/app.Dispatch \n",
			want:  DispatchSeam{PkgPath: "example.com/x/v4/app", Name: "Dispatch"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDispatchSeam(tt.value)
			if err != nil {
				t.Fatalf("ParseDispatchSeam(%q): %v", tt.value, err)
			}

			if got != tt.want {
				t.Errorf("ParseDispatchSeam(%q) = %+v, want %+v", tt.value, got, tt.want)
			}

			if got.String() != strings.TrimSpace(tt.value) {
				t.Errorf("String() = %q, want the trimmed declared form %q", got.String(), tt.value)
			}
		})
	}
}

// TestParseDispatchSeam_Invalid pins the four refused shapes and the error
// contract: every parse failure wraps ErrDispatchSeam (so callers match with
// errors.Is) and its message names the two accepted forms.
func TestParseDispatchSeam_Invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
	}{
		{name: "no dot", value: "Dispatch"},
		{name: "three names", value: "example.com/app.System.Dispatch.Extra"},
		{name: "lower-case function", value: "example.com/app.dispatch"},
		{name: "lower-case method", value: "example.com/app.System.dispatch"},
		{name: "lower-case type", value: "example.com/app.system.Dispatch"},
		{name: "type and method without an import path", value: "System.Dispatch"},
		{name: "empty", value: "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			seam, err := ParseDispatchSeam(tt.value)
			if err == nil {
				t.Fatalf("ParseDispatchSeam(%q) = %+v, want an error", tt.value, seam)
			}

			if !errors.Is(err, ErrDispatchSeam) {
				t.Errorf("ParseDispatchSeam(%q) error must wrap ErrDispatchSeam, got: %v", tt.value, err)
			}

			for _, want := range []string{DispatchSeamFunctionForm, DispatchSeamMethodForm} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error must name the form %q, got: %v", want, err)
				}
			}
		})
	}
}

// TestRulesConfig_Validate_DispatchSeam pins the load-time contract of
// rules.dispatch-seam: a valid value survives Validate untouched and without
// a warning; an invalid one is dropped WITH a warning that names the key, the
// value and both forms (the invalid-severity class of the neighbouring
// keys); and no key means no output at all.
func TestRulesConfig_Validate_DispatchSeam(t *testing.T) {
	t.Parallel()

	t.Run("valid values are kept silently", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{
			"github.com/larsartmann/crm/internal/app.Dispatch",
			"github.com/larsartmann/crm/internal/app.System.Dispatch",
		} {
			rc := &RulesConfig{DispatchSeam: value}
			var buf bytes.Buffer
			rc.Validate(&buf, nil)

			if rc.DispatchSeam != value {
				t.Errorf("DispatchSeam = %q, want %q", rc.DispatchSeam, value)
			}

			if buf.Len() > 0 {
				t.Errorf("valid value %q must not warn, got: %s", value, buf.String())
			}
		}
	})

	t.Run("invalid value warns with key, value and forms, then drops", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{"Dispatch", "example.com/app.System.Dispatch.Extra", "example.com/app.dispatch"} {
			rc := &RulesConfig{DispatchSeam: value}
			var buf bytes.Buffer
			rc.Validate(&buf, nil)

			out := buf.String()
			for _, want := range []string{"rules.dispatch-seam", value, DispatchSeamFunctionForm, DispatchSeamMethodForm} {
				if !strings.Contains(out, want) {
					t.Errorf("warning for %q must mention %q, got: %s", value, want, out)
				}
			}

			if rc.DispatchSeam != "" {
				t.Errorf("invalid value %q must be dropped, kept %q", value, rc.DispatchSeam)
			}
		}
	})

	t.Run("no key is unchanged", func(t *testing.T) {
		t.Parallel()

		rc := &RulesConfig{}
		var buf bytes.Buffer
		rc.Validate(&buf, nil)

		if buf.Len() > 0 {
			t.Errorf("no dispatch-seam key must print nothing, got: %s", buf.String())
		}

		if _, ok := rc.DeclaredSeam(); ok {
			t.Error("DeclaredSeam must report no seam without the key")
		}
	})
}

// TestRulesConfig_DeclaredSeam parses the kept value on demand.
func TestRulesConfig_DeclaredSeam(t *testing.T) {
	t.Parallel()

	rc := &RulesConfig{DispatchSeam: "example.com/app.System.Dispatch"}

	seam, ok := rc.DeclaredSeam()
	if !ok {
		t.Fatal("DeclaredSeam must report the declared seam")
	}

	if !seam.MethodForm() || seam.Type != "System" || seam.Name != "Dispatch" {
		t.Errorf("DeclaredSeam = %+v, want the method form on System.Dispatch", seam)
	}
}
