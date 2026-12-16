package adoption_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// f033DriftSystemSource registers two commands through the System and emits
// one event: the domain side of the drift check.
const f033DriftSystemSource = `package app

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func wire(sys *system.System) {
	system.RegisterCommand[CreateUserCmd, State](sys, "create-user", handleCreate)
	system.RegisterCommand[DeleteUserCmd, State](sys, "delete-user", handleDelete)
}

func emit() { _ = event.New("user.created", "u1", "User", 1, UserCreated{}) }
`

// f033DriftCommandCatalogSource hand-registers a catalog that declares one
// command and no event.
const f033DriftCommandCatalogSource = `package app

import "github.com/larsartmann/go-cqrs-lite/catalog/v4/simple"

func docs() *simple.Builder {
	b := simple.New("app", "1.0.0")
	simple.Command[CreateUserCmd](b, "create-user")
	return b
}
`

// f033DriftEventCatalogSource hand-registers a catalog that declares the
// emitted event; extra appends further declarations before the return.
const f033DriftEventCatalogSource = `package app

import (
	catalog "github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/simple"
)

func docs() *simple.Builder {
	b := simple.New("app", "1.0.0")
	simple.Event[UserCreated](b, "user.created", catalog.Sends)
%s	return b
}
`

const (
	f033DriftCommandDecl = "\tsimple.Command[CreateUserCmd](b, \"create-user\")\n"
	f033DriftInvoiceDecl = "\tsimple.Event[struct{}](b, \"billing.invoice.paid\", catalog.Sends)\n"
)

// f033DriftHelperCatalogSource declares its one event through a generic
// wrapper that forwards the id parameter; the registry replays the call site.
const f033DriftHelperCatalogSource = `package app

import (
	catalog "github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/simple"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

const EventUserCreated event.Type = "user.created"

func registerEvent[P any](b *simple.Builder, t event.Type) {
	simple.Event[P](b, string(t), catalog.Sends)
}

func docs() *simple.Builder {
	b := simple.New("app", "1.0.0")
	registerEvent[UserCreated](b, EventUserCreated)
	return b
}
`

// f033DriftWrappedIDCatalogSource wraps its id in a catalog.MessageID
// conversion: a declaration the registry cannot read (the bank-sync shape).
const f033DriftWrappedIDCatalogSource = `package app

import (
	catalog "github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

const EventUserCreated event.Type = "user.created"

func docs() *catalog.Builder {
	b := catalog.NewBuilder("app", "1.0.0")
	b.AddService("app", "App", "1.0.0", "summary",
		catalog.Event[UserCreated](catalog.MessageID(EventUserCreated), catalog.Sends),
	)
	return b
}
`

// f033DriftFoldSource consumes an event the domain never emits: a fold case
// is the only place the domain names it.
const f033DriftFoldSource = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const EventInvoicePaid event.Type = "billing.invoice.paid"

func fold(state State, evt event.Event) (State, error) {
	switch evt.Type() {
	case EventInvoicePaid:
		return state, nil
	default:
		return state, nil
	}
}
`

func f033DriftEmitSource(pkg, eventType string) string {
	return fmt.Sprintf(`package %s

import "github.com/larsartmann/go-cqrs-lite/event/v4"

