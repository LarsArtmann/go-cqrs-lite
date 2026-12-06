package systemcatalog

import (
	"context"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// ─── Fixtures: derive the shared fixture domain with options ───

func deriveFixture(tb testing.TB, opts ...Option) *catalog.Catalog {
	tb.Helper()

	cat, err := FromDomainConfig(context.Background(), fixtureDomain(), opts...)
	if err != nil {
		tb.Fatalf("FromDomainConfig: %v", err)
	}

	return cat
}

func messageByID(tb testing.TB, msgs []catalog.Message, id string) catalog.Message {
	tb.Helper()

	for _, msg := range msgs {
		if string(msg.ID) == id {
			return msg
		}
	}

	tb.Fatalf("message %q not found in %+v", id, msgs)

	return catalog.Message{}
}

// ─── The enrich contract (issue #182): overrides layer, they do not swap ───

// TestFromDomainConfig_MessageOverridesEnrichDerived locks the new contract
// for [WithMessageOverrides]: the override is layered ON TOP of the derived
// message, so curated name and summary win while the reflected payload
// schema and the rest of the derived message survive untouched.
func TestFromDomainConfig_MessageOverridesEnrichDerived(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageOverrides(map[string]catalog.MessageConfig{
			"task.create": catalog.Command[createTaskCmd]("task.create",
				catalog.WithName("Create Task (curated)"),
				catalog.WithSummary("Curated summary wins over derivation."),
			),
		}))

	svc := cat.Services[0]
	if len(svc.Commands) != 1 {
		t.Fatalf("commands = %d, want 1", len(svc.Commands))
	}

	assertCuratedCommand(t, svc.Commands[0])
	assertDerivedRest(t, svc, cat)
}

// assertCuratedCommand checks the curated fields AND the schema the override
// never mentions.
func assertCuratedCommand(t *testing.T, cmd catalog.Message) {
	t.Helper()

	if cmd.Name != "Create Task (curated)" {
		t.Errorf("override name = %q, want curated name", cmd.Name)
	}

	if cmd.Summary != "Curated summary wins over derivation." {
		t.Errorf("override summary = %q, want curated summary", cmd.Summary)
	}

	titleProp, ok := cmd.Schema.Properties["title"]
	if !ok || titleProp.Type != "string" {
		t.Errorf("override must keep the reflected schema, properties = %+v", cmd.Schema.Properties)
	}
}

// assertDerivedRest checks that non-overridden messages stay derived and
// the merged catalog still validates.
func assertDerivedRest(t *testing.T, svc catalog.Service, cat *catalog.Catalog) {
	t.Helper()

	if len(svc.Events) != 2 || string(svc.Events[1].ID) != "task.created" {
		t.Errorf("non-overridden messages must stay derived, got %+v", svc.Events)
	}

	if violations := cat.Validate(); len(violations) > 0 {
		t.Errorf("overridden catalog invalid: %v", violations)
	}
}

// TestFromDomainConfig_EventOverrideWithNameKeepsDeclaredVersion locks the
// regression the replace semantics caused: an event override that only sets
// a display name must still carry the Schema declaration's version stamp.
func TestFromDomainConfig_EventOverrideWithNameKeepsDeclaredVersion(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageOverrides(map[string]catalog.MessageConfig{
			string(evtCreated): catalog.EventFromSchema(
				catalog.MessageID(evtCreated), catalog.Sends, nil,
				catalog.WithName("Task Created (curated)"),
			),
		}))

	created := messageByID(t, cat.Services[0].Events, string(evtCreated))

	if created.Name != "Task Created (curated)" {
		t.Errorf("override name = %q, want curated name", created.Name)
	}

	if created.Version != "2" {
		t.Errorf("overridden event version = %q, want derived declared version %q",
			created.Version, "2")
	}

	if created.Direction != catalog.Sends {
		t.Errorf("overridden event direction = %q, want derived %q", created.Direction, catalog.Sends)
	}
}

// TestFromDomainConfig_CommandOverrideWithOwnersKeepsReflectedSchema locks
// the other half: a command override that only curates owners must keep the
// reflected payload schema the override itself never mentions.
func TestFromDomainConfig_CommandOverrideWithOwnersKeepsReflectedSchema(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageOverrides(map[string]catalog.MessageConfig{
			"task.create": catalog.CommandFromSchema("task.create", nil, catalog.Owners("lars")),
		}))

	cmd := messageByID(t, cat.Services[0].Commands, "task.create")

	if cmd.Schema == nil {
		t.Fatal("override dropped the reflected payload schema")
	}

	titleProp, ok := cmd.Schema.Properties["title"]
	if !ok || titleProp.Type != "string" {
		t.Errorf("reflected schema lost: properties = %+v", cmd.Schema.Properties)
	}

	if len(cmd.Owners) != 1 || cmd.Owners[0] != "lars" {
		t.Errorf("override owners = %v, want [lars]", cmd.Owners)
	}
}

