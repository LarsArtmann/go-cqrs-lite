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

// membershipExportCase is one agreement scenario over membershipCatalog.
type membershipExportCase struct {
	name          string
	ordering      []catalog.DomainOption
	want          map[string][]string
	wantUngrouped []string
}

// membershipExportCases lists the agreement rules: derived only, a declared
// entry added next to what the domain service derives (the group holds both
// sets), and a declared ref standing for a message the service derives too.
func membershipExportCases() []membershipExportCase {
	loose := catalog.DomainSends(catalog.Ref{ID: "LooseEvent", Version: "1.0.0"})
	pinned := catalog.DomainSends(catalog.Ref{ID: "OrderCreated", Version: "0.9.0"})

	return []membershipExportCase{
		{
			name: "derived from the domain services",
			want: map[string][]string{
				"invoicing": {"InvoiceIssued", "OrderCreated"},
				"ordering":  {"CreateOrder", "GetOrder", "OrderCreated"},
			},
			wantUngrouped: []string{"LooseEvent"},
		},
		{
			name:     "a declared entry adds to what the domain service derives",
			ordering: []catalog.DomainOption{loose},
			want: map[string][]string{
				"invoicing": {"InvoiceIssued", "OrderCreated"},
				"ordering":  {"CreateOrder", "GetOrder", "LooseEvent", "OrderCreated"},
			},
		},
		{
			name:     "a declared ref stands for a message the domain service derives too",
			ordering: []catalog.DomainOption{pinned},
			want: map[string][]string{
				"invoicing": {"InvoiceIssued", "OrderCreated"},
				"ordering":  {"CreateOrder", "GetOrder", "OrderCreated"},
			},
			wantUngrouped: []string{"LooseEvent"},
		},
	}
}

// TestEventCatalog_DomainMembershipAgreesWithExport pins the one definition
// of the message-to-domain edge (catalog.Catalog.MessagesByDomain): the
// EventCatalog export tree's domains/<id> pages and the served page's groups
// name the same messages, derived from the domain's services, declared, or
// both. The fixture is registry-built with no explicit producers or
// consumers, the shape a consumer catalog has.
func TestEventCatalog_DomainMembershipAgreesWithExport(t *testing.T) {
	t.Parallel()

	for _, tc := range membershipExportCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cat := membershipCatalog(tc.ordering...)
			dir := exportMembershipCatalog(t, cat)
			groups := newEventCatalogOverview(Config{}, cat).Groups

			for _, domain := range cat.Domains {
				want := tc.want[string(domain.ID)]
				if got := exportedDomainMessageIDs(t, dir, string(domain.ID)); !slices.Equal(got, want) {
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

// TestEventCatalog_DeclaredDomainRefKeepsItsVersionPin pins how the union
// merges a message the domain declares and a service derives: the export
// lists it once, with the declared version.
func TestEventCatalog_DeclaredDomainRefKeepsItsVersionPin(t *testing.T) {
	t.Parallel()

	pinned := catalog.DomainSends(catalog.Ref{ID: "OrderCreated", Version: "0.9.0"})
	sends, _ := exportedDomainRefs(t, exportMembershipCatalog(t, membershipCatalog(pinned)), "ordering")

	var orderCreated []exportedMessagePointer
	for _, ref := range sends {
		if ref.ID == "OrderCreated" {
			orderCreated = append(orderCreated, ref)
		}
	}

	want := []exportedMessagePointer{{ID: "OrderCreated", Version: "0.9.0"}}
	if !slices.Equal(orderCreated, want) {
		t.Errorf("sends list OrderCreated as %v, want it once with the declared pin %v", orderCreated, want)
	}
}

// membershipCatalog declares two domains over three registry-built services:
// ordering sends OrderCreated and receives CreateOrder and GetOrder;
// invoicing receives OrderCreated and sends InvoiceIssued; LooseEvent belongs
// to no domain. The options configure the ordering domain.
func membershipCatalog(ordering ...catalog.DomainOption) *catalog.Catalog {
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
	if len(ordering) > 0 {
		reg.SetDomainOptions("ordering", ordering...)
	}

	return reg.Build()
}

// exportMembershipCatalog exports the catalog and returns the output dir.
func exportMembershipCatalog(t *testing.T, cat *catalog.Catalog) string {
	t.Helper()

	dir := t.TempDir()
	if err := eventcatalog.NewExporter(dir).Export(cat); err != nil {
		t.Fatalf("export: %v", err)
	}

	return dir
}

// exportedDomainFrontmatter is the membership part of a domain page's
// frontmatter.
type exportedDomainFrontmatter struct {
	Sends    []exportedMessagePointer `yaml:"sends"`
	Receives []exportedMessagePointer `yaml:"receives"`
}

type exportedMessagePointer struct {
	ID      string `yaml:"id"`
	Version string `yaml:"version"`
}

// exportedDomainRefs returns the sends and receives pointers of the
// domains/<id> page.
func exportedDomainRefs(t *testing.T, dir, domainID string) ([]exportedMessagePointer, []exportedMessagePointer) {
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

	return parsed.Sends, parsed.Receives
}

// exportedDomainMessageIDs returns the sorted message IDs the domains/<id>
// page lists in sends and receives.
func exportedDomainMessageIDs(t *testing.T, dir, domainID string) []string {
	t.Helper()

	sends, receives := exportedDomainRefs(t, dir, domainID)

	ids := []string{}
	for _, refs := range [][]exportedMessagePointer{sends, receives} {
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
