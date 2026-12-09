package catalog

import (
	"strings"
	"testing"
)

func flowTestCatalog(flow Flow) *Catalog {
	return &Catalog{
		Title:   "Test",
		Version: "1.0.0",
		Services: []Service{
			{
				ID:       "order-svc",
				Name:     "Order Service",
				Version:  "1.0.0",
				Commands: []Message{{ID: "CreateOrder", Kind: CommandMessage, Name: "Create Order", Version: "1.0.0"}},
			},
		},
		Flows: []Flow{flow},
	}
}

func expectSingleFlowViolation(t *testing.T, flow Flow, want ...string) {
	t.Helper()

	violations := flowTestCatalog(flow).Validate()
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}

	text := violations[0].Error()
	for _, substr := range want {
		if !strings.Contains(text, substr) {
			t.Errorf("violation %q does not mention %q", text, substr)
		}
	}
}

func TestValidateFlows_ConsistentFlowPasses(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "checkout", Name: "Checkout", Version: "1.0.0",
		Steps: []FlowStep{
			{
				ID:       "s1",
				Title:    "Submit",
				Service:  &FlowStepRef{ID: "order-svc"},
				NextStep: &FlowEdge{ID: "s2"},
			},
			{
				ID:        "s2",
				Title:     "Create",
				Message:   &FlowStepRef{ID: "CreateOrder"},
				NextSteps: []FlowEdge{{ID: "s3", Label: "persist"}, {ID: "s1"}},
			},
			{ID: "s3", Title: "Persist", Actor: &FlowActor{Name: "Storer"}},
		},
	}

	if violations := flowTestCatalog(flow).Validate(); len(violations) != 0 {
		t.Fatalf("expected no violations, got %d: %v", len(violations), violations)
	}
}

func TestValidateFlows_DanglingNextStep(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "checkout", Name: "Checkout", Version: "1.0.0",
		Steps: []FlowStep{
			{ID: "s1", Title: "Submit", NextStep: &FlowEdge{ID: "ghost"}},
			{ID: "s2", Title: "Create"},
		},
	}

	expectSingleFlowViolation(
		t, flow,
		"checkout", "s1", "ghost",
		"flows[checkout].steps[s1].nextStep",
		"dangling next step",
	)
}

func TestValidateFlows_DanglingNextStepInList(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "checkout", Name: "Checkout", Version: "1.0.0",
		Steps: []FlowStep{
			{
				ID:    "s1",
				Title: "Submit",
				NextSteps: []FlowEdge{
					{ID: "s2"},
					{ID: "phantom", Label: "fan-out"},
				},
			},
			{ID: "s2", Title: "Create"},
		},
	}

	expectSingleFlowViolation(
		t, flow,
		"checkout", "s1", "phantom",
		"flows[checkout].steps[s1].nextSteps",
	)
}

func TestValidateFlows_DanglingMessageRef(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "checkout", Name: "Checkout", Version: "1.0.0",
		Steps: []FlowStep{
			{ID: "s1", Title: "Create", Message: &FlowStepRef{ID: "DeleteOrder"}},
		},
	}

	expectSingleFlowViolation(
		t, flow,
		"checkout", "s1", "DeleteOrder",
		"flows[checkout].steps[s1].message",
		"dangling message reference",
	)
}

func TestValidateFlows_MessageRefVersionMismatch(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "checkout", Name: "Checkout", Version: "1.0.0",
		Steps: []FlowStep{
			{ID: "s1", Title: "Create", Message: &FlowStepRef{ID: "CreateOrder", Version: "2.0.0"}},
		},
	}

	expectSingleFlowViolation(t, flow, "checkout", "s1", "CreateOrder")
}

func TestValidateFlows_SingleStepFlowPasses(t *testing.T) {
	t.Parallel()

	flow := Flow{
		ID: "solo", Name: "Solo", Version: "1.0.0",
		Steps: []FlowStep{
			{ID: "s1", Title: "Only", Custom: &FlowCustomNode{Title: "Only"}},
		},
	}

	if violations := flowTestCatalog(flow).Validate(); len(violations) != 0 {
		t.Fatalf("expected no violations, got %d: %v", len(violations), violations)
	}
}
