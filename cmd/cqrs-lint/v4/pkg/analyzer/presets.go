package analyzer

import "sort"

// ConfigFeatures mirrors FeatureProfile but uses pointer fields so the config
// loader can distinguish "user did not set this" (nil) from "user set the zero
// value". Each non-nil field overrides the auto-detected value.
type ConfigFeatures struct {
	Store       *StoreSpec       `json:"store,omitempty"`
	CommandFlow *CommandFlowKind `json:"command-flow,omitempty"`
	Server      *bool            `json:"server,omitempty"`
	SoftDelete  *bool            `json:"soft-delete,omitempty"`
	Tracing     *TracingKind     `json:"tracing,omitempty"`
	Snapshot    *SnapshotKind    `json:"snapshot,omitempty"`
	Domain      *DomainKind      `json:"domain,omitempty"`
	Monetary    *MonetaryKind    `json:"monetary,omitempty"`
	Transport   *bool            `json:"transport,omitempty"`
	ServerLocal *bool            `json:"server-local,omitempty"`
	AsyncBus    *bool            `json:"async-bus,omitempty"`
}

// ConfigPreset is a named set of feature-flag defaults. Presets are sugar:
// they expand to ConfigFeatures values, and explicit flags always override.
// The flags are the source of truth; presets are convenience.
type ConfigPreset string

const (
	PresetNone ConfigPreset = ""
	// PresetLocalCLI is for tools without a network server: it pins
	// Server=false and nothing else. Since ADR-0170 (2026-11-28) a local tool
	// is held to the same defaults as any other deployment, so tracing,
	// metrics, delivery and dedup rules stay armed and no severity floor hides
	// info findings.
	PresetLocalCLI ConfigPreset = "local-cli"
	// PresetProduction is for deployed services: pins Server=true (concurrency
	// and network exposure are real) and Tracing=on (observability matters).
	// Leaves persistence/command/snapshot choices to auto-detection so it fits
	// any backend.
	PresetProduction ConfigPreset = "production"
	// PresetLibrary is for modules consumed by other Go programs that run no
	// server of their own: it pins Server=false. Since ADR-0170 (2026-11-28) a
	// library's own journals, dispatch and documentation are held to the same
	// defaults as an application's, so the preset no longer pins tracing,
	// command flow or snapshots and no longer disables catalog, encryption or
	// signing rules. A library that ships a server overrides `server: true`.
	PresetLibrary ConfigPreset = "library"
	// PresetReadOnly is the narrowest preset: it only pins CommandFlow to
	// read-only, suppressing idempotency and command-flow rules. Use it when a
	// service consumes events/queries but never dispatches commands.
	PresetReadOnly ConfigPreset = "read-only"
	// PresetLibraryFramework is the former "framework" variant of
	// PresetLibrary. Since ADR-0170 (2026-11-28) it is identical to
	// PresetLibrary: a framework's own code is held to the same defaults as any
	// other library, and adoption coaching is no longer muted for it. The name
	// stays valid so existing configs load; new configs use "library".
	PresetLibraryFramework ConfigPreset = "library-framework"
	// PresetV5Ready is for projects whose go-cqrs-lite v5 migration is complete
	// (or that want a hard migration deadline): it escalates V007
	// (v5-removed-API usage) from warning to error so findings block CI.
	// Nothing is disabled — the default stays untouched for everyone else;
	// this preset is the opt-in escalation mechanism. Pin more overrides via
	// rules.severity-overrides in .cqrs-lint.json (config wins over preset).
	PresetV5Ready ConfigPreset = "v5-ready"
)

// PresetDefinition is the single source of truth for a named preset. It bundles
// the feature flags, rule disables, and severity floor that together express
// "what kind of project is this?" Both the init command (which generates
// .cqrs-lint.json) and the runtime (which resolves the config) read from
// PresetDefinitions, eliminating the split-brain drift that occurred when init
// used hardcoded JSON strings and the runtime used a separate Go map.
type PresetDefinition struct {
	Features ConfigFeatures `json:"features,omitzero"`
	Rules    RulesConfig    `json:"rules,omitzero"`
	// MinSeverity sets the lowest severity shown (e.g. "warning" hides info).
	// Empty means use the default ("info").
	MinSeverity string `json:"min-severity,omitempty"`
}

