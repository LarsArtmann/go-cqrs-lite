package systemcatalog

import (
	"maps"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// implicitMessageVersion is the version every catalog message builder stamps
// when no WithVersion was given. A map override that materializes with it is
// read as "version not curated", so the derived declaration survives.
const implicitMessageVersion catalog.Version = "1.0.0"

// derivedMessages builds the full message inventory: registered commands
// (sorted), registered queries (sorted), then the declared event universe
// (sorted) with Schema versions stamped where declared. Every message is
// derived first; enricher options and map overrides are layered on top.
func derivedMessages(sys *system.System, domain system.DomainConfig, cfg config) []catalog.Message {
	ids := inventoryIDs(sys, domain)
	msgs := derivedCommandConfigs(sys, cfg)
	msgs = append(msgs, derivedQueryConfigs(sys, cfg)...)
	msgs = append(msgs, derivedEventConfigs(domain, cfg)...)

	derived := materializeMessages(cfg.serviceID, msgs...)
	if len(cfg.overrides) == 0 {
		return derived
	}

	return mergeOverrides(derived, materializeMessages(cfg.serviceID, overrideConfigs(ids, cfg)...))
}

// inventoryIDs lists the derived message ids in inventory order: commands,
// queries, then events. It pairs positionally with the derived configs.
func inventoryIDs(sys *system.System, domain system.DomainConfig) []catalog.MessageID {
	cmdRegs := sys.CommandRegistrations()
	qryRegs := sys.QueryRegistrations()
	ids := make([]catalog.MessageID, 0, len(cmdRegs)+len(qryRegs)+len(domain.Events)+len(domain.Schema))

	for _, reg := range cmdRegs {
		ids = append(ids, catalog.MessageID(reg.Type))
	}

	for _, reg := range qryRegs {
		ids = append(ids, catalog.MessageID(reg.Type))
	}

	for _, evtType := range eventUniverse(domain) {
		ids = append(ids, catalog.MessageID(evtType))
	}

	return ids
}

func derivedCommandConfigs(sys *system.System, cfg config) []catalog.MessageConfig {
	regs := sys.CommandRegistrations()
	msgs := make([]catalog.MessageConfig, 0, len(regs))

	for _, reg := range regs {
		msgID := catalog.MessageID(reg.Type)
		msgs = append(msgs, catalog.CommandFromSchema(
			msgID,
			schemaForType(reg.PayloadType),
			enricherOptions(catalog.CommandMessage, msgID, cfg)...,
		))
	}

	return msgs
}

func derivedQueryConfigs(sys *system.System, cfg config) []catalog.MessageConfig {
	regs := sys.QueryRegistrations()
	msgs := make([]catalog.MessageConfig, 0, len(regs))

	for _, reg := range regs {
		msgID := catalog.MessageID(reg.Type)
		msgs = append(msgs, catalog.QueryFromSchema(
			msgID,
			schemaForType(reg.PayloadType),
			enricherOptions(catalog.QueryMessage, msgID, cfg)...,
		))
	}

	return msgs
}

func derivedEventConfigs(domain system.DomainConfig, cfg config) []catalog.MessageConfig {
	schemaVersions := map[event.Type]string{}
	for _, declared := range domain.Schema {
		schemaVersions[declared.Type()] = declared.CurrentVersion().String()
	}

	universe := eventUniverse(domain)
	msgs := make([]catalog.MessageConfig, 0, len(universe))

	for _, evtType := range universe {
		msgID := catalog.MessageID(evtType)
		opts := make([]catalog.MessageOption, 0, 2)

		if version, declared := schemaVersions[evtType]; declared {
			opts = append(opts, catalog.WithVersion(version))
		}

		opts = append(opts, enricherOptions(catalog.EventMessage, msgID, cfg)...)

		msgs = append(msgs, catalog.EventFromSchema(msgID, catalog.Sends, nil, opts...))
	}

	return msgs
}

// enricherOptions returns the options the per-kind enrichers contribute.
func enricherOptions(
	kind catalog.MessageKind,
	msgID catalog.MessageID,
	cfg config,
) []catalog.MessageOption {
	var opts []catalog.MessageOption

	for _, enricher := range cfg.enrichers[kind] {
		opts = append(opts, enricher(msgID)...)
	}

	return opts
}

// overrideConfigs lists the overrides for the derived messages, in inventory
// order. Overrides naming an unknown id are ignored: the derived inventory
// stays the source of truth for WHAT exists.
func overrideConfigs(ids []catalog.MessageID, cfg config) []catalog.MessageConfig {
	var overrides []catalog.MessageConfig

	for _, msgID := range ids {
		if override, curated := cfg.overrides[string(msgID)]; curated {
			overrides = append(overrides, override)
		}
	}

	return overrides
}

// registerMessages adds materialized messages to a service already created
// by Builder.AddService.
func registerMessages(b *catalog.Builder, serviceID catalog.ServiceID, msgs []catalog.Message) {
	for _, msg := range msgs {
		switch msg.Kind { //nolint:exhaustive // unknown kinds cannot be registered
		case catalog.CommandMessage:
			b.Registry().AddCommand(serviceID, msg)
		case catalog.EventMessage:
			b.Registry().AddEvent(serviceID, msg)
		case catalog.QueryMessage:
			b.Registry().AddQuery(serviceID, msg)
		}
	}
}

// materializeMessages renders opaque message configs into catalog.Messages
// on a throwaway builder. MessageConfig is opaque by design, so rendering is
// the only way to read what an override actually set.
func materializeMessages(serviceID catalog.ServiceID, msgs ...catalog.MessageConfig) []catalog.Message {
	if len(msgs) == 0 {
		return nil
	}

	stage := catalog.NewBuilder(string(serviceID), string(implicitMessageVersion))
	stage.AddService(serviceID, "", "", "", msgs...)

	for _, svc := range stage.Build().Services {
		if svc.ID != serviceID {
			continue
		}

		return slices.Concat(svc.Commands, svc.Events, svc.Queries)
	}

	return nil
}

// mergeOverrides layers each override over the derived message with the
// same id and kind. A derived message without an override is kept as is.
func mergeOverrides(derived, overrides []catalog.Message) []catalog.Message {
	curated := make(map[messageKey]catalog.Message, len(overrides))
	for _, override := range overrides {
		curated[messageKeyOf(override)] = override
	}

	merged := make([]catalog.Message, len(derived))
	for i, msg := range derived {
		merged[i] = msg

		if override, ok := curated[messageKeyOf(msg)]; ok {
			merged[i] = mergeMessage(msg, override)
		}
	}

	return merged
}

type messageKey struct {
	kind catalog.MessageKind
	id   catalog.MessageID
}

func messageKeyOf(msg catalog.Message) messageKey {
	return messageKey{kind: msg.Kind, id: msg.ID}
}

// mergeMessage applies the override contract: identity (kind, id, direction)
// is derived; every field the override sets wins; the rest keeps the derived
// value. A version equal to the builder default counts as not set.
func mergeMessage(derived, override catalog.Message) catalog.Message {
	merged := derived
	merged.Name = pickName(derived.Name, override.Name)

	if override.Version != "" && override.Version != implicitMessageVersion {
		merged.Version = override.Version
	}

	if override.Summary != "" {
		merged.Summary = override.Summary
	}

	if override.Deprecated {
		merged.Deprecated = true
		merged.Deprecation = override.Deprecation
	}

	if override.RequestBodyMediaType != "" {
		merged.RequestBodyMediaType = override.RequestBodyMediaType
	}

	mergeMessageLists(&merged, override)
	mergeMessageMaps(&merged, override)

	return merged
}

func pickName(derived, override catalog.Name) catalog.Name {
	if override != "" {
		return override
	}

	return derived
}

func mergeMessageLists(merged *catalog.Message, override catalog.Message) {
	merged.Owners = slices.Concat(merged.Owners, override.Owners)

	setPointer(&merged.Schema, override.Schema)
	setPointer(&merged.RequestBodySchema, override.RequestBodySchema)
	setPointer(&merged.Operation, override.Operation)
	setPointer(&merged.Repository, override.Repository)

	setList(&merged.Schemas, override.Schemas)
	setList(&merged.Examples, override.Examples)
	setList(&merged.Channels, override.Channels)
	setList(&merged.Changelog, override.Changelog)
	setList(&merged.Producers, override.Producers)
	setList(&merged.Consumers, override.Consumers)
	setList(&merged.Responses, override.Responses)
	setList(&merged.Badges, override.Badges)
	setList(&merged.Security, override.Security)
}

func setPointer[T any](dst **T, src *T) {
	if src != nil {
		*dst = src
	}
}

func setList[T any](dst *[]T, src []T) {
	if len(src) > 0 {
		*dst = src
	}
}

func mergeMessageMaps(merged *catalog.Message, override catalog.Message) {
	if len(override.Labels) == 0 {
		return
	}

	labels := make(map[string]string, len(merged.Labels)+len(override.Labels))
	maps.Copy(labels, merged.Labels)
	maps.Copy(labels, override.Labels)
	merged.Labels = labels
}
