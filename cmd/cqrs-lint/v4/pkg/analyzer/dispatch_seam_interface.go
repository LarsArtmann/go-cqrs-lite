package analyzer

import "go/types"

// interfaceOf returns the interface behind t, a named or literal interface
// behind its pointers and aliases.
func interfaceOf(t types.Type) (*types.Interface, bool) {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}

	if named, ok := t.(*types.Named); ok {
		iface, isIface := named.Underlying().(*types.Interface)

		return iface, isIface
	}

	iface, isIface := t.(*types.Interface)

	return iface, isIface
}

// seamReceiverImplements reports whether the seam's receiver type, looked
// up among the packages the checker loaded for gf (its own package and
// everything it imports, transitively), implements iface. A file whose
// package does not import the seam's package cannot decide: false.
func seamReceiverImplements(gf *GoFile, iface *types.Interface, seam DispatchSeam) bool {
	named := seamReceiverType(gf, seam)
	if named == nil {
		return false
	}

	return types.Implements(named, iface) || types.Implements(types.NewPointer(named), iface)
}

// seamReceiverType returns the checker's type of the seam's receiver.
func seamReceiverType(gf *GoFile, seam DispatchSeam) *types.Named {
	if gf.Pkg == nil || seam.Type == "" {
		return nil
	}

	if gf.Pkg.Types == nil {
		return nil
	}

	pkg := importedPackage(gf.Pkg.Types, seam.PkgPath)
	if pkg == nil {
		return nil
	}

	obj := pkg.Scope().Lookup(seam.Type)
	if obj == nil {
		return nil
	}

	named, ok := types.Unalias(obj.Type()).(*types.Named)
	if !ok {
		return nil
	}

	return named
}

// importedPackage returns the package with path among pkg and the packages
// it imports, transitively; nil when the checker did not load it.
func importedPackage(pkg *types.Package, path string) *types.Package {
	seen := map[*types.Package]bool{pkg: true}
	queue := []*types.Package{pkg}

	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]

		if next.Path() == path {
			return next
		}

		for _, imp := range next.Imports() {
			if imp != nil && !seen[imp] {
				seen[imp] = true
				queue = append(queue, imp)
			}
		}
	}

	return nil
}
