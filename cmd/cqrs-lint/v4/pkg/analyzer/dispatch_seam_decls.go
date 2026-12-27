package analyzer

import (
	"go/ast"
	"go/token"
)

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

// visit is the ast.Inspect callback of a declaration search: a block that
// does not contain the use is another scope and is not descended into;
// declarations before the use are visited wherever they sit in scope.
func (s *declarationSearch) visit(n ast.Node) bool {
	switch n.(type) {
	case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
		*ast.TypeSwitchStmt, *ast.SelectStmt, *ast.CaseClause, *ast.CommClause, *ast.FuncLit:
		if n.Pos() > s.pos || n.End() < s.pos {
			return false
		}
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
