package catalog_test

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// membershipRegistry declares two domains over registry-built services that
// carry no explicit producers or consumers: ordering sends OrderCreated and
// receives the CreateOrder command and the GetOrder query; invoicing
// receives OrderCreated and sends InvoiceIssued; LooseEvent belongs to no
// domain. Registry.Build sorts domains by ID, so invoicing comes first.
func membershipRegistry(setup func(reg *catalog.Registry)) *catalog.Catalog {
	reg := catalog.NewRegistry("Membership", "1.0.0")
	reg.AddCommand("orders-svc", catalog.Message{ID: "CreateOrder", Version: "1.0.0"})
	reg.AddQuery("orders-svc", catalog.Message{ID: "GetOrder", Version: "1.0.0"})
	reg.AddEvent("orders-svc", catalog.Message{ID: "OrderCreated", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddEvent("billing-svc", catalog.Message{ID: "OrderCreated", Version: "1.0.0", Direction: catalog.Receives})
	reg.AddEvent("billing-svc", catalog.Message{ID: "InvoiceIssued", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddEvent("loose-svc", catalog.Message{ID: "LooseEvent", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddDomain(catalog.Domain{
		ID: "invoicing", Name: "Invoicing", Version: "1.0.0",
		Services: []catalog.ServiceID{"billing-svc"},
	})
	reg.AddDomain(catalog.Domain{
		ID: "ordering", Name: "Ordering", Version: "1.0.0",
		Services: []catalog.ServiceID{"orders-svc"},
	})
	if setup != nil {
		setup(reg)
	}

	return reg.Build()
}

// refs builds versioned message refs, the shape of a derived membership.
func refs(ids ...string) []catalog.Ref {
	out := make([]catalog.Ref, 0, len(ids))
	for _, id := range ids {
		out = append(out, catalog.Ref{ID: catalog.MessageID(id), Version: "1.0.0"})
	}

	return out
}

// membershipCase is one MessagesByDomain scenario over membershipRegistry.
type membershipCase struct {
	name  string
	setup func(reg *catalog.Registry)
	want  []catalog.DomainMessages
}

// messagesByDomainCases lists the membership rules: derived, declared added
// to derived, a declared ref standing for a message a service derives too,
// and explicit producers and consumers counting like a listing.
func messagesByDomainCases() []membershipCase {
	loose := catalog.Ref{ID: "LooseEvent", Version: "1.0.0"}
	pinned := catalog.Ref{ID: "OrderCreated", Version: "0.9.0"}

	return []membershipCase{
		{
			name: "derived from the services when nothing is declared",
			want: []catalog.DomainMessages{
				{Domain: "invoicing", Sends: refs("InvoiceIssued"), Receives: refs("OrderCreated")},
				{Domain: "ordering", Sends: refs("OrderCreated"), Receives: refs("CreateOrder", "GetOrder")},
			},
		},
		{
			name: "declared sends add to what the services derive",
			setup: func(reg *catalog.Registry) {
				reg.SetDomainOptions("ordering", catalog.DomainSends(loose))
			},
			want: []catalog.DomainMessages{
				{Domain: "invoicing", Sends: refs("InvoiceIssued"), Receives: refs("OrderCreated")},
				{
					Domain:   "ordering",
					Sends:    []catalog.Ref{loose, {ID: "OrderCreated", Version: "1.0.0"}},
					Receives: refs("CreateOrder", "GetOrder"),
				},
			},
		},
		{
			name: "a declared ref stands for a message a service derives too",
			setup: func(reg *catalog.Registry) {
				reg.SetDomainOptions("ordering", catalog.DomainSends(pinned))
			},
			want: []catalog.DomainMessages{
				{Domain: "invoicing", Sends: refs("InvoiceIssued"), Receives: refs("OrderCreated")},
				{Domain: "ordering", Sends: []catalog.Ref{pinned}, Receives: refs("CreateOrder", "GetOrder")},
			},
		},
		{
			name: "explicit producers and consumers count like a listing",
			setup: func(reg *catalog.Registry) {
				reg.AddEvent("other-svc", catalog.Message{
					ID: "ExternalEvent", Version: "1.0.0", Direction: catalog.Sends,
					Producers: []catalog.ServiceID{"orders-svc"},
				})
				reg.AddEvent("other-svc", catalog.Message{
					ID: "ExternalReceivedEvent", Version: "1.0.0", Direction: catalog.Receives,
					Consumers: []catalog.ServiceID{"billing-svc"},
				})
			},
			want: []catalog.DomainMessages{
				{
					Domain: "invoicing", Sends: refs("InvoiceIssued"),
					Receives: refs("OrderCreated", "ExternalReceivedEvent"),
				},
				{
					Domain: "ordering", Sends: refs("OrderCreated", "ExternalEvent"),
					Receives: refs("CreateOrder", "GetOrder"),
				},
			},
		},
	}
}

func TestCatalog_MessagesByDomain(t *testing.T) {
	t.Parallel()

	for _, tc := range messagesByDomainCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cat := membershipRegistry(tc.setup)
			got := cat.MessagesByDomain()

			if len(got) != len(cat.Domains) {
				t.Fatalf("expected one entry per domain (%d), got %d", len(cat.Domains), len(got))
			}

			for i, want := range tc.want {
				if got[i].Domain != cat.Domains[i].ID {
					t.Errorf("result %d describes domain %s, want %s", i, got[i].Domain, cat.Domains[i].ID)
				}

				if !equalMembership(got[i], want) {
					t.Errorf("domain %s: got %+v, want %+v", want.Domain, got[i], want)
				}
			}
		})
	}
}

func TestCatalog_MessagesByDomain_NoDomainsAndNoAliasing(t *testing.T) {
	t.Parallel()

	if got := (&catalog.Catalog{Title: "T", Version: "1"}).MessagesByDomain(); len(got) != 0 {
		t.Errorf("a catalog without domains has no membership, got %+v", got)
	}

	// A declared membership is a copy: editing it must not reach the catalog.
	cat := &catalog.Catalog{
		Title:   "T",
		Version: "1",
		Domains: []catalog.Domain{{ID: "d", Name: "D", Version: "1", Sends: refs("Declared")}},
	}
	cat.MessagesByDomain()[0].Sends[0].ID = "mutated"

	if want := []string{"Declared"}; !slices.Equal(refIDs(cat.Domains[0].Sends), want) {
		t.Errorf("MessagesByDomain changed the catalog: domain sends are %v, want %v", cat.Domains[0].Sends, want)
	}
}

// equalMembership reports whether two memberships list the same messages in
// the same order (DomainMessages carries slices, so == does not apply).
func equalMembership(got, want catalog.DomainMessages) bool {
	return got.Domain == want.Domain &&
		slices.Equal(got.Sends, want.Sends) && slices.Equal(got.Receives, want.Receives)
}

func refIDs(list []catalog.Ref) []string {
	out := make([]string, 0, len(list))
	for _, ref := range list {
		out = append(out, string(ref.ID))
	}

	return out
}
