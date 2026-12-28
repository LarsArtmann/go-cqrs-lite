package architecture

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e027MessageFormat is the finding message; its verb names the engine table
// the SQL reaches into.
const e027MessageFormat = "SQL in application code names the engine-internal table %q: " +
	"the engine owns that layout and changes it; read and write through the engine API"

// e027Suggestion names the sanctioned ways to reach the engine's data.
const e027Suggestion = "Use the engine's API (metaengine.Store, a typed reader, an Execute pattern); " +
	"for maintenance such as journal trimming use the engine's own method"

// e027GeneratedHeader opens the comment that marks a file as generated.
const e027GeneratedHeader = "// Code generated"

// e027EngineModules are the module paths that own the meta_ tables: the
// metaengine core with every metaengine/*engine module, and the queue
// engines. Their SQL is the owner of the layout at work, not a reach past
// the engine.
//
//nolint:gochecknoglobals // read-only lookup table
var e027EngineModules = []string{
	"github.com/larsartmann/go-cqrs-lite/metaengine",
	"github.com/larsartmann/go-cqrs-lite/queue",
}

// e027SQLPattern matches normalized text that is SQL without a verb: a
// clause word at the start of the text or after a space, followed by an
// engine table (a continuation piece of a statement, such as ", d.name
// from meta_graph_edges d"). A leading statement verb counts as SQL only
// with its SQL continuation, which e027VerbSQL checks.
//
//nolint:gochecknoglobals // read-only pattern
var e027SQLPattern = regexp.MustCompile(`(?:^| )(?:from|into|update|join) meta_`)

// e027TablePattern matches an engine-internal table in lower-cased SQL: a
// word boundary, then "meta_", then a letter, through the rest of the word.
// bicycle_meta_log and metadata are application identifiers and do not
// match.
//
//nolint:gochecknoglobals // read-only pattern
var e027TablePattern = regexp.MustCompile(`\bmeta_[a-z][a-z0-9_]*`)

// E027: SQL in application code names an engine-internal table.
// The engine owns the layout of its meta_ tables (meta_stream_log,
// meta_counter, meta_journal and the like) and changes it between
// versions. An application that selects, updates or deletes on them in its
// own SQL reaches past the engine: a layout change then breaks the
// application silently (a renamed column, a moved counter) and the SQL
// bypasses whatever invariant the engine keeps. The rule reads every
// string expression of the non-test files: a literal, or a "+" chain of
// literals, that is SQL (a statement verb with its SQL continuation, or a
// clause word followed by an engine table) and names an engine table (a
// word boundary, then meta_, then a letter) reports once, anchored at the
// smallest literal that names the table. The verb counts only with its
// continuation, select with a from, delete with a from next, update with a
// set, so prose that begins with a verb, such as the description of a
// command-line flag, stays silent. Six shapes stay silent: a string that
// only mentions a table (an error text, a log line, a comment-like
// literal), a name that merely contains meta_ (bicycle_meta_log,
// metadata), documentation (the value of a command's or flag's Long,
// Short, Usage, Description, Help or Example: it may quote the SQL a
// command replaces), generated code (a "// Code generated" header), and
// the engine modules (metaengine and queue). A table name assembled at runtime from
// variables is not a literal and is not seen.
//
//nolint:ireturn // factory returns public interface
func NewE027Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E027-engine-internal-table-sql",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest || gf.AST == nil || e027Exempt(gf) {
					continue
				}

				e027ReportFile(ctx, gf, &findings)
			}

			return findings, nil
		},
	)
}

// e027Exempt reports whether the file is none of the rule's business: an
// engine module, which owns the meta_ layout, or generated code, whose SQL
// is fixed in the generator.
func e027Exempt(gf *analyzer.GoFile) bool {
	return e027IsEnginePackage(packagePathOf(gf)) || e027IsGenerated(gf.AST)
}

// e027IsEnginePackage reports whether pkgPath is an engine module or a
// package below one. Only the module boundary counts, so a package whose
// name merely starts with the same text (metaenginetools) stays linted.
func e027IsEnginePackage(pkgPath string) bool {
	return slices.ContainsFunc(e027EngineModules, func(module string) bool {
		return pkgPath == module || strings.HasPrefix(pkgPath, module+"/")
	})
}

// e027IsGenerated reports whether the file carries the "// Code generated"
// header before its package clause.
func e027IsGenerated(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}

		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, e027GeneratedHeader) {
				return true
			}
		}
	}

	return false
}

// e027ReportFile walks the file and reports every string expression that
// is SQL naming an engine table. Import paths and documentation are string
// literals too and are skipped.
func e027ReportFile(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, findings *[]finding.Finding) {
	documented := e027DocLiterals(gf.AST)

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BasicLit, *ast.BinaryExpr:
			if e027IsDocumented(node, documented) {
				return false
			}

			return e027ReportExpr(ctx, gf, node, findings)
		}

		return true
	})
}

