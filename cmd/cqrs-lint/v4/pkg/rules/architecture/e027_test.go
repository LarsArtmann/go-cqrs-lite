package architecture_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E027: SQL in application code names an engine-internal table ---

// e027Context builds a syntax-only analysis of the sources, every file
// under the given package path.
func e027Context(t *testing.T, pkgPath string, sources map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, sources)

	// BuildContextFromSource fabricates one package path per file; the
	// engine-module exemption reads the path, so the tests set it.
	for _, gf := range ctx.GoFiles {
		gf.Pkg.PkgPath = pkgPath
	}

	return ctx
}

// e027Findings runs the detector over the sources of one package path.
func e027Findings(t *testing.T, pkgPath string, sources map[string]string) []finding.Finding {
	t.Helper()

	return ruletest.RunDetector(t, architecture.NewE027Detector(e027Context(t, pkgPath, sources)))
}

// e027AssertAnchor fails when the finding is not anchored at the first
// character of site in src (line and column).
func e027AssertAnchor(t *testing.T, f finding.Finding, src, site string) {
	t.Helper()

	offset := strings.Index(src, site)
	if offset < 0 {
		t.Fatalf("the fixture does not contain %q", site)
	}

	line := strings.Count(src[:offset], "\n") + 1
	column := offset - strings.LastIndex(src[:offset], "\n")

	if f.Position.Line != line || f.Position.Column != column {
		t.Errorf("the finding is anchored at %d:%d, want the literal at %d:%d",
			f.Position.Line, f.Position.Column, line, column)
	}
}

// e027NamesTable returns the finding whose message names the table.
func e027NamesTable(t *testing.T, findings []finding.Finding, table string) finding.Finding {
	t.Helper()

	for _, f := range findings {
		if strings.Contains(f.Message, fmt.Sprintf("table %q", table)) {
			return f
		}
	}

	t.Fatalf("no finding names the table %q: %+v", table, findings)

	return finding.Finding{}
}

// e027AssertShape fails when the finding does not carry the rule's fixed
// metadata: warning severity, high confidence, the table in the message,
// the engine suggestion.
func e027AssertShape(t *testing.T, f finding.Finding, table string) {
	t.Helper()

	if f.Severity != finding.SeverityWarning {
		t.Errorf("severity is %s, want warning", f.Severity)
	}

	if f.Confidence != finding.ConfidenceHigh {
		t.Errorf("confidence is %s, want high", f.Confidence)
	}

	if !strings.Contains(f.Message, fmt.Sprintf("names the engine-internal table %q", table)) {
		t.Errorf("the message must name the table %q: %s", table, f.Message)
	}

	if !strings.Contains(f.Suggestion, "engine's API") {
		t.Errorf("the suggestion must name the engine's API: %s", f.Suggestion)
	}
}

// e027AssertSilent asserts that the sources report nothing and, so the
// check is not vacuous, that the control statement beside them reports
// exactly once.
func e027AssertSilent(t *testing.T, sources map[string]string) {
	t.Helper()

	ruletest.AssertRule(t, e027Findings(t, e027AppPkgPath, sources), "E027", 0)

	withControl := maps.Clone(sources)
	withControl["control.go"] = e027ControlSrc

	findings := e027Findings(t, e027AppPkgPath, withControl)
	ruletest.AssertRule(t, findings, "E027", 1)

	if len(findings) == 1 {
		e027AssertShape(t, findings[0], "meta_map")
	}
}

// The maintenance shape: the application deletes the engine's counters.
func TestE027_FiresOnDeleteFromMetaCounter(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"clear.go": e027TrimSrc})
	ruletest.AssertRule(t, findings, "E027", 1)

	if len(findings) != 1 {
		return
	}

	// Anchored at the literal, not at the call.
	e027AssertAnchor(t, findings[0], e027TrimSrc, `"delete from meta_counter where collection = $1"`)
	e027AssertShape(t, findings[0], "meta_counter")

	want := `SQL in application code names the engine-internal table "meta_counter": ` +
		"the engine owns that layout and changes it; read and write through the engine API"
	if findings[0].Message != want {
		t.Errorf("message is %q, want %q", findings[0].Message, want)
	}
}

// A select with columns over the stream log.
func TestE027_FiresOnSelectWithColumns(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"tail.go": e027TailSrc})
	ruletest.AssertRule(t, findings, "E027", 1)

	if len(findings) != 1 {
		return
	}

	e027AssertAnchor(t, findings[0], e027TailSrc, `"select seq, value from meta_stream_log where collection = ?`)
	e027AssertShape(t, findings[0], "meta_stream_log")
}

// Case-insensitive: the uppercase statement reports and names the table in
// lower case.
func TestE027_FiresOnUppercaseSQL(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"size.go": e027CountSrc})
	ruletest.AssertRule(t, findings, "E027", 1)

	if len(findings) != 1 {
		return
	}

	e027AssertAnchor(t, findings[0], e027CountSrc, `"SELECT count(*) FROM META_STREAM_LOG"`)
	e027AssertShape(t, findings[0], "meta_stream_log")
}

// A string that only mentions the table is not SQL: an error text, a
// doc-like literal, a log line.
func TestE027_SilentOnNonSQLStringMentioningTable(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"journal.go": e027MentionSrc})
}

