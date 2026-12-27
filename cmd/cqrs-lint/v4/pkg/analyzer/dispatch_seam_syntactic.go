package analyzer

import (
	"go/ast"
	"go/token"
	"strings"
)

// qualifierImportPath resolves a package qualifier (the identifier before
// the dot in a selector) to its import path: the checker's binding when it
// resolved one (a value shadowing the package name resolves to no path),
// else the file's import table by alias or by the path's last segment.
// False when the qualifier names no import.
func qualifierImportPath(gf *GoFile, ident *ast.Ident) (string, bool) {
	if path, resolved := ResolveQualifierTyped(gf, ident); resolved {
		return path, path != ""
	}

	return importTablePath(gf.AST, ident.Name)
}

// importTablePath looks qualifier up in the file's import declarations.
func importTablePath(file *ast.File, qualifier string) (string, bool) {
	if file == nil || qualifier == "" || qualifier == "_" || qualifier == "." {
		return "", false
	}

	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		switch {
		case imp.Name != nil && (imp.Name.Name == "_" || imp.Name.Name == "."):
			continue
		case imp.Name != nil:
			if imp.Name.Name == qualifier {
				return path, true
			}
		case importPathPackageName(path) == qualifier:
			return path, true
		}
	}

	return "", false
}

// importPathPackageName returns the package name an import path implies:
// its last segment, behind a major-version suffix (".../command/v4" gives
// "command").
func importPathPackageName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 && IsMajorVersionSegment(path[i+1:]) {
		path = path[:i]
	}

	_, last, _ := strings.CutLast(path, "/")

	return last
}

// syntacticReceiverTargetsSeam decides a method call without type
// information: the type written at the receiver's declaration must be the
// seam's type in the seam's package. A receiver whose type cannot be read
// from the source (a call result, an imported struct) never matches.
func syntacticReceiverTargetsSeam(gf *GoFile, sel *ast.SelectorExpr, seam DispatchSeam) bool {
	ref, ok := receiverTypeRef(gf, sel.X, sel.Sel.Pos())

	return ok && seam.MatchesMethod(ref.pkgPath, ref.name, sel.Sel.Name)
}

// typeRef is a type as written in source: its package path and name.
type typeRef struct {
	pkgPath string
	name    string
}

// receiverTypeRef reads the type of a method receiver expression: a
// composite literal names its type, an identifier its declared type, and a
// field selection the field's type on the owner's struct declaration.
func receiverTypeRef(gf *GoFile, expr ast.Expr, pos token.Pos) (typeRef, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return receiverTypeRef(gf, e.X, pos)
	case *ast.UnaryExpr:
		return receiverTypeRef(gf, e.X, pos)
	case *ast.CompositeLit:
		return typeRefOfExpr(gf, e.Type)
	case *ast.Ident:
		return typeRefOfExpr(gf, identDeclaredType(gf.AST, e, pos))
	case *ast.SelectorExpr:
		return fieldTypeRef(gf, e, pos)
	}

	return typeRef{}, false
}

// typeRefOfExpr reads a type expression down to its named type: a bare
// name is the file's own package, a qualified one the import it names.
func typeRefOfExpr(gf *GoFile, expr ast.Expr) (typeRef, bool) {
	switch t := expr.(type) {
	case nil:
		return typeRef{}, false
	case *ast.ParenExpr:
		return typeRefOfExpr(gf, t.X)
	case *ast.StarExpr:
		return typeRefOfExpr(gf, t.X)
	case *ast.IndexExpr:
		return typeRefOfExpr(gf, t.X)
	case *ast.IndexListExpr:
		return typeRefOfExpr(gf, t.X)
	case *ast.Ident:
		return typeRef{pkgPath: gf.Pkg.PkgPath, name: t.Name}, true
	case *ast.SelectorExpr:
		return qualifiedTypeRef(gf, t)
	}

	return typeRef{}, false
}

// qualifiedTypeRef reads a qualified type expression, "pkg.Type".
func qualifiedTypeRef(gf *GoFile, sel *ast.SelectorExpr) (typeRef, bool) {
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return typeRef{}, false
	}

	path, ok := qualifierImportPath(gf, ident)

	return typeRef{pkgPath: path, name: sel.Sel.Name}, ok
}

// fieldTypeRef reads the type of the field e.Sel on the struct that this
// file declares for e.X's type; promoted fields are not followed.
func fieldTypeRef(gf *GoFile, e *ast.SelectorExpr, pos token.Pos) (typeRef, bool) {
	owner, ok := receiverTypeRef(gf, e.X, pos)
	if !ok || owner.pkgPath != gf.Pkg.PkgPath {
		return typeRef{}, false
	}

	for _, field := range structFieldsOf(gf.AST, owner.name) {
		if fieldDeclares(field, e.Sel.Name) {
			return typeRefOfExpr(gf, field.Type)
		}
	}

	return typeRef{}, false
}

