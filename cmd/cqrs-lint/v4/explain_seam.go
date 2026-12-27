package main

import "strings"

// renderDispatchSeamNote documents rules.dispatch-seam under the RULES
// table: its two shapes and what declaring the seam turns on.
func renderDispatchSeamNote(b *strings.Builder) {
	b.WriteString("\n")
	b.WriteString("  dispatch-seam names the application's ONE dispatch entry, where every\n")
	b.WriteString("  command's tracing ids are stamped, as \"<import path>.<Function>\" or\n")
	b.WriteString("  \"<import path>.<Type>.<Method>\". Declared, B032 stays silent for a\n")
	b.WriteString("  command.New whose value reaches that entry inside the same function: directly,\n")
	b.WriteString("  through one local variable, or through a wrapper of the same package that\n")
	b.WriteString("  reaches it (at most two wrapper levels). A package where every dispatch reaches\n")
	b.WriteString("  the seam is exempt as a whole; a command built there and dispatched around the\n")
	b.WriteString("  seam elsewhere is not seen. The doctor counts the dispatch sites through the\n")
	b.WriteString("  seam and those bypassing it.\n")
}

// ruleConfigNotes documents, per rule, the config key that changes what it
// reports; the explain card of the rule shows it under the description.
//
//nolint:gochecknoglobals // read-only documentation table
var ruleConfigNotes = map[string]string{
	"B032": "rules.dispatch-seam names the application's ONE dispatch entry; a " +
		"command.New whose value reaches it inside the same function, directly or through " +
		"a wrapper of the same package, is not reported, nor is any command.New of a package " +
		"where every dispatch reaches the seam (see the RULES section of `cqrs-lint explain`).",
}
