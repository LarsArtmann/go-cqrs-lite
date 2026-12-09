package systemcatalog

import (
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// causalTriggerOptions wraps [causalTriggerRefs] as the [catalog.WithTriggers]
// message option for a registration. A registration without Emits contributes
// nothing, so its derived message stays identical to pre-causal derivation.
func causalTriggerOptions(reg system.CommandRegistration, domain system.DomainConfig) []catalog.MessageOption {
	if len(reg.Emits) == 0 {
		return nil
	}

	return []catalog.MessageOption{catalog.WithTriggers(causalTriggerRefs(reg, domain)...)}
}

// causalTriggerRefs maps a command registration's declared Emits onto trigger
// refs: one per emitted event type, with the id and version the derived event
// message declares. An emitted type outside the declared event universe
// dangles and is reported by catalog validation.
func causalTriggerRefs(reg system.CommandRegistration, domain system.DomainConfig) []catalog.Ref {
	versions := schemaVersions(domain)
	refs := make([]catalog.Ref, 0, len(reg.Emits))

	for _, evtType := range reg.Emits {
		refs = append(refs, catalog.Ref{
			ID:      catalog.MessageID(evtType),
			Version: catalog.Version(versions[evtType]),
		})
	}

	return refs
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
