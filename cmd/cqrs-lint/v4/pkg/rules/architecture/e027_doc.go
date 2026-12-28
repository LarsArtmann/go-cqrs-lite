package architecture

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

// e027DocWords are the field and option names that carry documentation: a
// command's or flag's long and short text, its usage, help and examples.
var e027DocWords = []string{
	"Long", "Short", "Usage", "Help", "Desc", "Description", "Example", "Examples", "Doc",
}

// e027DocLiterals returns the string literals of file that are
// documentation: the arguments of a call to a documentation option
// (WithLong, SetUsage), the value assigned to a documentation field
// (cmd.Long = ...), or the value of a documentation key in a composite
// literal (Description: ...). Documentation may quote the SQL a command
// replaces; it is never executed.
func e027DocLiterals(file *ast.File) map[*ast.BasicLit]struct{} {
	documented := map[*ast.BasicLit]struct{}{}

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			if !e027IsDocName(e027CalledName(node.Fun)) {
				return true
			}

			for _, arg := range node.Args {
				e027MarkStringLiterals(arg, documented)
			}

			return false
		case *ast.AssignStmt:
			if len(node.Lhs) != 1 || !e027IsDocName(e027FieldName(node.Lhs[0])) {
				return true
			}

			for _, value := range node.Rhs {
				e027MarkStringLiterals(value, documented)
			}

			return false
		case *ast.KeyValueExpr:
			key, ok := node.Key.(*ast.Ident)
			if !ok || !e027IsDocName(key.Name) {
				return true
			}

			e027MarkStringLiterals(node.Value, documented)

			return false
		}

		return true
	})

	return documented
}

// e027CalledName returns the name of the function a call invokes: the
// selector's name, or the bare identifier's; "" for any other expression.
func e027CalledName(fun ast.Expr) string {
	switch callee := fun.(type) {
	case *ast.SelectorExpr:
		return callee.Sel.Name
	case *ast.Ident:
		return callee.Name
	}

	return ""
}

// e027FieldName returns the name of the field an assignment stores into;
// "" when the left side is not a field.
func e027FieldName(lhs ast.Expr) string {
	if field, ok := lhs.(*ast.SelectorExpr); ok {
		return field.Sel.Name
	}

	return ""
}

// e027IsDocName reports whether name is a documentation option's: a
// documentation word (Long), or With or Set in front of one (WithLong,
// SetUsage).
func e027IsDocName(name string) bool {
	if slices.Contains(e027DocWords, name) {
		return true
	}

	for _, prefix := range []string{"With", "Set"} {
		if strings.HasPrefix(name, prefix) && slices.Contains(e027DocWords, strings.TrimPrefix(name, prefix)) {
			return true
		}
	}

	return false
}

// e027MarkStringLiterals adds every string literal of expr to documented.
func e027MarkStringLiterals(expr ast.Expr, documented map[*ast.BasicLit]struct{}) {
	ast.Inspect(expr, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			documented[lit] = struct{}{}
		}

		return true
	})
}

// e027IsDocumented reports whether a string expression is documentation:
// true when any of its literals is.
func e027IsDocumented(expr ast.Node, documented map[*ast.BasicLit]struct{}) bool {
	literals, _, ok := e027StringExpr(expr)
	if !ok {
		return false
	}

	return slices.ContainsFunc(literals, func(lit *ast.BasicLit) bool {
		_, marked := documented[lit]

		return marked
	})
}
