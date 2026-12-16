package architecture_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// TestExport_DomainSectionListsServiceMessages pins the domain section to the
// one message-to-domain membership (catalog.Catalog.MessagesByDomain): the
// fixture's ordering domain declares no sends or receives, so its section
// lists exactly the messages its service produces and consumes.
func TestExport_DomainSectionListsServiceMessages(t *testing.T) {
	section := sectionOf(t, renderFixture(t), "domain-ordering")

	sends := boxOf(section, "Sends")
	if !strings.Contains(sends, `href="#event-order-created"`) {
		t.Errorf("Sends box of the domain section lacks the event its service produces:\n%s", sends)
	}

	if strings.Contains(sends, `href="#command-create-order"`) {
		t.Error("a message the service only receives must not be listed as sent by the domain")
	}

	receives := boxOf(section, "Receives")
	for _, link := range []string{`href="#command-create-order"`, `href="#query-get-order"`} {
		if !strings.Contains(receives, link) {
			t.Errorf("Receives box of the domain section lacks %s", link)
		}
	}
}

// TestExport_DomainSectionUnionsDeclaredAndDerivedMessages pins the union in
// the architecture reference: a message the domain declares is listed next
// to the messages its service derives.
func TestExport_DomainSectionUnionsDeclaredAndDerivedMessages(t *testing.T) {
	builder := catalog.NewBuilder("Acme", "1.0.0")
	builder.AddService("orders", "Orders", "1.0.0", "",
		catalog.Event[orderCreated]("order-created", catalog.Sends))
	builder.AddService("billing", "Billing", "1.0.0", "",
		catalog.Event[orderCreated]("payment-processed", catalog.Sends))
	builder.AddDomain("ordering", "Ordering", "1.0.0", "", "orders")
	builder.ConfigureDomain("ordering",
		catalog.DomainReceives(catalog.Ref{ID: "payment-processed"}))

	out, err := fixtureExporter().Export(builder.Build())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}

	section := sectionOf(t, string(out), "domain-ordering")

	if sends := boxOf(section, "Sends"); !strings.Contains(sends, `href="#event-order-created"`) {
		t.Errorf("Sends box of the domain section lacks the derived event:\n%s", sends)
	}

	if receives := boxOf(section, "Receives"); !strings.Contains(receives, `href="#event-payment-processed"`) {
		t.Errorf("Receives box of the domain section lacks the declared event:\n%s", receives)
	}
}

// sectionOf returns the rendered section with the anchor.
func sectionOf(t *testing.T, html, anchor string) string {
	t.Helper()

	start := strings.Index(html, `<section class="section" id="`+anchor+`"`)
	if start < 0 {
		t.Fatalf("the reference has no section %s", anchor)
	}

	end := strings.Index(html[start:], "</section>")
	if end < 0 {
		t.Fatalf("section %s does not close", anchor)
	}

	return html[start : start+end]
}

// boxOf returns the reference box with the label of a section, or "".
func boxOf(section, label string) string {
	for _, box := range strings.Split(section, `<div class="box">`) {
		if strings.HasPrefix(box, `<div class="box-head"><span>`+label+`</span>`) {
			return box
		}
	}

	return ""
}
