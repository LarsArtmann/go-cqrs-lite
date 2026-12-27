package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/policy"
)

func setupExplainCommand(cli *cmdguard.CLI[AppConfig]) error {
	cmd, err := cmdguard.NewCommand(
		"explain",
		cmdguard.NoFlags{},
		func(ctx context.Context, _ *AppConfig, _ cmdguard.NoFlags) error {
			args := cmdguard.ArgsFromContext(ctx)
			if len(args) == 0 {
				fmt.Print(renderExplain())

				return nil
			}

			return renderRuleExplanations(os.Stdout, args)
		},
		cmdguard.WithShort(
			"Explain the .cqrs-lint.json config format, all keys, presets, and features; "+
				"pass rule IDs (e.g. `explain E004`) for per-rule documentation",
		),
		cmdguard.WithMaximumArgs(8),
	)
	return registerCommand(cli, "explain", cmd, err)
}

// presetDescriptions maps preset names to human-readable descriptions.
// These explain WHY each preset exists and WHEN to use it.
//
//nolint:gochecknoglobals // read-only documentation table
var presetDescriptions = map[analyzer.ConfigPreset]string{
	analyzer.PresetLocalCLI:         "Tools without a network server: pins server=false. Every rule stays armed (ADR-0170).",
	analyzer.PresetProduction:       "Deployed services: pins server=true and tracing=on for production safety.",
	analyzer.PresetLibrary:          "Library/SDK modules consumed by other Go programs: pins server=false. Every rule stays armed (ADR-0170).",
	analyzer.PresetLibraryFramework: "Former framework variant; identical to library since ADR-0170. Use library.",
	analyzer.PresetReadOnly:         "Event/query consumers that never dispatch commands.",
	analyzer.PresetV5Ready:          "v5 migration complete (or a hard deadline): escalates V007 (v5-removed APIs) to error so it blocks CI.",
}

func renderExplain() string {
	var b strings.Builder

	renderConfigFileSection(&b)
	renderTopLevelKeys(&b)
	renderPresets(&b)
	renderFeatures(&b)
	renderRulesConfig(&b)
	renderHealthConfig(&b)
	renderScorecardConfig(&b)
	renderPolicyConfig(&b)
	renderBaselineConfig(&b)
	renderResolutionOrder(&b)
	renderSuppressionSyntax(&b)

	return b.String()
}

// writeSectionHeader writes a titled section header: the title, an
// underline of box-drawing dashes matching its length, and a blank line.
func writeSectionHeader(b *strings.Builder, title string) {
	b.WriteString(title + "\n")
	b.WriteString(strings.Repeat("─", len(title)) + "\n")
	b.WriteString("\n")
}

// renderTable writes an aligned table with box-drawing separators.
// All columns except the last are left-padded to auto-computed widths.
// The last column is unpadded. Terminated by a blank line.
func renderTable(b *strings.Builder, headers []string, rows [][]string) {
	widths := columnWidths(headers, rows)

	writeTableRow(b, widths, headers)
	writeTableSeparator(b, widths)
	for _, row := range rows {
		writeTableRow(b, widths, row)
	}

	b.WriteString("\n\n")
}

// columnWidths computes the max width for each column except the last from
// the header and row content. The last column width is the header length only.
func columnWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i := 0; i+1 < len(headers) && i < len(row); i++ {
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
	}
	return widths
}

// writeTableRow writes one row of an aligned table. All columns except the
// last are left-padded to widths[i].
func writeTableRow(b *strings.Builder, widths []int, cells []string) {
	b.WriteString("  ")
	for i, cell := range cells {
		if i > 0 {
			b.WriteString("  ")
		}
		if i+1 < len(widths) {
			fmt.Fprintf(b, "%-*s", widths[i], cell)
		} else {
			b.WriteString(cell)
		}
	}
	b.WriteString("\n")
}

