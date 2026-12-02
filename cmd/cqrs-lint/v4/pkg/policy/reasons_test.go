package policy

import "testing"

// fleetReasonCases are real sentences from the fleet's .cqrs-lint.json files
// (census of 2026-11-28). Every refused one tripped the owner on sight; the
// accepted ones are reasons of the same files that must keep loading. A
// sentence citing two classes reports the first in table order.
func TestRefusedReason_FleetSentences(t *testing.T) {
	t.Parallel()

	refused := []struct {
		repo, where, reason, class string
	}{
		{
			"crm",
			"waive otel",
			"Single-user localhost tool with no distributed traces to correlate; the journal is the observability surface.",
			"locality",
		},
		{
			"crm",
			"waive encryption",
			"Same rationale as the S002 disable: the plaintext journal IS the product (greppable, exportable, restorable); LUKS protects the single-user laptop deployment.",
			"single-user",
		},
		{
			"crm",
			"waive signing",
			"Tamper-proofing is OS-level (LUKS, private repo); HMAC/Ed25519 event signing would break the portable greppable journal contract.",
			"full-disk-encryption",
		},
		{
			"crm",
			"waive idempotency",
			"Intake is PRG forms + server-side find-or-create gates (the /rest dedupe IS the idempotency); no at-least-once redelivery surface exists.",
			"synchronous-dispatch",
		},
		{
			"crush-daily",
			"waive signing",
			"single-operator deployment with a local journal; tamper-proofing buys nothing (ADR 0006)",
			"locality",
		},
		{
			"crush-daily",
			"waive dedup",
			"the Watermill bus is the non-persistent in-process GoChannel (NewEventBus without WithBackend): nothing is stored, so there is no stream to resume and no redelivery",
			"synchronous-dispatch",
		},
		{
			"KeyHolderAI",
			"B014",
			"No OTel middleware wired, by intent (features.tracing: off) — single-process service, no distributed traces to correlate.",
			"single-user",
		},
		{
			"webphone",
			"F005",
			"Every event is stamped schema v1 (the WithSchemaVersion train, 2026-11-10); an upcaster registry is born with the FIRST v2 event, not before — registering one now would be an empty ritual.",
			"schema-v1",
		},
		{
			"graph-features-language",
			"F005",
			"the fixtures stamp explicit schemaVersion 1 (the initial version); upcasters translate pre-v2 stored events and only exist after a first schema change, which frozen test scaffolding never undergoes",
			"schema-v1",
		},
		{
			"crush-daily",
			"waive schema",
			"no payload schema has changed since WithSchemaVersion(1); an upcaster arrives with the first breaking change",
			"schema-v1",
		},
		{
			"journal",
			"F007",
			"Command-ID dedup middleware is for at-least-once transport, which the synchronous CLI path lacks.",
			"synchronous-dispatch",
		},
		{"fixture", "locality", "the store only ever runs on localhost behind the dev proxy", "locality"},
		{
			"fixture",
			"synchronous",
			"dispatch is synchronous, so no command is ever delivered twice",
			"synchronous-dispatch",
		},
	}

	for _, tc := range refused {
		class, _, hit := refusedReason(tc.reason)
		if !hit {
			t.Errorf("%s %s: reason must be refused:\n%s", tc.repo, tc.where, tc.reason)
			continue
		}
		if class != tc.class {
			t.Errorf("%s %s: class = %q, want %q", tc.repo, tc.where, class, tc.class)
		}
	}

	accepted := []struct{ repo, reason string }{
		{
			"crm",
			"The only timer is the gcontacts sync-token backoff — a short-lived retry delay, not a durable business deadline.",
		},
		{
			"browser-history",
			"Local-render contract: api converts UTC to local at format boundaries BY DESIGN (pinned by localtime_render_test.go)",
		},
		{
			"KeyHolderAI",
			"Simulation/wager timing (turn expiry, penalty days) is in-process by design in this game backend; durable scheduling is the same v5/system-scale roadmap decision as A009/F015, not a lint fix.",
		},
		{"fixture", "signed journal ships with the audit module (TODO_LIST row 42)"},
		{"fixture", "tests run synchronously; the pool size is 1"},
		{"fixture", "revisit on the first schemaVersion bump"},
	}

	for _, tc := range accepted {
		if class, _, hit := refusedReason(tc.reason); hit {
			t.Errorf("%s: reason must be accepted, refused as %q:\n%s", tc.repo, class, tc.reason)
		}
	}
}
