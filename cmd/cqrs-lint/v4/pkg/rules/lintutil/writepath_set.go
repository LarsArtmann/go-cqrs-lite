package lintutil

// funcSet is a fixpoint result with the three views a call site consults:
// the keys themselves, and two coarser ones for callees the type checker
// cannot pin down (see holds).
type funcSet struct {
	keys    map[funcKey]bool
	pkgName map[pkgNameKey]bool
	names   map[string]bool
}

// newFuncSet indexes keys for lookup by qualified identity, by package and
// name, and by bare name.
func newFuncSet(keys map[funcKey]bool) funcSet {
	set := funcSet{
		keys:    keys,
		pkgName: make(map[pkgNameKey]bool, len(keys)),
		names:   make(map[string]bool, len(keys)),
	}

	for key := range keys {
		set.pkgName[key.pkgName()] = true
		set.names[key.name] = true
	}

	return set
}

// holds reports whether a call resolving to ref invokes a function of the
// set.
//
// A placed callee matches by its key: a promoted method by the key of the
// embedded type's declaration. A method selected through an interface
// matches on package and name as well, because the checker names the
// interface, never the type implementing it at run time, so a declaration
// of the same name in the interface's package is accepted. That is the
// residual ambiguity: it also accepts a same-named method of a type in that
// package that does not implement the interface. The package is still
// right, so a constructor or a parser in another package is never taken for
// a read.
//
// A callee that could not be placed (no type information) matches by bare
// name only, and never under an excluded name: a Dispatch or a New
// elsewhere is no evidence of a read.
//
// A callee the checker placed as something that is not a function (a
// conversion, a builtin, a call through a value) never matches, whatever
// function shares its name.
func (s funcSet) holds(ref callRef) bool {
	switch {
	case ref.notFunc:
		return false
	case !ref.known:
		return !fallbackExcluded(ref.key.name) && s.names[ref.key.name]
	case s.keys[ref.key]:
		return true
	case ref.iface:
		return s.pkgName[ref.key.pkgName()]
	}

	return false
}
