package adoption

// F033 drift: WHAT the hand-registered copy already got wrong.
//
// The registry resolves two event inventories per analysis. The domain side
// is EventTypesEmitted (event.New/NewEvent/NewEvents and their emit helpers)
// union EventTypesInSchemaDecl (schema.Event/EventOf and the system.Schemas()
// builder, i.e. DomainConfig.Schema): the universe systemcatalog derives. The
// catalog side is EventTypesInCatalog (catalog.Event, catalog/simple.Event,
// Register(EventMetadata{...}), and their wrapper and converter replays). A
// hand catalog that is still in sync declares exactly the domain's events, so
// missing is "domain minus catalog" and extra is "catalog minus the events
// the domain emits, schema-declares, or handles in a fold case or a
// projection subscription".
//
// Limits. Each one is a deliberate silence: a missed sentence beats a false
// one.
//   - Events only. Commands and queries are not compared: the registry holds
//     no catalog.Command/catalog.Query declaration set, and the
//     CommandTypesRegistered keys are handler struct names, not catalog ids.
//   - The registry is context-wide. The domain side records its site's file,
//     so it is filtered to the scope; the catalog side does not, so extra is
//     only reported when the scope is the context's only module.
//   - The catalog side must be read in full: at least as many resolved ids
//     as catalog.Event/simple.Event call sites in the context. An id wrapped
//     in catalog.MessageID(...), passed as a variable, or declared through an
//     unscanned shape leaves its event unresolved and would make every
//     domain event look undeclared.
//   - A scope that knows no event at all gets no extra list: an empty domain
//     side cannot tell a foreign catalog event from an emission the scanner
//     failed to parse (the E018 rule).
//   - An event the domain only consumes is invisible unless a fold case or a
//     scanned projection subscription names it. Events a library emits on
//     the domain's behalf (commandlifecycle's) can therefore surface as
//     unknown.

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// f033DriftMaxIDs caps how many ids one drift list names before "and N more".
const f033DriftMaxIDs = 8

// f033Drift is the event drift between one scope's domain and its hand
// catalog.
type f033Drift struct {
	missing []string // domain events the hand catalog does not declare
	extra   []string // catalog events the domain neither emits, declares, nor handles
}

// f033DriftSuffix returns the drift half of the F033 message: ". Drift: ..."
// when the check found drift, "" when it found none or cannot know the
// scope's events.
func f033DriftSuffix(ctx *analyzer.AnalysisContext, scope moduleScope, soleScope bool) string {
	drift := f033DriftFor(ctx, scope, soleScope)
	if len(drift.missing)+len(drift.extra) == 0 {
		return ""
	}

	return ". " + drift.sentence()
}

// f033DriftFor compares the scope's domain events with the catalog events
// the registry resolved. Both lists come back sorted; an empty result means
// no drift or a side the registry cannot know (see the limits above).
func f033DriftFor(ctx *analyzer.AnalysisContext, scope moduleScope, soleScope bool) f033Drift {
	reg := ctx.Registry
	inScope := f033ScopePaths(scope.files)
	domain := f033DomainEvents(reg, inScope)

	if len(domain) == 0 || !f033CatalogRead(ctx, len(reg.EventTypesInCatalog)) {
		return f033Drift{}
	}

	var drift f033Drift
	drift.missing = f033Unmatched(domain, reg.EventTypesInCatalog)
	if soleScope {
		known := f033HandledEvents(reg, inScope, domain)
		drift.extra = f033Unmatched(reg.EventTypesInCatalog, known)
	}

	return drift
}

// f033ScopePaths returns the file paths a scope owns. The registry's
// domain-side sets carry their site's file, so this partitions them per
// module.
func f033ScopePaths(files []*analyzer.GoFile) map[string]bool {
	paths := make(map[string]bool, len(files))
	for _, gf := range files {
		if gf != nil {
			paths[gf.Path] = true
		}
	}

	return paths
}

// f033DomainEvents returns the event types the scope's domain emits
// (event.New and friends) or schema-declares (DomainConfig.Schema): the
// universe systemcatalog derives.
func f033DomainEvents(reg *analyzer.CQRSRegistry, inScope map[string]bool) map[string]bool {
	domain := make(map[string]bool)
	for eventType, site := range reg.EventTypesEmitted {
		if inScope[site.File] {
			domain[eventType] = true
		}
	}

	for eventType, decl := range reg.EventTypesInSchemaDecl {
		if inScope[decl.File] {
			domain[eventType] = true
		}
	}

	return domain
}