// writeTableSeparator writes a dashed separator row matching column widths.
func writeTableSeparator(b *strings.Builder, widths []int) {
	sep := make([]string, len(widths))
	for i := range widths {
		sep[i] = strings.Repeat("─", widths[i])
	}
	writeTableRow(b, widths, sep)
}

func renderConfigFileSection(b *strings.Builder) {
	//art-dupl:accept documentation section — content literals, not logic duplication
	writeSectionHeader(b, "CONFIG FILE")
	b.WriteString("  Location:  .cqrs-lint.json (in the directory where you run cqrs-lint)\n")
	b.WriteString("  Format:    JSON with Comments (JSONC)\n")
	b.WriteString("             // line comments and /* block comments */ are supported.\n")
	b.WriteString(
		"             Comments are stripped before parsing — document every setting inline.\n",
	)
	b.WriteString("\n")
	b.WriteString("  Example:\n")
	b.WriteString("    {\n")
	b.WriteString("      // Use the production preset for deployed services\n")
	b.WriteString("      \"preset\": \"production\",\n")
	b.WriteString("\n")
	b.WriteString("      // Only show warnings and errors (hide info-level noise)\n")
	b.WriteString("      \"min-severity\": \"warning\",\n")
	b.WriteString("\n")
	b.WriteString("      \"rules\": {\n")
	b.WriteString(
		"        // D002 is a false positive: our API structs mirror Discord's snake_case\n",
	)
	b.WriteString("        \"disable\": [\"D002\"]\n")
	b.WriteString("      }\n")
	b.WriteString("    }\n")
	b.WriteString("\n")
	b.WriteString("\n")
}

// topLevelKey describes one top-level config key.
type topLevelKey struct {
	key         string
	typ         string
	def         string
	description string
}

//
//nolint:gochecknoglobals // read-only documentation table
var topLevelKeys = []topLevelKey{
	{"preset", "string", `""`, "Named set of feature-flag and rule defaults (see PRESETS below)"},
	{
		"min-severity",
		"string",
		`"info"`,
		"Minimum severity to show: info, warning, error, critical",
	},
	{"min-confidence", "string", `"low"`, "Minimum confidence to show: low, medium, high"},
	{"format", "string", `"text"`, "Output format: " + formatList(formatsLint)},
	{
		"exclude",
		"string",
		`""`,
		"Glob patterns to exclude (comma-separated). Supports: **/*.go (path glob), *_test.go (filename glob), vendor/ (substring)",
	},
	{"exclude-rules", "string", `""`, "Rule IDs to exclude (comma-separated, e.g. \"C007,A001\")"},
	{"color", "string", `"auto"`, "Color output: auto, always, never"},
	{"group-by", "string", `""`, "Group findings by: none, module, aggregate"},
	{
		"baseline",
		"string",
		`""`,
		"Path to a findings baseline; only findings absent from it are reported (see BASELINE below)",
	},
	{
		"update-baseline",
		"bool",
		`false`,
		"Rewrite the baseline from this run (requires baseline); exits 0 without reporting",
	},
	{"features", "object", "{}", "Override auto-detected feature profile (see FEATURES below)"},
	{"rules", "object", "{}", "Rule-specific configuration (see RULES below)"},
	{"health", "object", "{}", "Health-score tuning (see HEALTH below)"},
	{"scorecard", "object", "{}", "Scorecard settings: recorded waivers (see SCORECARD below)"},
	{"policy", "object", "{}", "Owner waivers for locked rules (see POLICY below)"},
	{
		"typed-info",
		"string",
		`"auto"`,
		"Typed confirmation tier for rules that need type info: auto, on, off",
	},
}

func renderTopLevelKeys(b *strings.Builder) {
	writeSectionHeader(b, "TOP-LEVEL KEYS")

	rows := make([][]string, len(topLevelKeys))
	for i, k := range topLevelKeys {
		rows[i] = []string{k.key, k.typ, k.def, k.description}
	}

	renderTable(b, []string{"Key", "Type", "Default", "Description"}, rows)
}