// structFieldsOf returns the fields of the struct type named name that
// file declares, or nil when file does not declare it.
func structFieldsOf(file *ast.File, name string) []*ast.Field {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}

		for _, spec := range gen.Specs {
			if s, ok := spec.(*ast.TypeSpec); ok && s.Name.Name == name {
				if st, ok := s.Type.(*ast.StructType); ok {
					return st.Fields.List
				}
			}
		}
	}

	return nil
}

// fieldDeclares reports whether field declares a field, or an embedded
// type, named name.
func fieldDeclares(field *ast.Field, name string) bool {
	for _, id := range field.Names {
		if id.Name == name {
			return true
		}
	}

	return len(field.Names) == 0 && receiverTypeExprName(field.Type) == name
}

// identDeclaredType returns the type expression written at the declaration
// of the variable ident used at pos: a receiver or parameter of the
// enclosing function, a local declaration before the use, or a package-level
// variable. False when no declaration is in the source.
func identDeclaredType(file *ast.File, ident *ast.Ident, pos token.Pos) ast.Expr {
	if fn := enclosingFunction(file, pos); fn != nil {
		if t := parameterType(fn.Recv, ident.Name); t != nil {
			return t
		}

		if t := parameterType(fn.Type.Params, ident.Name); t != nil {
			return t
		}

		if t, found := localDeclaredType(fn.Body, ident.Name, pos); found {
			return t
		}
	}

	t, _ := packageVarType(file, ident.Name)

	return t
}

// enclosingFunction returns the innermost function of file whose range
// contains pos, as a declaration (a literal keeps its type and body).
func enclosingFunction(file *ast.File, pos token.Pos) *ast.FuncDecl {
	var innermost *ast.FuncDecl

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil || n.Pos() > pos || n.End() < pos {
			return false
		}

		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				innermost = fn
			}
		case *ast.FuncLit:
			innermost = &ast.FuncDecl{Type: fn.Type, Body: fn.Body}
		}

		return true
	})

	return innermost
}

// parameterType returns the type of the field named name in a receiver or
// parameter list.
func parameterType(fields *ast.FieldList, name string) ast.Expr {
	if fields == nil {
		return nil
	}

	for _, field := range fields.List {
		for _, id := range field.Names {
			if id.Name == name {
				return field.Type
			}
		}
	}

	return nil
}

// localDeclaredType returns the type written at the last local declaration
// of name before pos inside body; found is true with a nil expression when
// the declaration is in the source but its type is not (a call result).
func localDeclaredType(body *ast.BlockStmt, name string, pos token.Pos) (expr ast.Expr, found bool) {
	search := &declarationSearch{name: name, pos: pos}
	ast.Inspect(body, search.visit)

	return search.expr, search.found
}

// declarationSearch collects the latest declaration of name before pos.
type declarationSearch struct {
	name  string
	pos   token.Pos
	expr  ast.Expr
	found bool
}

// visit is the ast.Inspect callback of a declaration search; it does not
// descend into a statement or a nested literal that does not contain the use.
func (s *declarationSearch) visit(n ast.Node) bool {
	if stmt, ok := n.(ast.Stmt); ok && (stmt.Pos() > s.pos || stmt.End() < s.pos) {
		return false
	}

	if lit, ok := n.(*ast.FuncLit); ok && (lit.Pos() > s.pos || lit.End() < s.pos) {
		return false
	}

	switch stmt := n.(type) {
	case *ast.AssignStmt:
		if stmt.Tok == token.DEFINE {
			s.assign(stmt.Lhs, stmt.Rhs)
		}
	case *ast.DeclStmt:
		s.declare(stmt.Decl)
	}

	return true
}

// assign records the declaration at index i when the left-hand side names
// the searched variable.
func (s *declarationSearch) assign(lhs, rhs []ast.Expr) {
	for i, target := range lhs {
		id, ok := target.(*ast.Ident)
		if !ok || id.Name != s.name || i >= len(rhs) || target.Pos() >= s.pos {
			continue
		}

		s.expr, s.found = initializedType(rhs[i])
	}
}

// declare records a var declaration naming the searched variable.
func (s *declarationSearch) declare(decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return
	}

	for _, spec := range gen.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			s.valueSpec(vs)
		}
	}
}

// valueSpec records the declaration of the searched variable in spec.
func (s *declarationSearch) valueSpec(spec *ast.ValueSpec) {
	if spec.Pos() >= s.pos {
		return
	}

	for i, id := range spec.Names {
		if id.Name != s.name {
			continue
		}

		s.found = true
		s.expr = spec.Type
		if s.expr == nil && i < len(spec.Values) {
			s.expr, _ = initializedType(spec.Values[i])
		}
	}
}

// initializedType returns the type a composite literal names, nil for any
// other initializer.
func initializedType(expr ast.Expr) (ast.Expr, bool) {
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = unary.X
	}

	if lit, ok := expr.(*ast.CompositeLit); ok {
		return lit.Type, true
	}

	return nil, true
}

// packageVarType returns the type written at the package-level declaration
// of the variable name in file.
func packageVarType(file *ast.File, name string) (ast.Expr, bool) {
	search := &declarationSearch{name: name, pos: file.End()}

	for _, decl := range file.Decls {
		search.declare(decl)
	}

	return search.expr, search.found
}
