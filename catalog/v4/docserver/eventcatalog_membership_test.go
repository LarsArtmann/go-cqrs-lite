package docserver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	yaml "github.com/go-faster/yaml"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/eventcatalog"
)

// TestEventCatalog_DomainMembershipAgreesWithExport pins the one definition
// of the message-to-domain edge (catalog.Catalog.MessagesByDomain): the
// EventCatalog export tree's domains/<id> pages and the served page's groups
// name the same messages, whether a domain derives them from its services or
// declares them. The fixture is registry-built with no explicit producers or
// consumers, the shape a consumer catalog has.
func TestEventCatalog_DomainMembershipAgreesWithExport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		declared      bool
		want          map[string][]string
		wantUngrouped []string
	}{
		{
			name: "derived from the domain services",
			want: map[string][]string{
				"invoicing": {"InvoiceIssued", "OrderCreated"},
				"ordering":  {"CreateOrder", "GetOrder", "OrderCreated"},
			},
			wantUngrouped: []string{"LooseEvent"},
		},
		{
			name:     "declared sends win over the domain services",
			declared: true,
			want: map[string][]string{
				"invoicing": {"InvoiceIssued", "OrderCreated"},
				"ordering":  {"LooseEvent"},
			},
			wantUngrouped: []string{"CreateOrder", "GetOrder"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cat := membershipCatalog(tc.declared)
			exported := exportDomainMembership(t, cat)
			groups := newEventCatalogOverview(Config{}, cat).Groups

			for _, domain := range cat.Domains {
				want := tc.want[string(domain.ID)]
				if got := exported[string(domain.ID)]; !slices.Equal(got, want) {
					t.Errorf("export domains/%s lists %v, want %v", domain.ID, got, want)
				}

				title := cmpOr(string(domain.Name), string(domain.ID))
				if got := pageGroupIDs(groups, title); !slices.Equal(got, want) {
					t.Errorf("page group %s lists %v, want %v", title, got, want)
				}
			}

			if got := pageGroupIDs(groups, ungroupedTitle); !slices.Equal(got, tc.wantUngrouped) {
				t.Errorf("page group %s lists %v, want %v", ungroupedTitle, got, tc.wantUngrouped)
			}
		})
	}
}

// membershipCatalog declares two domains over three registry-built services:
// ordering sends OrderCreated and receives CreateOrder and GetOrder;
// invoicing receives OrderCreated and sends InvoiceIssued; LooseEvent belongs
// to no domain. With declared set, ordering declares LooseEvent as its only
// message, which must beat what its service lists.
func membershipCatalog(declared bool) *catalog.Catalog {
	reg := catalog.NewRegistry("Membership", "1.0.0")
	reg.AddCommand("orders-svc", catalog.Message{ID: "CreateOrder", Version: "1.0.0"})
	reg.AddQuery("orders-svc", catalog.Message{ID: "GetOrder", Version: "1.0.0"})
	reg.AddEvent("orders-svc", catalog.Message{ID: "OrderCreated", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddEvent("billing-svc", catalog.Message{ID: "OrderCreated", Version: "1.0.0", Direction: catalog.Receives})
	reg.AddEvent("billing-svc", catalog.Message{ID: "InvoiceIssued", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddEvent("loose-svc", catalog.Message{ID: "LooseEvent", Version: "1.0.0", Direction: catalog.Sends})
	reg.AddDomain(catalog.Domain{
		ID: "ordering", Name: "Ordering", Version: "1.0.0",
		Services: []catalog.ServiceID{"orders-svc"},
	})
	reg.AddDomain(catalog.Domain{
		ID: "invoicing", Name: "Invoicing", Version: "1.0.0",
		Services: []catalog.ServiceID{"billing-svc"},
	})
	if declared {
		reg.SetDomainOptions("ordering", catalog.DomainSends(catalog.Ref{ID: "LooseEvent", Version: "1.0.0"}))
	}

	return reg.Build()
}

// exportDomainMembership exports the catalog and returns, per domain ID, the
// sorted message IDs the domains/<id> page lists in sends and receives.
func exportDomainMembership(t *testing.T, cat *catalog.Catalog) map[string][]string {
	t.Helper()

	dir := t.TempDir()
	if err := eventcatalog.NewExporter(dir).Export(cat); err != nil {
		t.Fatalf("export: %v", err)
	}

	membership := make(map[string][]string, len(cat.Domains))
	for _, domain := range cat.Domains {
		membership[string(domain.ID)] = exportedDomainMessageIDs(t, dir, string(domain.ID))
	}

	return membership
}

// exportedDomainFrontmatter is the membership part of a domain page's
// frontmatter.
type exportedDomainFrontmatter struct {
	Sends    []exportedMessagePointer `yaml:"sends"`
	Receives []exportedMessagePointer `yaml:"receives"`
}

type exportedMessagePointer struct {
	ID string `yaml:"id"`
}

func exportedDomainMessageIDs(t *testing.T, dir, domainID string) []string {
	t.Helper()

	page, err := os.ReadFile(filepath.Join(dir, "domains", domainID, "index.mdx"))
	if err != nil {
		t.Fatalf("read domain page: %v", err)
	}

	frontmatter, ok := strings.CutPrefix(string(page), "---\n")
	if !ok {
		t.Fatalf("domain page does not start with frontmatter:\n%s", page)
	}

	frontmatter, _, ok = strings.Cut(frontmatter, "\n---\n")
	if !ok {
		t.Fatalf("domain page has no closing frontmatter delimiter:\n%s", page)
	}

	var parsed exportedDomainFrontmatter
	if err := yaml.Unmarshal([]byte(frontmatter), &parsed); err != nil {
		t.Fatalf("parse domain frontmatter: %v", err)
	}

	ids := []string{}
	for _, refs := range [][]exportedMessagePointer{parsed.Sends, parsed.Receives} {
		for _, ref := range refs {
			ids = append(ids, ref.ID)
		}
	}

	slices.Sort(ids)

	return ids
}

// pageGroupIDs returns the sorted message IDs of the group with the title.
func pageGroupIDs(groups []eventCatalogMessageGroup, title string) []string {
	ids := []string{}
	for _, group := range groups {
		if group.Title == title {
			for _, row := range group.Messages {
				ids = append(ids, row.ID)
			}
		}
	}

	slices.Sort(ids)

	return ids
}
