package catalog_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/internal/cattest"
)

func TestDomainFlows_SortsAndDeduplicates(t *testing.T) {
	t.Parallel()

	b := cattest.NewTestBuilder(t)
	b.AddDomain("orders", "Orders", "1.0.0", "Order management")
	b.ConfigureDomain("orders", catalog.DomainFlows("z-flow", "a-flow", "z-flow", "m-flow"))

	d := b.Build().Domains[0]

	if len(d.Flows) != 3 {
		t.Fatalf("expected 3 flows after dedup, got %d: %v", len(d.Flows), d.Flows)
	}

	want := []catalog.FlowID{"a-flow", "m-flow", "z-flow"}
	for i, id := range want {
		if d.Flows[i] != id {
			t.Errorf("flows[%d] = %q, want %q", i, d.Flows[i], id)
		}
	}
}

func TestValidate_DomainFlows_ExistingFlowPasses(t *testing.T) {
	t.Parallel()

	b := cattest.NewTestBuilder(t)
	b.AddDomain("orders", "Orders", "1.0.0", "Order management")
	b.ConfigureDomain("orders", catalog.DomainFlows("checkout-flow"))
	b.AddFlow(catalog.Flow{ID: "checkout-flow", Name: "Checkout"})

	cat := b.Build()

	if violations := cat.Validate(); len(violations) != 0 {
		t.Fatalf("expected no violations, got %d: %v", len(violations), violations)
	}
}

func TestValidate_DomainFlows_MissingFlowFails(t *testing.T) {
	t.Parallel()

	b := cattest.NewTestBuilder(t)
	b.AddDomain("orders", "Orders", "1.0.0", "Order management")
	b.ConfigureDomain("orders", catalog.DomainFlows("ghost-flow"))

	cat := b.Build()

	violations := cat.Validate()
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}

	if violations[0].Path != "domains[orders].flows" {
		t.Errorf("path = %q, want %q", violations[0].Path, "domains[orders].flows")
	}

	msg := violations[0].Message
	if !strings.Contains(msg, "orders") || !strings.Contains(msg, "ghost-flow") {
		t.Errorf("message = %q, want it to name the domain and the flow", msg)
	}
}