// The engine modules own the meta_ layout. Only the module boundary
// exempts: a package whose name merely starts with the same text stays
// linted, which is also the control that proves the detector ran.
func TestE027_SilentInEngineModules(t *testing.T) {
	t.Parallel()

	sources := map[string]string{"clear.go": e027TrimSrc, "control.go": e027ControlSrc}
	cases := map[string]int{
		"github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4": 0,
		"github.com/larsartmann/go-cqrs-lite/metaengine/v4":              0,
		"github.com/larsartmann/go-cqrs-lite/queue/sqlite/v4":            0,
		"github.com/larsartmann/go-cqrs-lite/metaenginetools/v4":         2,
		"github.com/larsartmann/go-cqrs-lite/queues/v4":                  2,
	}

	for pkgPath, want := range cases {
		t.Run(pkgPath, func(t *testing.T) {
			t.Parallel()

			ruletest.AssertRule(t, e027Findings(t, pkgPath, sources), "E027", want)
		})
	}
}

// The same source is a finding as production code (the first test), so the
// test-file flag is what silences it.
func TestE027_SilentOnTestFile(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"clear_test.go": e027TrimSrc})
}

// A name that merely contains meta_ is an application identifier.
func TestE027_SilentOnNamesMerelyContainingMeta(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"own.go": e027LookalikeSrc})
}

// SQL on the application's own tables is none of the rule's business
// (rule E023 owns satellite SQL).
func TestE027_SilentOnSQLWithoutMetaTable(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"own.go": e027PlainSQLSrc})
}

// Generated code is fixed in the generator, not in place.
func TestE027_SilentOnGeneratedFile(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"clear_gen.go": e027GeneratedSrc})
}

// SQL spread over several literals reports once per statement, on the
// smallest literal that names the table.
func TestE027_FiresOnSplitAndRawLiterals(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"split.go": e027SplitSrc})
	ruletest.AssertRule(t, findings, "E027", 3)

	if len(findings) != 3 {
		return
	}

	// The chain "delete from " + "meta_journal ..." is one statement.
	e027AssertAnchor(t, e027NamesTable(t, findings, "meta_journal"), e027SplitSrc, `"meta_journal where collection in ("`)
	e027AssertAnchor(t, e027NamesTable(t, findings, "meta_counter"), e027SplitSrc, `"delete from meta_counter where collection in ("`)
	e027AssertAnchor(t, e027NamesTable(t, findings, "meta_graph_edges"), e027SplitSrc, "`\n\tSELECT to_node, 1")
}

// e027VerbWrap wraps one string literal in a source file of the consumer
// package, as the argument of a statement call.
const e027VerbWrap = `package journalcheckpoint

import (
	"context"
	"database/sql"
)

// f passes the literal to the database.
func f(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, %s)
}`

// e027VerbCases are literals that begin with a statement verb and the
// findings each must produce. The verb counts as SQL only with its SQL
// continuation, so the prose of a flag description or a documentation
// note that begins with delete, select, update or create stays silent.
var e027VerbCases = map[string]struct {
	literal string
	want    int
}{
	"flag description prose": {`"delete the durable checkpoint row (and legacy meta_counter rows when present) ..."`, 0},
	"delete with from":       {`"delete from meta_counter where collection = ?"`, 1},
	"select with from":       {`"select count(*) from meta_stream_log"`, 1},
	"select without from":    {`"select the newest rows for the audit of meta_counter"`, 0},
	"update with set":        {`"update meta_counter set n = n + 1"`, 1},
	"update without set":     {`"update the meta_counter documentation"`, 0},
	"create table":           {`"create table meta_foo (id text)"`, 1},
	"create without object":  {`"create a meta_foo index later"`, 0},
}

// A leading statement verb is SQL only with its SQL continuation: the real
// statements report once, the prose literals stay silent while the control
// beside them reports, so the silence is the shape and not a blind run.
func TestE027_LeadingVerbNeedsSQLContinuation(t *testing.T) {
	t.Parallel()

	for name, tc := range e027VerbCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sources := map[string]string{"verb.go": fmt.Sprintf(e027VerbWrap, tc.literal)}
			want := tc.want
			if tc.want == 0 {
				sources["control.go"] = e027ControlSrc
				want = 1
			}

			ruletest.AssertRule(t, e027Findings(t, e027AppPkgPath, sources), "E027", want)
		})
	}
}

// A continuation joined to a statement held in a variable: no verb in the
// literal, so the clause word before the table is what marks it as SQL,
// after a comma or opening the literal.
func TestE027_FiresOnStatementContinuation(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"edges.go": e027ContinuationSrc})
	ruletest.AssertRule(t, findings, "E027", 2)

	if len(findings) != 2 {
		return
	}

	e027AssertAnchor(t, findings[0], e027ContinuationSrc, `", d.name from meta_graph_edges d WHERE d.collection = ?"`)
	e027AssertAnchor(t, findings[1], e027ContinuationSrc, `" from meta_graph_edges g WHERE g.collection = ?"`)
	e027AssertShape(t, findings[0], "meta_graph_edges")
}