func renderPresets(b *strings.Builder) {
	writeSectionHeader(b, "PRESETS")
	b.WriteString("  Presets are convenience bundles. They expand to a set of feature flags,\n")
	b.WriteString("  rule disables, and a severity floor. Explicit config always overrides\n")
	b.WriteString("  preset values. The severity floor is a LOWER BOUND — you can raise it\n")
	b.WriteString("  (e.g. to \"error\") but cannot lower it below the preset floor.\n")
	b.WriteString("\n")

	names := analyzer.ValidPresetNames()

	for _, name := range names {
		preset := analyzer.ConfigPreset(name)
		def := analyzer.ResolvePresetDefinition(preset)
		desc := presetDescriptions[preset]

		fmt.Fprintf(b, "  %s\n", name)
		fmt.Fprintf(b, "    %s\n", desc)

		if f := formatConfigFeatures(def.Features); f != "" {
			fmt.Fprintf(b, "    Features pinned:  %s\n", f)
		}

		if len(def.Rules.Disable) > 0 {
			fmt.Fprintf(b, "    Rules disabled:   %s\n", strings.Join(def.Rules.Disable, ", "))
		}

		if len(def.Rules.SeverityOverrides) > 0 {
			ids := make([]string, 0, len(def.Rules.SeverityOverrides))
			for id := range def.Rules.SeverityOverrides {
				ids = append(ids, id)
			}
			slices.Sort(ids)
			parts := make([]string, 0, len(ids))
			for _, id := range ids {
				parts = append(parts, id+"→"+def.Rules.SeverityOverrides[id])
			}
			fmt.Fprintf(b, "    Severity overrides: %s\n", strings.Join(parts, ", "))
		}

		if def.MinSeverity != "" {
			fmt.Fprintf(b, "    Severity floor:   %s\n", def.MinSeverity)
		}

		b.WriteString("\n")
		fmt.Fprintf(b, "    \"preset\": \"%s\"\n", name)
		b.WriteString("\n\n")
	}
}

// formatConfigFeatures renders a ConfigFeatures as a human-readable list of
// "key=value" pairs, omitting nil fields.
func formatConfigFeatures(cf analyzer.ConfigFeatures) string {
	var parts []string

	if cf.Store != nil {
		parts = append(parts, fmt.Sprintf("store=%s", *cf.Store))
	}
	if cf.CommandFlow != nil {
		parts = append(parts, fmt.Sprintf("command-flow=%s", *cf.CommandFlow))
	}
	if cf.Server != nil {
		parts = append(parts, fmt.Sprintf("server=%t", *cf.Server))
	}
	if cf.SoftDelete != nil {
		parts = append(parts, fmt.Sprintf("soft-delete=%t", *cf.SoftDelete))
	}
	if cf.Tracing != nil {
		parts = append(parts, fmt.Sprintf("tracing=%s", *cf.Tracing))
	}
	if cf.Snapshot != nil {
		parts = append(parts, fmt.Sprintf("snapshot=%s", *cf.Snapshot))
	}
	if cf.Domain != nil {
		parts = append(parts, fmt.Sprintf("domain=%s", *cf.Domain))
	}
	if cf.Monetary != nil {
		parts = append(parts, fmt.Sprintf("monetary=%s", *cf.Monetary))
	}
	if cf.Transport != nil {
		parts = append(parts, fmt.Sprintf("transport=%t", *cf.Transport))
	}
	if cf.ServerLocal != nil {
		parts = append(parts, fmt.Sprintf("server-local=%t", *cf.ServerLocal))
	}
	if cf.AsyncBus != nil {
		parts = append(parts, fmt.Sprintf("async-bus=%t", *cf.AsyncBus))
	}

	return strings.Join(parts, ", ")
}

// ruleConfigKey describes one rules.* config key.
type ruleConfigKey struct {
	key         string
	typ         string
	description string
	example     string
}