// TestFromDomainConfig_OverrideExplicitVersionBeatsDerivedVersion locks the
// curation decision: an override that explicitly sets a version wins over
// the derived declaration, because correcting a wrong reflection is the
// whole point of an explicit override. A version the override does not set
// keeps the derived value.
func TestFromDomainConfig_OverrideExplicitVersionBeatsDerivedVersion(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageOverrides(map[string]catalog.MessageConfig{
			string(evtCreated): catalog.EventFromSchema(
				catalog.MessageID(evtCreated), catalog.Sends, nil,
				catalog.WithVersion("3"),
			),
			string(evtCompleted): catalog.EventFromSchema(
				catalog.MessageID(evtCompleted), catalog.Sends, nil,
			),
		}))

	created := messageByID(t, cat.Services[0].Events, string(evtCreated))
	if created.Version != "3" {
		t.Errorf("explicit override version = %q, want it to beat the derived %q",
			created.Version, "2")
	}

	completed := messageByID(t, cat.Services[0].Events, string(evtCompleted))
	if completed.Version != "1.0.0" {
		t.Errorf("version not set by the override = %q, want derived default %q",
			completed.Version, "1.0.0")
	}
}

// TestFromDomainConfig_OverrideForUnknownMessageIDIsIgnored pins the other
// half of the contract: the derived inventory stays the source of truth for
// WHAT exists, so an override naming an id derivation does not know is
// dropped instead of inventing a message.
func TestFromDomainConfig_OverrideForUnknownMessageIDIsIgnored(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageOverrides(map[string]catalog.MessageConfig{
			"task.missing": catalog.EventFromSchema(
				"task.missing", catalog.Sends, nil,
				catalog.WithName("Ghost"),
			),
		}))

	svc := cat.Services[0]

	if len(svc.Commands) != 1 || len(svc.Queries) != 1 || len(svc.Events) != 2 {
		t.Fatalf("unknown-id override invented messages: %d commands, %d queries, %d events",
			len(svc.Commands), len(svc.Queries), len(svc.Events))
	}

	if violations := cat.Validate(); len(violations) > 0 {
		t.Errorf("catalog invalid: %v", violations)
	}
}

// ─── WithMessageEnricher: the per-kind hook ───

// TestFromDomainConfig_MessageEnricherLabelsEveryEventOfKind locks the
// per-kind hook: one enricher registered for [catalog.EventMessage] sees
// every derived event by id and can label them without a per-id override
// map, and it never touches other kinds.
func TestFromDomainConfig_MessageEnricherLabelsEveryEventOfKind(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageEnricher(catalog.EventMessage,
			func(catalog.MessageID) []catalog.MessageOption {
				return []catalog.MessageOption{catalog.Labels(map[string]string{"aggregate": "task"})}
			},
		))

	for _, evt := range cat.Services[0].Events {
		if evt.Labels["aggregate"] != "task" {
			t.Errorf("event %s labels = %v, want aggregate=task", evt.ID, evt.Labels)
		}
	}

	cmd := messageByID(t, cat.Services[0].Commands, "task.create")
	if len(cmd.Labels) != 0 {
		t.Errorf("enricher leaked into commands: %v", cmd.Labels)
	}
}

// TestFromDomainConfig_MessageEnricherExplicitVersionWins locks the same
// curation decision for the enricher path: an option the enricher returns
// layers after the derived options, so an explicit version wins over the
// Schema stamp while everything not returned stays derived.
func TestFromDomainConfig_MessageEnricherExplicitVersionWins(t *testing.T) {
	cat := deriveFixture(t, WithTitle("Task Service"),
		WithMessageEnricher(catalog.EventMessage,
			func(msgID catalog.MessageID) []catalog.MessageOption {
				if msgID != catalog.MessageID(evtCreated) {
					return nil
				}

				return []catalog.MessageOption{catalog.WithVersion("9")}
			},
		))

	created := messageByID(t, cat.Services[0].Events, string(evtCreated))
	if created.Version != "9" {
		t.Errorf("enricher version = %q, want it to beat the derived %q", created.Version, "2")
	}

	completed := messageByID(t, cat.Services[0].Events, string(evtCompleted))
	if completed.Version != "1.0.0" {
		t.Errorf("event without enricher option = %q, want derived default %q",
			completed.Version, "1.0.0")
	}
}

func TestMessageEnricherIsAPlainFuncOverMessageID(t *testing.T) {
	var hook MessageEnricher = func(catalog.MessageID) []catalog.MessageOption {
		return nil
	}

	if hook == nil {
		t.Fatal("MessageEnricher must be satisfiable by a plain func")
	}
}
