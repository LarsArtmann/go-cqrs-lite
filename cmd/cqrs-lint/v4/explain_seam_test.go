package main

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// TestRenderExplain_DocumentsDispatchSeam: the RULES table carries the
// rules.dispatch-seam key with both of its forms and points at B032.
func TestRenderExplain_DocumentsDispatchSeam(t *testing.T) {
	t.Parallel()

	output := renderExplain()

	for _, want := range []string{
		"dispatch-seam",
		analyzer.DispatchSeamFunctionForm,
		analyzer.DispatchSeamMethodForm,
		"B032",
		"through a function that reaches the seam (at",
		"most two levels), whatever loaded package declares it",
		"A package where every",
		"dispatch reaches the seam is exempt as a whole",
		"is not seen",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("renderExplain() output missing %q", want)
		}
	}
}

// TestRenderRuleCard_B032NamesTheSeamKey: the per-rule text mentions the key
// under B032's description, and only there.
func TestRenderRuleCard_B032NamesTheSeamKey(t *testing.T) {
	t.Parallel()

	var b032 strings.Builder
	if err := renderRuleExplanations(&b032, []string{"B032"}); err != nil {
		t.Fatalf("renderRuleExplanations(B032): %v", err)
	}

	if out := b032.String(); !strings.Contains(out, "rules.dispatch-seam") {
		t.Errorf("the B032 card must name rules.dispatch-seam, got:\n%s", out)
	}

	if out := b032.String(); !strings.Contains(out, "through a function that reaches the seam (at most two levels)") {
		t.Errorf("the B032 card must name the wrapper hop, got:\n%s", out)
	}

	if out := b032.String(); !strings.Contains(out, "every dispatch reaches the seam") {
		t.Errorf("the B032 card must name the sealed-package exemption, got:\n%s", out)
	}

	var other strings.Builder
	if err := renderRuleExplanations(&other, []string{"B033"}); err != nil {
		t.Fatalf("renderRuleExplanations(B033): %v", err)
	}

	if out := other.String(); strings.Contains(out, "dispatch-seam") {
		t.Errorf("an unrelated rule card must not mention the seam key, got:\n%s", out)
	}
}

// TestDefaultConfigTemplate_DocumentsDispatchSeam: the init skeleton carries
// the key as a commented example with both forms.
func TestDefaultConfigTemplate_DocumentsDispatchSeam(t *testing.T) {
	t.Parallel()

	content, err := generateInitConfig("")
	if err != nil {
		t.Fatalf("generateInitConfig(\"\"): %v", err)
	}

	for _, want := range []string{
		`// "rules": { "dispatch-seam":`,
		"<import path>.<Function>",
		"<import path>.<Type>.<Method>",
		"through a function",
		"that reaches the seam, at most two levels",
		"where every dispatch reaches it",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("default config template missing %q:\n%s", want, content)
		}
	}
}