//
//nolint:gochecknoglobals // read-only documentation table
var ruleConfigKeys = []ruleConfigKey{
	{
		"disable", "[]string",
		"Rule IDs to suppress project-wide",
		`["P012", "C007"]`,
	},
	{
		"severity-overrides", "map[string]string",
		"Rule ID → severity rewrites (preset v5-ready is sugar for V007=error)",
		`{"V007": "error"}`,
	},
	{
		"external-api-struct-prefixes",
		"[]string",
		"Struct-name prefixes whose JSON tags mirror an external API (Discord, Stripe). Excludes them from D002 mixed-casing check.",
		`["Discord", "Stripe"]`,
	},
	{
		"c008-ignore-fields", "[]string",
		"Field names to exclude from C008 (float64-for-money). Case-insensitive.",
		`["CostEstimate", "PriceIndex"]`,
	},
	{
		"c008-ignore-structs", "[]string",
		"Struct type names to exclude entirely from C008. Case-insensitive.",
		`["PricingMetrics"]`,
	},
	{
		"dispatch-seam", "string",
		"The application's ONE dispatch entry, where commands get their tracing ids; B032 skips a command.New that reaches it in the same function (directly or through a same-package wrapper) and every command.New of a package where every dispatch reaches it",
		`"github.com/larsartmann/crm/internal/app.System.Dispatch"`,
	},
}

func renderRulesConfig(b *strings.Builder) {
	writeSectionHeader(b, "RULES")

	headers := []string{"Key", "Type", "Description"}
	rows := make([][]string, len(ruleConfigKeys))
	for i, r := range ruleConfigKeys {
		rows[i] = []string{r.key, r.typ, r.description}
	}
	widths := columnWidths(headers, rows)

	writeTableRow(b, widths, headers)
	writeTableSeparator(b, widths)

	exampleIndent := strings.Repeat(" ", widths[0]+widths[1]+6)
	for _, r := range ruleConfigKeys {
		writeTableRow(b, widths, []string{r.key, r.typ, r.description})
		fmt.Fprintf(b, "  %sExample: %s\n", exampleIndent, r.example)
	}

	renderDispatchSeamNote(b)

	b.WriteString("\n\n")
}

func renderHealthConfig(b *strings.Builder) {
	writeSectionHeader(b, "HEALTH")
	b.WriteString("  Key       Type    Default  Description\n")
	b.WriteString("  ───       ────    ───────  ───────────\n")
	b.WriteString("  info-cap  int     0 (→20)  Maximum health-score penalty from info findings.\n")
	b.WriteString("                             Set to 0 for the built-in default (20).\n")
	b.WriteString("                             Negative is treated as 0 (no cap).\n")
	b.WriteString("\n")
	b.WriteString("  Example:\n")
	b.WriteString("    {\"health\": {\"info-cap\": 15}}\n")
	b.WriteString("\n\n")
}