func emit() { _ = event.New(%q, "s1", "Stream", 1, struct{}{}) }
`, pkg, eventType)
}

// f033DriftBulkSource emits ten more events the catalog never declares.
func f033DriftBulkSource() string {
	var source strings.Builder

	source.WriteString("package app\n\nimport \"github.com/larsartmann/go-cqrs-lite/event/v4\"\n\n")

	for i := range 10 {
		fmt.Fprintf(&source, "func emit%02d() { _ = event.New(\"evt.%02d\", \"s1\", \"Stream\", 1, struct{}{}) }\n", i+1, i+1)
	}

	return source.String()
}

func TestF033Drift_Sentence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		files   map[string]string
		want    []string
		notWant []string
	}{
		{
			name: "missing event is named, commands are not compared",
			files: map[string]string{
				"app.go":  f033DriftSystemSource,
				"docs.go": f033DriftCommandCatalogSource,
			},
			want:    []string{"Drift: 1 domain event is not in the hand catalog (user.created)."},
			notWant: []string{"unknown to the domain", "create-user", "delete-user", "CreateUserCmd"},
		},
		{
			name: "complete catalog adds no drift sentence",
			files: map[string]string{
				"app.go":  f033DriftSystemSource,
				"docs.go": f033DriftEventCatalog(f033DriftCommandDecl),
			},
			notWant: []string{"Drift:"},
		},
		{
			name: "catalog event the domain does not know",
			files: map[string]string{
				"app.go":  f033DriftSystemSource,
				"docs.go": f033DriftEventCatalog(f033DriftCommandDecl + f033DriftInvoiceDecl),
			},
			want:    []string{"Drift: 1 catalog event is unknown to the domain (billing.invoice.paid)."},
			notWant: []string{"not in the hand catalog"},
		},
		{
			name: "event only a fold consumes is known",
			files: map[string]string{
				"app.go":  f033DriftSystemSource,
				"fold.go": f033DriftFoldSource,
				"docs.go": f033DriftEventCatalog(f033DriftCommandDecl + f033DriftInvoiceDecl),
			},
			notWant: []string{"Drift:"},
		},
		{
			name: "helper-declared event counts as declared",
			files: map[string]string{
				"app.go":  f033DriftSystemSource,
				"more.go": f033DriftEmitSource("app", "user.deleted"),
				"docs.go": f033DriftHelperCatalogSource,
			},
			want:    []string{"Drift: 1 domain event is not in the hand catalog (user.deleted)."},
			notWant: []string{"user.created", "unknown to the domain"},
		},
		{
			name: "scope without any domain event makes no unknown claim",
			files: map[string]string{
				"app.go":  f033SystemSource,
				"docs.go": f033DriftEventCatalog(f033DriftInvoiceDecl),
			},
			notWant: []string{"Drift:"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			findings := ruletest.RunDetector(t, adoption.NewF033Detector(f033Context(t, tc.files)))
			ruletest.AssertRule(t, findings, "F033", 1)
			f033AssertDriftMessage(t, findings[0], tc.want, tc.notWant)
		})
	}
}

func f033DriftEventCatalog(extra string) string {
	return fmt.Sprintf(f033DriftEventCatalogSource, extra)
}

// f033DriftLibSource is a second module beside app: it emits and declares its
// own event, documents a foreign one, and never imports system.
const f033DriftLibSource = `package lib

import (
	catalog "github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/simple"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

func emit() { _ = event.New("lib.created", "s1", "Stream", 1, struct{}{}) }

func docs() *simple.Builder {
	b := simple.New("lib", "1.0.0")
	simple.Event[struct{}](b, "lib.created", catalog.Sends)
	simple.Event[struct{}](b, "lib.foreign", catalog.Receives)
	return b
}
`

// f033AssertDriftMessage checks the finding keeps the rule's first sentence
// and warning severity, and carries exactly the drift text the case expects.
func f033AssertDriftMessage(t *testing.T, got finding.Finding, want, notWant []string) {
	t.Helper()

	const head = "Hand-registered catalog beside a System — the inventory is a copy " +
		"of the DomainConfig that nothing keeps in sync"

	if !strings.HasPrefix(got.Message, head) {
		t.Errorf("message lost its first sentence: %s", got.Message)
	}

	if got.Severity != finding.SeverityWarning {
		t.Errorf("severity = %s, want warning", got.Severity)
	}

	for _, text := range want {
		if !strings.Contains(got.Message, text) {
			t.Errorf("message lacks %q: %s", text, got.Message)
		}
	}

	for _, text := range notWant {
		if strings.Contains(got.Message, text) {
			t.Errorf("message must not contain %q: %s", text, got.Message)
		}
	}
}

func TestF033Drift_ListsAtMostEightIDsPerKind(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":  f033DriftSystemSource,
		"more.go": f033DriftBulkSource(),
		"docs.go": f033DriftCommandCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 1)

	want := "Drift: 11 domain events are not in the hand catalog (evt.01, evt.02, " +
		"evt.03, evt.04, evt.05, evt.06, evt.07, evt.08 and 3 more)."
	f033AssertDriftMessage(t, findings[0], []string{want}, []string{"evt.09", "user.created"})
}

func TestF033Drift_HalfReadCatalogAddsNoDriftSentence(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":  f033DriftSystemSource,
		"docs.go": f033DriftWrappedIDCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 1)
	f033AssertDriftMessage(t, findings[0], nil, []string{"Drift:"})
}

func TestF033Drift_MultiModuleKeepsOtherModulesEventsOutOfTheScope(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"/repo/app/wire.go":  f033DriftSystemSource,
		"/repo/app/extra.go": f033DriftEmitSource("app", "app.unlogged"),
		"/repo/app/docs.go":  f033DriftEventCatalog(f033DriftCommandDecl),
		"/repo/lib/lib.go":   f033DriftLibSource,
	})
	ctx.FeatureProfiles = map[string]analyzer.FeatureProfile{"/repo/app": {}, "/repo/lib": {}}

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 1)

	// The app scope names its own undeclared event. lib.created (emitted and
	// declared only in lib) is not "unknown" to app: without the sole-scope
	// gate the context-wide catalog side would accuse it here.
	f033AssertDriftMessage(
		t,
		findings[0],
		[]string{"Drift: 1 domain event is not in the hand catalog (app.unlogged)."},
		[]string{"unknown to the domain", "lib."},
	)
}
