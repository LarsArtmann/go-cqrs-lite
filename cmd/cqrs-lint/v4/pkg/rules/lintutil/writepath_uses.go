package lintutil

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

// trackedKey is a variable whose occurrences count as uses of a read: a
// result variable, or a loop variable bound from one. since is the position
// from which the variable carries the read's data.
type trackedKey struct {
	key   varKey
	since token.Pos
}

// readSite classifies how the function consumes the result of a read: every
// occurrence of a tracked variable in source order, plus the guard raised on
// the read's error value.
func (w *bodyWalk) readSite(binding *readBinding) ReadSite {
	site := binding.site
	tracked := w.trackedKeys(binding)

	for _, occ := range w.occurrences {
		if !occ.write && w.isTracked(tracked, occ) {
			site.Uses = append(site.Uses, w.useOf(occ))
		}
	}

	site.Uses = sortedUses(append(site.Uses, w.refusalGuards(binding)...))

	return site
}

// useOf classifies one occurrence of a tracked variable.
func (w *bodyWalk) useOf(occ identUse) ReadUse {
	switch {
	case occ.condOf != nil && isGuardIf(occ.condOf):
		return ReadUse{Kind: ReadUseGuard, Pos: occ.condOf.Pos()}
	case occ.inCmdLit:
		return ReadUse{Kind: ReadUseCmdField, Pos: occ.pos}
	}

	return ReadUse{Kind: ReadUseOther, Pos: occ.pos}
}

// refusalGuards returns the guard uses of the read's error value: an
// `if err != nil` whose body answers with a refusal and then exits.
func (w *bodyWalk) refusalGuards(binding *readBinding) []ReadUse {
	if !binding.hasErr {
		return nil
	}

	var uses []ReadUse

	for _, check := range w.errChecks {
		if sameVar(check.key, binding.errKey) && check.condPos > binding.site.Pos() &&
			w.chainIntact(binding.errKey, binding.site.Pos(), check.condPos) &&
			w.listRefuses(check.stmt.Body.List) {
			uses = append(uses, ReadUse{Kind: ReadUseGuard, Pos: check.stmt.Pos()})
		}
	}

	return uses
}

// trackedKeys returns the result variables of the read plus the loop
// variables bound from them, transitively.
func (w *bodyWalk) trackedKeys(binding *readBinding) []trackedKey {
	tracked := make([]trackedKey, 0, len(binding.results)+len(w.aliases))

	for _, key := range binding.results {
		tracked = append(tracked, trackedKey{key: key, since: binding.site.Pos()})
	}

	for added := true; added; {
		added = w.addAliases(&tracked)
	}

	return tracked
}

// addAliases adds the loop variables whose range expression still carries a
// tracked variable's data at the binding; it reports whether it added any.
func (w *bodyWalk) addAliases(tracked *[]trackedKey) bool {
	added := false

	for _, alias := range w.aliases {
		if slices.ContainsFunc(*tracked, func(t trackedKey) bool { return sameVar(t.key, alias.key) }) {
			continue
		}

		if _, rooted := w.aliasRoot(*tracked, alias); rooted {
			*tracked = append(*tracked, trackedKey{key: alias.key, since: alias.pos})
			added = true
		}
	}

	return added
}

// aliasRoot returns the tracked variable a loop variable is bound from.
func (w *bodyWalk) aliasRoot(tracked []trackedKey, alias varAlias) (trackedKey, bool) {
	for _, t := range tracked {
		if sameVar(t.key, alias.root) && w.chainIntact(t.key, t.since, alias.pos) {
			return t, true
		}
	}

	return trackedKey{}, false
}

// isTracked reports whether occ reads a variable that still carries this
// read's data: the variable is tracked, the occurrence comes after the
// tracking started, and nothing re-assigned the variable in between.
func (w *bodyWalk) isTracked(tracked []trackedKey, occ identUse) bool {
	return slices.ContainsFunc(tracked, func(t trackedKey) bool {
		return sameVar(t.key, occ.key) && occ.pos > t.since && w.chainIntact(t.key, t.since, occ.pos)
	})
}

// chainIntact reports whether nothing re-assigned key between since and pos.
func (w *bodyWalk) chainIntact(key varKey, since, pos token.Pos) bool {
	for _, occ := range w.occurrences {
		if occ.write && sameVar(occ.key, key) && occ.pos > since && occ.pos < pos {
			return false
		}
	}

	return true
}

// isCommandLiteralType reports whether a composite literal's type is a
// command or input type: a named type, possibly behind a pointer, a slice,
// a package qualifier or type arguments, whose name ends with Cmd or Input.
func isCommandLiteralType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case nil:
		return false
	case *ast.StarExpr:
		return isCommandLiteralType(t.X)
	case *ast.ParenExpr:
		return isCommandLiteralType(t.X)
	case *ast.IndexExpr:
		return isCommandLiteralType(t.X)
	case *ast.IndexListExpr:
		return isCommandLiteralType(t.X)
	case *ast.ArrayType:
		return isCommandLiteralType(t.Elt)
	case *ast.SelectorExpr:
		return hasCommandSuffix(t.Sel.Name)
	case *ast.Ident:
		return hasCommandSuffix(t.Name)
	}

	return false
}

// hasCommandSuffix reports whether a type name ends with Cmd or Input.
func hasCommandSuffix(name string) bool {
	return strings.HasSuffix(name, "Cmd") || strings.HasSuffix(name, "Input")
}

// sortedUses orders uses by position and drops duplicates (two occurrences
// of a result in one condition yield one guard).
func sortedUses(uses []ReadUse) []ReadUse {
	slices.SortStableFunc(uses, func(a, b ReadUse) int {
		return cmp.Or(cmp.Compare(a.Pos, b.Pos), cmp.Compare(a.Kind, b.Kind))
	})

	return slices.Compact(uses)
}