func renderScorecardConfig(b *strings.Builder) {
	writeSectionHeader(b, "SCORECARD")
	b.WriteString("  The scorecard.waivers key records per-module adoption refusals.\n")
	b.WriteString("  A waiver is an auditable refusal, NOT a silencer: the row renders in\n")
	b.WriteString("  a WAIVED section with its reason, leaves the coverage denominator\n")
	b.WriteString("  (declared not-applicable), and waiving a used or profile-irrelevant\n")
	b.WriteString("  module is a hard error. When a detectable trigger condition arrives\n")
	b.WriteString("  (a server, an async bus, a transport appears), the waiver is flagged\n")
	b.WriteString("  for re-litigation. An optional reviewed/until date pair\n")
	b.WriteString("  (YYYY-MM-DD) gives a waiver a term: until is its last day, and from\n")
	b.WriteString("  the next day it is expired, renders in an EXPIRED section, counts\n")
	b.WriteString("  again in the denominator and fails the owner policy until it is\n")
	b.WriteString("  renewed or removed.\n")
	b.WriteString("\n")
	b.WriteString("  Key       Type    Required  Description\n")
	b.WriteString("  ───       ────    ────────  ───────────\n")
	b.WriteString("  key       string  yes       Scored catalog key to waive (e.g. \"graph\").\n")
	b.WriteString("                             Run `cqrs-lint scorecard` for the key list.\n")
	b.WriteString("  reason    string  yes       Why the module has no place in this domain.\n")
	b.WriteString("  trigger   string  no        Revisit condition; a waiver without one\n")
	b.WriteString("                             renders with a visible gap. Strongly\n")
	b.WriteString("                             recommended — a trigger-less waiver is a\n")
	b.WriteString("                             permanent pin by accident.\n")
	b.WriteString("  reviewed  string  no        Date the waiver was last confirmed.\n")
	b.WriteString("  until     string  no        Last day the waiver counts (needs reviewed).\n")
	b.WriteString("\n")
	b.WriteString("  Example:\n")
	b.WriteString("    {\"scorecard\": {\"waivers\": [\n")
	b.WriteString("      {\"key\": \"graph\",\n")
	b.WriteString("       \"reason\": \"no traversal-heavy read models\",\n")
	b.WriteString("       \"trigger\": \"variable-depth queries appear\"}\n")
	b.WriteString("    ]}}\n")
	b.WriteString("\n")
	b.WriteString("  Waivers are read from the scored project's own .cqrs-lint.json\n")
	b.WriteString("  (run cqrs-lint from the project root); a config in the operator's\n")
	b.WriteString("  cwd fills only keys the project did not record.\n")
	b.WriteString("\n\n")
}

func renderBaselineConfig(b *strings.Builder) {
	writeSectionHeader(b, "BASELINE")

	b.WriteString(
		"  A checked-in findings baseline records findings you have already adjudicated,\n",
	)
	b.WriteString("  so a run reports only NEW findings. Matching keys on rule, project-relative\n")
	b.WriteString("  file, line, and column; moving a finding shows up as one new finding plus\n")
	b.WriteString("  one shrunk entry, which is the intended drift signal.\n")
	b.WriteString("\n")
	b.WriteString("  \"baseline\": \".cqrs-lint-baseline.json\"\n")
	b.WriteString("  \"update-baseline\": false\n")
	b.WriteString("\n")
	b.WriteString("  Behavior:\n")
	b.WriteString("    - findings present in the baseline are hidden and cannot fail the build\n")
	b.WriteString("    - findings absent from the baseline are reported and gate the exit code\n")
	b.WriteString("    - entries with no matching finding print a \"Baseline shrunk\" notice\n")
	b.WriteString(
		"    - --update-baseline rewrites the file (sorted, deterministic) and exits 0;\n",
	)
	b.WriteString("      it requires --baseline and preserves existing reason fields\n")
	b.WriteString("    - the health score still counts baselined findings (baselining never\n")
	b.WriteString("      inflates the score)\n")
	b.WriteString("\n")
}

func renderResolutionOrder(b *strings.Builder) {
	writeSectionHeader(b, "CONFIG RESOLUTION ORDER")
	b.WriteString("  Settings are resolved in this order (later overrides earlier):\n")
	b.WriteString("\n")
	b.WriteString("    1. Built-in defaults (from struct tags)\n")
	b.WriteString(
		"    2. Preset (if set: features, rule disables, severity overrides, severity floor)\n",
	)
	b.WriteString("    3. Config file (.cqrs-lint.json: explicit overrides)\n")
	b.WriteString("    4. Auto-detection (fills in what's not pinned)\n")
	b.WriteString("    5. CLI flags (highest priority)\n")
	b.WriteString("\n")
	b.WriteString("  Severity floor: the preset's min-severity is a LOWER BOUND.\n")
	b.WriteString("  No shipped preset sets one today; presets carry facts only (ADR-0170).\n")
	b.WriteString(
		"  You can raise it (e.g. to \"error\") but not lower it below the preset floor.\n",
	)
	b.WriteString("\n")
	b.WriteString("  Rule disables from preset and config are UNIONED (never subtracted).\n")
	b.WriteString("  Severity overrides resolve in a fixed order (later wins per rule):\n")
	b.WriteString("  catalog → preset → parent config → local config → domain bias →\n")
	b.WriteString("  --min-severity (filter only, never rewrites severity).\n")
	b.WriteString("  Parent .cqrs-lint.json files (ancestor directories) are also merged\n")
	b.WriteString("  (monorepo config inheritance).\n")
	b.WriteString("\n\n")
}

