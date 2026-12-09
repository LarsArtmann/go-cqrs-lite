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

// attachCommandTriggers re-stamps the derived triggers onto the built catalog:
// catalog Build renders messages through a copier that predates the Triggers
// field and silently drops it, so the option-set causal edges are reapplied
// from the registrations here. Idempotent once the copier carries the field.
func attachCommandTriggers(cat *catalog.Catalog, sys *system.System, domain system.DomainConfig) {
	triggers := declaredCommandTriggers(sys, domain)
	if len(triggers) == 0 {
		return
	}

	for si := range cat.Services {
		cmds := cat.Services[si].Commands

		for ci := range cmds {
			if refs, declared := triggers[cmds[ci].ID]; declared {
				cat.Services[si].Commands[ci].Triggers = refs
			}
		}
	}
}

// declaredCommandTriggers maps each registered command type to the trigger
// refs its declared Emits produce; commands without Emits are absent.
func declaredCommandTriggers(sys *system.System, domain system.DomainConfig) map[catalog.MessageID][]catalog.Ref {
	triggers := make(map[catalog.MessageID][]catalog.Ref)

	for _, reg := range sys.CommandRegistrations() {
		if len(reg.Emits) == 0 {
			continue
		}

		triggers[catalog.MessageID(reg.Type)] = causalTriggerRefs(reg, domain)
	}

	return triggers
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
