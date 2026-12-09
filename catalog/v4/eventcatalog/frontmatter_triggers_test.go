package eventcatalog

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

func TestCollectSendsReceives_TriggeredCommandRendersTriggers(t *testing.T) {
	t.Parallel()

	svc := catalog.Service{
		ID:      "order-svc",
		Name:    "Order Service",
		Version: "1.0.0",
		Commands: []catalog.Message{
			{
				Kind:      catalog.CommandMessage,
				ID:        "PlaceOrder",
				Name:      "Place Order",
				Version:   "1.0.0",
				Direction: catalog.Receives,
				Triggers: []catalog.Ref{
					{ID: "order.placed", Version: "1.2.0"},
					{ID: "order.cancelled"},
				},
			},
		},
	}

	sends, receives := collectSendsReceives(svc)

	if len(sends) != 0 {
		t.Fatalf("sends = %d, want 0", len(sends))
	}
	if len(receives) != 1 {
		t.Fatalf("receives = %d, want 1", len(receives))
	}
	if len(receives[0].Triggers) != 2 {
		t.Fatalf("triggers = %d, want 2", len(receives[0].Triggers))
	}
	if receives[0].Triggers[0].ID != "order.placed" ||
		receives[0].Triggers[1].ID != "order.cancelled" {
		t.Fatalf(
			"trigger order = [%s, %s], want stored order [order.placed, order.cancelled]",
			receives[0].Triggers[0].ID,
			receives[0].Triggers[1].ID,
		)
	}

	fm := serviceFM{
		ID:       string(svc.ID),
		Name:     string(svc.Name),
		Version:  string(svc.Version),
		Receives: receives,
	}
	content, err := renderMDX(fm, string(svc.Name), "", false)
	if err != nil {
		t.Fatalf("render frontmatter: %v", err)
	}

	cmdIdx := strings.Index(content, "id: PlaceOrder")
	if cmdIdx < 0 {
		t.Fatalf("received command missing from frontmatter:\n%s", content)
	}
	triggersIdx := strings.Index(content, "triggers:")
	if triggersIdx < cmdIdx {
		t.Fatalf("triggers block not rendered under received command:\n%s", content)
	}
	for _, want := range []string{"id: order.placed", "version: 1.2.0", "id: order.cancelled"} {
		if !strings.Contains(content, want) {
			t.Errorf("frontmatter missing %q:\n%s", want, content)
		}
	}
	placedIdx := strings.Index(content, "id: order.placed")
	cancelledIdx := strings.Index(content, "id: order.cancelled")
	if placedIdx > cancelledIdx {
		t.Errorf("triggers not rendered in stored order:\n%s", content)
	}
}

func TestCollectSendsReceives_NoTriggersKeyWithoutDeclaredTriggers(t *testing.T) {
	t.Parallel()

	svc := catalog.Service{
		ID:      "payment-svc",
		Name:    "Payment Service",
		Version: "1.0.0",
		Events: []catalog.Message{
			{
				Kind:      catalog.EventMessage,
				ID:        "order.placed",
				Name:      "Order Placed",
				Version:   "1.0.0",
				Direction: catalog.Receives,
			},
			{
				Kind:      catalog.EventMessage,
				ID:        "payment.settled",
				Name:      "Payment Settled",
				Version:   "2.0.0",
				Direction: catalog.Sends,
				Triggers:  []catalog.Ref{{ID: "order.placed"}},
			},
		},
	}

	sends, receives := collectSendsReceives(svc)

	if len(receives) != 1 || len(receives[0].Triggers) != 0 {
		t.Fatalf(
			"received event must carry no triggers, got %d receives with %d triggers",
			len(receives),
			len(receives[0].Triggers),
		)
	}
	if len(sends) != 1 || len(sends[0].Triggers) != 0 {
		t.Fatalf(
			"sends must stay unchanged (no triggers even when the sent message declares them), got %d triggers",
			len(sends[0].Triggers),
		)
	}

	fm := serviceFM{
		ID:       string(svc.ID),
		Name:     string(svc.Name),
		Version:  string(svc.Version),
		Sends:    sends,
		Receives: receives,
	}
	content, err := renderMDX(fm, string(svc.Name), "", false)
	if err != nil {
		t.Fatalf("render frontmatter: %v", err)
	}

	if strings.Contains(content, "triggers:") {
		t.Fatalf("no triggers declared, but triggers: rendered:\n%s", content)
	}
}