func renderSuppressionSyntax(b *strings.Builder) {
	//art-dupl:accept documentation section — content literals, not logic duplication
	writeSectionHeader(b, "SUPPRESSION SYNTAX")
	b.WriteString("  Inline (single rule):\n")
	b.WriteString("    //cqrs-lint:ignore(C007) reason text\n")
	b.WriteString("\n")
	b.WriteString("  Inline (multiple rules):\n")
	b.WriteString("    //cqrs-lint:ignore(C007,A001) reason text\n")
	b.WriteString("\n")
	b.WriteString("  Block:\n")
	b.WriteString("    //cqrs-lint:ignore-start\n")
	b.WriteString("    ...code...\n")
	b.WriteString("    //cqrs-lint:ignore-end\n")
	b.WriteString("\n")
	b.WriteString("  Block (specific rules):\n")
	b.WriteString("    //cqrs-lint:ignore-start(C007,A001)\n")
	b.WriteString("    ...code...\n")
	b.WriteString("    //cqrs-lint:ignore-end\n")
	b.WriteString("\n")
	b.WriteString("  Disable project-wide via config:\n")
	b.WriteString("    {\"rules\": {\"disable\": [\"P012\"]}}\n")
	b.WriteString("\n")
	b.WriteString("  Both //cqrs-lint: and // cqrs-lint: (with space) are accepted.\n")
	b.WriteString("  Place inline suppressions on the line above the code or at end of line.\n")
}

// renderPolicyConfig documents the owner policy and the waiver block.
func renderPolicyConfig(b *strings.Builder) {
	writeSectionHeader(b, "POLICY")
	b.WriteString("  Ten rules are locked by the owner policy (ADR-0170). A project\n")
	b.WriteString("  config cannot disable them, demote them to info, or accept a\n")
	b.WriteString("  refused reason for them. The lint exits non-zero on a violation:\n")
	b.WriteString("  locked: " + strings.Join(policy.LockedIDs(), ", ") + "\n")
	b.WriteString("\n")
	b.WriteString("  Refused reason classes (checked in rules.disable-reasons,\n")
	b.WriteString("  scorecard.waivers[].reason and policy.owner-waivers[].reason):\n")
	for _, class := range policy.RefusedReasonClasses() {
		b.WriteString("    " + class + "\n")
	}
	b.WriteString("\n")
	b.WriteString("  Key              Type    Required  Description\n")
	b.WriteString("  ───              ────    ────────  ───────────\n")
	b.WriteString("  owner-waivers    list    no        One entry per locked rule the owner\n")
	b.WriteString("                             accepted a fallback for.\n")
	b.WriteString("    rule           string  yes       Locked rule ID (e.g. \"S003\").\n")
	b.WriteString("    reason         string  yes       What the owner accepted.\n")
	b.WriteString("    until          string  no        Last day the waiver holds, YYYY-MM-DD.\n")
	b.WriteString("                             An expired waiver is a violation.\n")
	b.WriteString("\n")
	b.WriteString("  A waived disable also needs its rules.disable-reasons entry.\n")
	b.WriteString("\n")
	b.WriteString("  Example:\n")
	b.WriteString("    {\"policy\": {\"owner-waivers\": [\n")
	b.WriteString("      {\"rule\": \"S003\",\n")
	b.WriteString("       \"reason\": \"signed journal ships with the audit module\",\n")
	b.WriteString("       \"until\": \"2027-04-01\"}\n")
	b.WriteString("    ]}}\n")
	b.WriteString("\n\n")
}