// f033HandledEvents returns the events the scope's domain knows: everything
// in domain plus what a fold case or a projection subscription in the scope
// handles. A consumed-only event (imported from another service) is known to
// the domain without being emitted here.
func f033HandledEvents(reg *analyzer.CQRSRegistry, inScope, domain map[string]bool) map[string]bool {
	known := make(map[string]bool, len(domain)+len(reg.Folds))
	for eventType := range domain {
		known[eventType] = true
	}

	for _, fold := range reg.Folds {
		if !inScope[fold.File] {
			continue
		}

		for _, raw := range fold.SwitchCaseValues {
			known[f033ConstValue(reg, raw)] = true
		}
	}

	for _, proj := range reg.Projections {
		if !inScope[proj.File] {
			continue
		}

		for _, eventType := range proj.EventTypes {
			known[eventType] = true
		}
	}

	return known
}

// f033ConstValue resolves a fold case's const name to its string value, the
// way the analyzer's tombstone pass does; literals come back unchanged.
func f033ConstValue(reg *analyzer.CQRSRegistry, raw string) string {
	if resolved, ok := reg.TypeConstValues[raw]; ok && resolved != "" {
		return resolved
	}

	return raw
}

// f033CatalogRead reports whether the registry read the whole catalog side:
// every catalog.Event / simple.Event call site in the context accounts for at
// least one resolved id. A half-read catalog would make every domain event
// look undeclared.
func f033CatalogRead(ctx *analyzer.AnalysisContext, resolved int) bool {
	return resolved >= f033CatalogEventDecls(nonTestFiles(ctx))
}

// f033CatalogEventDecls counts the catalog event declaration call sites in
// files: Event on the catalog package (id first) or on catalog/simple
// (builder first, id second), the two shapes the analyzer resolves into
// EventTypesInCatalog.
func f033CatalogEventDecls(files []*analyzer.GoFile) int {
	count := 0

	for _, gf := range files {
		if gf == nil || gf.AST == nil {
			continue
		}

		astInspectCalls(gf.AST, func(call *ast.CallExpr) bool {
			if f033IsCatalogEventCall(gf, call) {
				count++
			}

			return true
		})
	}

	return count
}

// f033IsCatalogEventCall reports whether call declares a catalog event.
func f033IsCatalogEventCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok || sel.Sel == nil || sel.Sel.Name != "Event" {
		return false
	}

	if analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/catalog/simple") {
		return len(call.Args) >= 2
	}

	return analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/catalog") && len(call.Args) > 0
}

// f033Unmatched returns the sorted keys of left that right lacks.
func f033Unmatched(left, right map[string]bool) []string {
	var unmatched []string

	for key := range left {
		if !right[key] {
			unmatched = append(unmatched, key)
		}
	}

	slices.Sort(unmatched)

	return unmatched
}

// sentence renders both drift lists for the finding message, one clause per
// non-empty list and at most f033DriftMaxIDs ids per clause.
func (d f033Drift) sentence() string {
	clauses := make([]string, 0, 2)
	if len(d.missing) > 0 {
		clauses = append(clauses, f033Clause(
			len(d.missing), "domain event", "not in the hand catalog", d.missing,
		))
	}

	if len(d.extra) > 0 {
		clauses = append(clauses, f033Clause(
			len(d.extra), "catalog event", "unknown to the domain", d.extra,
		))
	}

	return "Drift: " + strings.Join(clauses, "; ") + "."
}

// f033Clause renders one drift list: "<n> <subject>[s] is|are <predicate>
// (<ids>)".
func f033Clause(count int, subject, predicate string, ids []string) string {
	verb, noun := "are", subject+"s"
	if count == 1 {
		verb, noun = "is", subject
	}

	return fmt.Sprintf("%d %s %s %s %s", count, noun, verb, predicate, f033IDList(ids))
}

// f033IDList renders ids in parentheses, naming at most f033DriftMaxIDs of
// them and closing with "and N more".
func f033IDList(ids []string) string {
	shown := ids
	more := 0

	if len(ids) > f033DriftMaxIDs {
		shown, more = ids[:f033DriftMaxIDs], len(ids)-f033DriftMaxIDs
	}

	list := strings.Join(shown, ", ")
	if more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}

	return "(" + list + ")"
}
