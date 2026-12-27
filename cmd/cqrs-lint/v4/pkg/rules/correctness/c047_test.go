package correctness_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// runC047 builds a typed context from sources and runs the C047 detector.
func runC047(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", c047Stubs(sources))
	defer cleanup()

	return ruletest.RunDetector(t, correctness.NewC047Detector(ctx))
}

// c047Stubs adds the event, decider, record and metaengine stubs to a
// fixture's sources, so every fold shape resolves like production code.
func c047Stubs(sources map[string]string) map[string]string {
	stubbed := map[string]string{
		"stub/go-cqrs-lite/event/event.go":           c047EventPkg,
		"stub/go-cqrs-lite/decider/decider.go":       c047DeciderPkg,
		"stub/go-cqrs-lite/record/record.go":         c047RecordPkg,
		"stub/go-cqrs-lite/metaengine/metaengine.go": c047MetaenginePkg,
	}
	for name, src := range sources {
		stubbed[name] = src
	}

	return stubbed
}

// c047Decider pairs a decider fixture with the types it folds.
func c047Decider(fold string) map[string]string {
	return map[string]string{"types.go": c047TypesFile, "fold.go": fold}
}

// c047PointerFold renders a decider fold over the pointer state whose body
// is the given statements, after the payload decode every fold does.
func c047PointerFold(body string) string {
	return `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold is the decider fold under test.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

` + body + `
	return s, nil
}
`
}

// c047Grow is the shape 1 positive statement: the pointer state's slice
// field grows in place.
const c047Grow = "	s.Items = append(s.Items, p.Name)\n"

// c047Sole runs the detector and returns the single C047 finding.
func c047Sole(t *testing.T, sources map[string]string) finding.Finding {
	t.Helper()

	findings := runC047(t, sources)
	ruletest.AssertRule(t, findings, "C047", 1)
	if len(findings) == 0 {
		t.Fatal("expected one C047 finding")
	}

	return findings[0]
}

func TestC047_PointerStateInPlaceGrowFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047PointerFold(c047Grow)))

	want := `fold grows the slice field "Items" of a pointer state in place`
	if !strings.Contains(f.Message, want) {
		t.Fatalf("finding should name the grown field: %s", f.Message)
	}

	if f.Severity != finding.SeverityWarning || f.Confidence != finding.ConfidenceHigh {
		t.Fatalf("C047 must be warning/high, got %s/%v", f.Severity, f.Confidence)
	}

	if !strings.Contains(f.Suggestion, "slices.Clone") || !strings.Contains(f.Snippet, "append") {
		t.Fatalf("suggestion and snippet should name the fix and the site: %s / %s", f.Suggestion, f.Snippet)
	}
}

func TestC047_FreshSlicesAndClonesStaySilent(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, runC047(t, c047Decider(c047FreshSliceFold)), "C047", 0)
}

func TestC047_ValueStateGrowStaysSilent(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, runC047(t, c047Decider(c047ValueGrowFold)), "C047", 0)
}

func TestC047_PayloadSliceStoredFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047PointerFold("	s.Tags = p.Tags\n")))

	want := `fold stores the event payload's "Tags" by reference`
	if !strings.Contains(f.Message, want) {
		t.Fatalf("finding should name the stored payload field: %s", f.Message)
	}

	if !strings.Contains(f.Suggestion, "maps.Clone") {
		t.Fatalf("suggestion should name the clone helpers: %s", f.Suggestion)
	}
}

func TestC047_PayloadThroughLocalsFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047PayloadAliasFold))

	if !strings.Contains(f.Message, `"Tags" by reference`) {
		t.Fatalf("a payload reached through locals is still the payload: %s", f.Message)
	}
}

func TestC047_MetaengineOnRecordStoredFieldFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, map[string]string{"types.go": c047TypesFile, "query.go": c047MetaengineStoreFile})

	if !strings.Contains(f.Message, `"Tags" by reference`) {
		t.Fatalf("a field of the event parameter is the payload: %s", f.Message)
	}
}

func TestC047_MetaengineOnArmStoredFieldFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, map[string]string{"types.go": c047TypesFile, "query.go": c047MetaengineOnFile})

	if !strings.Contains(f.Message, `"Tags" by reference`) {
		t.Fatalf("an On arm is a fold too: %s", f.Message)
	}
}

func TestC047_ClonedPayloadStaysSilent(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, runC047(t, c047Decider(c047ClonedPayloadFold)), "C047", 0)
}

func TestC047_PayloadMapStoredFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047PointerFold("	s.Meta = p.Meta\n")))

	if !strings.Contains(f.Message, `"Meta" by reference`) {
		t.Fatalf("a map is stored by reference: %s", f.Message)
	}
}

func TestC047_PayloadPointerStoredFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047PointerFold("	s.Child = p.Child\n")))

	if !strings.Contains(f.Message, `"Child" by reference`) {
		t.Fatalf("a struct pointer is stored by reference: %s", f.Message)
	}
}

func TestC047_ValueTypePayloadFieldsStaySilent(t *testing.T) {
	t.Parallel()

	body := "	s.Name = p.Name\n	s.Info = p.Info\n	s.Raw = p.Raw\n"
	ruletest.AssertRule(t, runC047(t, c047Decider(c047PointerFold(body))), "C047", 0)
}

func TestC047_OutsideAFoldStaysSilent(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, runC047(t, c047Decider(c047NonFoldFile)), "C047", 0)
}

func TestC047_MetaengineOnRecordPointerStateFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, map[string]string{"types.go": c047TypesFile, "query.go": c047MetaenginePointerFile})

	if !strings.Contains(f.Message, `slice field "Items" of a pointer state`) {
		t.Fatalf("the previous state of an OnRecord fold is a state: %s", f.Message)
	}
}

func TestC047_InlineApplyLiteralFiresOnce(t *testing.T) {
	t.Parallel()

	f := c047Sole(t, c047Decider(c047ApplyLiteralFile))

	if !strings.Contains(f.Message, `slice field "Items" of a pointer state`) {
		t.Fatalf("an inline Apply literal is a fold too: %s", f.Message)
	}
}

// NP: without type info the detector keeps its syntactic shape 1 (a *State
// parameter and an append(s.Field, ...) call) and stays silent on shape 2,
// whose reference types only go/types can decide.
func TestC047_SyntaxOnlyFallbackKeepsShape1(t *testing.T) {
	t.Parallel()

	sources := c047Stubs(c047Decider(c047PointerFold(c047Grow)))
	ruletest.AssertRule(t, runC047Syntax(t, sources), "C047", 1)

	storing := c047Stubs(c047Decider(c047PointerFold("	s.Tags = p.Tags\n")))
	ruletest.AssertRule(t, runC047Syntax(t, storing), "C047", 0)
}

// runC047Syntax builds a context without type information and runs C047.
func runC047Syntax(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, sources)

	return ruletest.RunDetector(t, correctness.NewC047Detector(ctx))
}
