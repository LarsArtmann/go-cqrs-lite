package systemcatalog

import (
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// causalTriggerOptions returns the [catalog.WithTriggers] option carrying a
// command registration's declared Emits: one ref per emitted event type,
// with the id and version the derived event message declares. A registration
// without Emits contributes nothing, so its derived message stays identical
// to pre-causal derivation. An emitted type outside the declared event
// universe dangles and is reported by catalog validation.
func causalTriggerOptions(reg system.CommandRegistration, domain system.DomainConfig) []catalog.MessageOption {
	if len(reg.Emits) == 0 {
		return nil
	}

	versions := schemaVersions(domain)
	refs := make([]catalog.Ref, 0, len(reg.Emits))

	for _, evtType := range reg.Emits {
		refs = append(refs, catalog.Ref{
			ID:      catalog.MessageID(evtType),
			Version: catalog.Version(versions[evtType]),
		})
	}

	return []catalog.MessageOption{catalog.WithTriggers(refs...)}
}

// schemaVersions maps each declared Schema event type to its current version
// string: the version the derived event message is stamped with, so trigger
// refs and event messages always name the same version.
func schemaVersions(domain system.DomainConfig) map[event.Type]string {
	versions := make(map[event.Type]string, len(domain.Schema))

	for _, declared := range domain.Schema {
		versions[declared.Type()] = declared.CurrentVersion().String()
	}

	return versions
}
