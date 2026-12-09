package catalog

import (
	"strings"
	"testing"
)

func TestWithTriggers_SortsAndDeduplicates(t *testing.T) {
	t.Parallel()

	refs := []Ref{
		{ID: "evt.late", Version: "2.0.0"},
		{ID: "evt.early"},
		{ID: "evt.late"},
		{ID: "evt.late", Version: "1.0.0"},
		{ID: "evt.late", Version: "2.0.0"},
	}

	var b messageBuilder
	WithTriggers(refs...)(&b)

	want := []Ref{
		{ID: "evt.early"},
		{ID: "evt.late"},
		{ID: "evt.late", Version: "1.0.0"},
		{ID: "evt.late", Version: "2.0.0"},
	}

	if len(b.triggers) != len(want) {
		t.Fatalf("triggers = %v, want %v", b.triggers, want)
	}

	for i, ref := range want {
		if b.triggers[i] != ref {
			t.Errorf("triggers[%d] = %v, want %v", i, b.triggers[i], ref)
		}
	}
}

func TestWithTriggers_StoresCopy(t *testing.T) {
	t.Parallel()

	refs := []Ref{{ID: "evt.a"}, {ID: "evt.b", Version: "1.0.0"}}

	var b messageBuilder
	WithTriggers(refs...)(&b)

	refs[0].ID = "evt.mutated"
	if b.triggers[0].ID != "evt.a" {
		t.Errorf("builder aliases caller slice: %v", b.triggers)
	}
}

func TestWithTriggers_EmptyStoresNil(t *testing.T) {
	t.Parallel()

	var b messageBuilder
	WithTriggers()(&b)

	if b.triggers != nil {
		t.Errorf("triggers = %v, want nil", b.triggers)
	}
}

func TestValidate_TriggersResolve(t *testing.T) {
	t.Parallel()

	cat := &Catalog{
		Title:   "Test",
		Version: "1.0.0",
		Services: []Service{
			{
				ID:      "order-svc",
				Name:    "Order Service",
				Version: "1.0.0",
				Events: []Message{
					{ID: "order.placed", Kind: EventMessage, Direction: Sends, Version: "2.0.0"},
					{ID: "payment.received", Kind: EventMessage, Direction: Receives, Triggers: []Ref{
						{ID: "order.placed"},
						{ID: "order.placed", Version: "2.0.0"},
					}},
				},
			},
		},
	}

	if violations := cat.Validate(); len(violations) != 0 {
		t.Fatalf("expected no violations, got %d: %v", len(violations), violations)
	}
}

func TestValidate_DanglingTrigger(t *testing.T) {
	t.Parallel()

	cat := &Catalog{
		Title:   "Test",
		Version: "1.0.0",
		Services: []Service{
			{
				ID:      "order-svc",
				Name:    "Order Service",
				Version: "1.0.0",
				Events: []Message{
					{ID: "payment.received", Kind: EventMessage, Direction: Receives, Triggers: []Ref{
						{ID: "order.cancelled"},
					}},
				},
			},
		},
	}

	violations := cat.Validate()
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}

	msg := violations[0].Message
	if !strings.Contains(msg, "payment.received") || !strings.Contains(msg, "order.cancelled") {
		t.Errorf("violation %q must name owner and dangling trigger ids", msg)
	}
}

func TestValidate_TriggerVersionMismatch(t *testing.T) {
	t.Parallel()

	cat := &Catalog{
		Title:   "Test",
		Version: "1.0.0",
		Services: []Service{
			{
				ID:      "order-svc",
				Name:    "Order Service",
				Version: "1.0.0",
				Events: []Message{
					{ID: "order.placed", Kind: EventMessage, Direction: Sends, Version: "2.0.0"},
					{ID: "payment.received", Kind: EventMessage, Direction: Receives, Triggers: []Ref{
						{ID: "order.placed", Version: "1.0.0"},
					}},
				},
			},
		},
	}

	if violations := cat.Validate(); len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
}

func TestDeriveProducersConsumers_KeepsTriggers(t *testing.T) {
	t.Parallel()

	want := Ref{ID: "order.placed", Version: "2.0.0"}
	cat := &Catalog{
		Title:   "Test",
		Version: "1.0.0",
		Services: []Service{
			{
				ID:      "order-svc",
				Name:    "Order Service",
				Version: "1.0.0",
				Events: []Message{
					{ID: "order.placed", Kind: EventMessage, Direction: Sends},
					{ID: "payment.received", Kind: EventMessage, Direction: Receives, Triggers: []Ref{want}},
				},
			},
		},
	}

	enriched := cat.DeriveProducersConsumers()
	got := enriched.Services[0].Events[1].Triggers

	if len(got) != 1 || got[0] != want {
		t.Errorf("triggers = %v, want [%v]", got, want)
	}
}