// PresetDefinitions is the canonical map of preset names to their full
// definitions. This is the ONLY place presets are defined — init generates
// config files from it, and the runtime resolves features + rules from it.
//
// Rule-disable lists encode rules that are known false-positives for the
// preset's project type (e.g. server-infrastructure adoption rules for a
// local CLI). They are applied as defaults; explicit config disables are
// added on top (union), never subtracted.
//
//nolint:gochecknoglobals // read-only lookup table
var PresetDefinitions = map[ConfigPreset]PresetDefinition{
	PresetLocalCLI: {
		Features: ConfigFeatures{
			Server: new(false),
		},
	},
	PresetProduction: {
		Features: ConfigFeatures{
			Server:  new(true),
			Tracing: new(TracingOn),
		},
	},
	PresetLibrary: {
		Features: ConfigFeatures{
			Server: new(false),
		},
		Rules: RulesConfig{
			// Structural exceptions for a module that runs no server of its
			// own. Everything the owner policy covers (ADR-0170: catalog,
			// encryption, signing, tracing, metrics, idempotency, schema)
			// stays armed; those rules left this list on 2026-11-28.
			//
			// E003/E016: a library's domain package legitimately mixes
			//   command/event/fold concerns, and E016 is server-mode anyway.
			// F010/F011/F015/F022-F026: layout and delivery strategy is the
			//   deploying application's choice, not the library's.
			// F031: scan truncation (WithDefaultLimit is the operator's call).
			// V007/F030: a library legitimately references surfaces that v5
			//   removes (backward-compat re-exports, deprecated shells) while
			//   v4 still ships them, parity with IsLibrarySelfLint.
			Disable: []string{
				"E003",
				"E016", // architecture: domain-package mixing
				"F010",
				"F011", // adoption coaching (consumer's job)
				"F015",
				"F022",
				"F023",
				"F024",
				"F025",
				"F026", // metaengine coaching (consumer's deployment choice)
				"F030", // deleted-module imports (compat surfaces the library still documents)
				"F031", // scan-truncation nudge (WithDefaultLimit is the operator's call)
				"V007", // v5-removed-API self-reference (compat surface)
			},
		},
	},
	PresetReadOnly: {
		Features: ConfigFeatures{
			CommandFlow: new(CommandFlowReadOnly),
		},
	},
	PresetLibraryFramework: {
		Features: ConfigFeatures{
			Server: new(false),
		},
		Rules: RulesConfig{
			// Identical to PresetLibrary since ADR-0170 (2026-11-28); kept as
			// its own entry so the name stays valid for existing configs.
			// Structural exceptions for a module that runs no server of its
			// own. Everything the owner policy covers (ADR-0170: catalog,
			// encryption, signing, tracing, metrics, idempotency, schema)
			// stays armed; those rules left this list on 2026-11-28.
			//
			// E003/E016: a library's domain package legitimately mixes
			//   command/event/fold concerns, and E016 is server-mode anyway.
			// F010/F011/F015/F022-F026: layout and delivery strategy is the
			//   deploying application's choice, not the library's.
			// F031: scan truncation (WithDefaultLimit is the operator's call).
			// V007/F030: a library legitimately references surfaces that v5
			//   removes (backward-compat re-exports, deprecated shells) while
			//   v4 still ships them, parity with IsLibrarySelfLint.
			Disable: []string{
				"E003",
				"E016", // architecture: domain-package mixing
				"F010",
				"F011", // adoption coaching (consumer's job)
				"F015",
				"F022",
				"F023",
				"F024",
				"F025",
				"F026", // metaengine coaching (consumer's deployment choice)
				"F030", // deleted-module imports (compat surfaces the library still documents)
				"F031", // scan-truncation nudge (WithDefaultLimit is the operator's call)
				"V007", // v5-removed-API self-reference (compat surface)
			},
		},
	},
	PresetV5Ready: {
		Rules: RulesConfig{
			// The whole point of the preset: v5-removed-API usage escalates
			// to error so it blocks CI. Flows through the same severity
			// choke point as domain bias (post-detection, pre-filter), so
			// --min-severity=error catches it and triage behavior is unchanged.
			SeverityOverrides: map[string]string{"V007": "error"},
		},
	},
}

// ValidPresetNames returns the sorted list of valid preset names (excluding the
// empty default). Used by init for error messages and by validation to detect
// typos in the "preset" config key.
func ValidPresetNames() []string {
	names := make([]string, 0, len(PresetDefinitions))
	for name := range PresetDefinitions {
		names = append(names, string(name))
	}
	sort.Strings(names)
	return names
}

// IsKnownPreset reports whether name is a recognized preset (including the
// empty default PresetNone).
func IsKnownPreset(name ConfigPreset) bool {
	if name == PresetNone {
		return true
	}
	_, ok := PresetDefinitions[name]
	return ok
}

// ResolvePresetDefinition returns the full definition for a preset name.
// Returns a zero PresetDefinition (no overrides) for PresetNone or unknown
// names. Unknown names should be caught by validation before reaching here.
func ResolvePresetDefinition(name ConfigPreset) PresetDefinition {
	if name == PresetNone {
		return PresetDefinition{}
	}
	return PresetDefinitions[name]
}

// ResolvePreset returns the ConfigFeatures for a preset name.
// Returns an empty ConfigFeatures (no overrides) for PresetNone or unknown names.
func ResolvePreset(name ConfigPreset) ConfigFeatures {
	return ResolvePresetDefinition(name).Features
}