// e027ReportExpr appends the finding for one string expression (a lone
// literal or a "+" chain of literals) when its text is SQL naming an engine
// table, and reports whether the walk must descend into the expression:
// anything that is not such an expression leaves its literals to the walk.
func e027ReportExpr(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	expr ast.Node,
	findings *[]finding.Finding,
) bool {
	literals, text, ok := e027StringExpr(expr)
	if !ok {
		return true
	}

	if table := e027Match(text); table != "" {
		f, err := e027Finding(ctx, gf, e027Anchor(literals, table), table)
		lintutil.AppendBuild(findings, f, err)
	}

	return false
}

// e027StringExpr returns the string literals of expr and their concatenated
// text when expr is a string literal or a "+" chain of string literals
// (parentheses unwrapped); ok is false for any other expression.
func e027StringExpr(expr ast.Node) ([]*ast.BasicLit, string, bool) {
	switch node := expr.(type) {
	case *ast.ParenExpr:
		return e027StringExpr(node.X)
	case *ast.BasicLit:
		value, err := strconv.Unquote(node.Value)
		if node.Kind != token.STRING || err != nil {
			return nil, "", false
		}

		return []*ast.BasicLit{node}, value, true
	case *ast.BinaryExpr:
		return e027Join(node)
	}

	return nil, "", false
}

// e027Join returns the literals and the text of an addition of two string
// expressions; ok is false when the operator is not "+" or an operand is
// not a string expression.
func e027Join(node *ast.BinaryExpr) ([]*ast.BasicLit, string, bool) {
	if node.Op != token.ADD {
		return nil, "", false
	}

	left, leftText, ok := e027StringExpr(node.X)
	if !ok {
		return nil, "", false
	}

	right, rightText, ok := e027StringExpr(node.Y)
	if !ok {
		return nil, "", false
	}

	return slices.Concat(left, right), leftText + rightText, true
}

// e027Match returns the engine-internal table the text names when the text
// is SQL, else "". The text is trimmed and lower-cased first and its
// whitespace runs collapse to one space, so a statement spread over lines
// reads as one line. SQL is a clause fragment before the table (the
// continuation of a statement held in a variable) or a leading verb with
// its SQL continuation; prose that begins with a verb or only mentions the
// table is no SQL.
func e027Match(text string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(text), " "))
	if !e027SQLPattern.MatchString(normalized) && !e027VerbSQL(strings.Split(normalized, " ")) {
		return ""
	}

	return e027TablePattern.FindString(normalized)
}

// e027VerbSQL reports whether the words of a normalized text open with a
// statement verb carrying that verb's SQL continuation: a select needs its
// from later on, an insert its into next, a delete its from next, an
// update a set later on, create, drop, alter and truncate a table, index,
// view, schema or if next, and a with its select. A verb without the
// continuation is prose: a flag description may begin with delete and
// still name an engine table.
func e027VerbSQL(words []string) bool {
	if len(words) == 0 {
		return false
	}

	next := ""
	if len(words) > 1 {
		next = words[1]
	}

	switch words[0] {
	case "select":
		return slices.Contains(words[1:], "from")
	case "insert":
		return next == "into"
	case "delete":
		return next == "from"
	case "update":
		return slices.Contains(words[1:], "set")
	case "create", "drop", "alter", "truncate":
		return e027ObjectWord(next)
	case "with":
		return slices.Contains(words[1:], "select")
	}

	return false
}

// e027ObjectWord reports whether word names what a schema verb acts on: a
// table, an index, a view or a schema, or the if of an "if not exists".
func e027ObjectWord(word string) bool {
	return word == "table" || word == "index" || word == "view" ||
		word == "schema" || word == "if"
}

// e027Anchor returns the literal of the expression that names the table,
// or the first literal when the name is split across the chain.
func e027Anchor(literals []*ast.BasicLit, table string) *ast.BasicLit {
	if index := slices.IndexFunc(literals, func(lit *ast.BasicLit) bool {
		return strings.Contains(strings.ToLower(lit.Value), table)
	}); index >= 0 {
		return literals[index]
	}

	return literals[0]
}

// e027Finding builds the finding for one literal, anchored at the literal.
func e027Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	lit *ast.BasicLit,
	table string,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(lit.Pos())

	return findingTemplate.Builder(
		"E027",
		fmt.Sprintf(e027MessageFormat, table),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(gf.Path), pos.Line, pos.Column),
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(finding.ConfidenceHigh).
		WithSuggestion(e027Suggestion).
		WithSnippet(ctx.SourceLine(gf.Path, pos.Line)).
		Build()
}
