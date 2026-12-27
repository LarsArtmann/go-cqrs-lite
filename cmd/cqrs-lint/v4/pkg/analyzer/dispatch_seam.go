package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// The two accepted shapes of a rules.dispatch-seam value, as the explain
// text and the init template document them.
const (
	DispatchSeamFunctionForm = "<import path>.<Function>"
	DispatchSeamMethodForm   = "<import path>.<Type>.<Method>"
)

// dispatchSeamCode is the error code of every refused dispatch-seam value.
const dispatchSeamCode = "cqrs_lint.config_invalid_dispatch_seam"

// ErrDispatchSeam is the sentinel wrapped by every dispatch-seam parse
// failure; the value and what is wrong with it ride the wrapped message.
var ErrDispatchSeam error = errorfamily.NewRejection(dispatchSeamCode, "invalid dispatch seam")

// DispatchSeam is the parsed rules.dispatch-seam value: the application's
// ONE dispatch entry, the place every command gets its tracing metadata.
type DispatchSeam struct {
	PkgPath string // import path of the package that declares the entry
	Type    string // receiver type name; "" for the function form
	Name    string // the function name, or the method name on Type
}

// MethodForm reports whether the seam was declared in the
// "<import path>.<Type>.<Method>" shape rather than as a plain function.
func (s DispatchSeam) MethodForm() bool {
	return s.Type != ""
}

// String renders the seam in its declared shape.
func (s DispatchSeam) String() string {
	if s.Type != "" {
		return s.PkgPath + "." + s.Type + "." + s.Name
	}

	return s.PkgPath + "." + s.Name
}

// MatchesFunction reports whether a package-level function known by its
// package path and name is this seam.
func (s DispatchSeam) MatchesFunction(pkgPath, name string) bool {
	return !s.MethodForm() && pkgPath == s.PkgPath && name == s.Name
}

// MatchesMethod reports whether a method known by its declaring package,
// receiver type name and method name is this seam.
func (s DispatchSeam) MatchesMethod(pkgPath, typeName, method string) bool {
	return s.MethodForm() && pkgPath == s.PkgPath && typeName == s.Type && method == s.Name
}

// ParseDispatchSeam parses a rules.dispatch-seam value in one of its two
// shapes: "<import path>.<Function>" or "<import path>.<Type>.<Method>".
// The import path is everything up to the last slash plus the package
// segment that follows it; the names after it must be one or two exported
// Go identifiers, and the import path must carry a dot in its first
// segment (a module path), so a bare "System.Dispatch" is refused instead
// of being read as package "System". A refused value returns an error that
// wraps ErrDispatchSeam and names both shapes.
func ParseDispatchSeam(value string) (DispatchSeam, error) {
	seam, fault := parseDispatchSeam(value)
	if fault != "" {
		return DispatchSeam{}, errorfamily.WrapRejectionf(
			ErrDispatchSeam, dispatchSeamCode, "%s (want %s or %s)",
			fault, DispatchSeamFunctionForm, DispatchSeamMethodForm,
		)
	}

	return seam, nil
}

// parseDispatchSeam is ParseDispatchSeam with the refusal as a sentence
// ("" when the value parses).
func parseDispatchSeam(value string) (seam DispatchSeam, fault string) {
	prefix, last, hasSlash := strings.CutLast(strings.TrimSpace(value), "/")
	parts := strings.Split(last, ".")

	if len(parts) < 2 || len(parts) > 3 {
		return DispatchSeam{}, fmt.Sprintf(
			"value has %d names after the import path, not one or two", len(parts)-1)
	}

	for _, name := range parts[1:] {
		if !token.IsIdentifier(name) || !token.IsExported(name) {
			return DispatchSeam{}, fmt.Sprintf("name %q is not an exported Go identifier", name)
		}
	}

	pkgPath := parts[0]
	if hasSlash {
		pkgPath = prefix + "/" + parts[0]
	}

	if !looksLikeImportPath(pkgPath) {
		return DispatchSeam{}, fmt.Sprintf(
			"import path %q is not a module path (its first segment carries a dot)", pkgPath)
	}

	seam = DispatchSeam{PkgPath: pkgPath, Name: parts[len(parts)-1]}
	if len(parts) == 3 {
		seam.Type = parts[1]
	}

	return seam, ""
}

// looksLikeImportPath reports whether path is non-empty, has no empty or
// root segment, and opens with a dotted segment such as github.com: a
// module path, not a bare type name.
func looksLikeImportPath(path string) bool {
	first, _, _ := strings.Cut(path, "/")

	return path != "" && strings.Contains(first, ".") &&
		!strings.HasPrefix(path, "/") && !strings.HasSuffix(path, "/") && !strings.Contains(path, "//")
}

// DeclaredSeam returns the seam declared under rules.dispatch-seam. The
// second result is false without the key or when the value was dropped by
// Validate; a value that was never validated and does not parse is reported
// as no seam at all (the lint then behaves as without the key).
func (rc *RulesConfig) DeclaredSeam() (DispatchSeam, bool) {
	if rc == nil || strings.TrimSpace(rc.DispatchSeam) == "" {
		return DispatchSeam{}, false
	}

	seam, fault := parseDispatchSeam(rc.DispatchSeam)

	return seam, fault == ""
}

// normalizeDispatchSeam validates rules.dispatch-seam at config load: an
// invalid value is dropped WITH a warning that names the key, the value and
// both shapes, so B032 reports every command as it does without the key.
func (rc *RulesConfig) normalizeDispatchSeam(w io.Writer) {
	rc.DispatchSeam = strings.TrimSpace(rc.DispatchSeam)
	if rc.DispatchSeam == "" {
		return
	}

	_, fault := parseDispatchSeam(rc.DispatchSeam)
	if fault == "" {
		return
	}

	_, _ = fmt.Fprintf(
		w,
		"warning: invalid value %q for rules.dispatch-seam: %s (want %s or %s); "+
			"value dropped, B032 reports every command.New as before\n",
		rc.DispatchSeam, fault, DispatchSeamFunctionForm, DispatchSeamMethodForm,
	)
	rc.DispatchSeam = ""
}

// FindSeamDeclaration returns the declaration of the seam among the
// analyzed non-test files, or nil when they do not contain it (a seam in a
// dependency module). The method form matches a receiver type by its
// written name, so a pointer and a value receiver both find it.
func FindSeamDeclaration(ctx *AnalysisContext, seam DispatchSeam) *ast.FuncDecl {
	if ctx == nil {
		return nil
	}

	for _, gf := range ctx.GoFiles {
		if gf.IsTest || gf.Pkg == nil || gf.Pkg.PkgPath != seam.PkgPath {
			continue
		}

		for _, decl := range gf.AST.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil && seamDeclaresFunction(fn, seam) {
				return fn
			}
		}
	}

	return nil
}

// seamDeclaresFunction reports whether fn is the seam's own declaration.
func seamDeclaresFunction(fn *ast.FuncDecl, seam DispatchSeam) bool {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return seam.MatchesFunction(seam.PkgPath, fn.Name.Name)
	}

	return seam.MatchesMethod(seam.PkgPath, receiverTypeExprName(fn.Recv.List[0].Type), fn.Name.Name)
}
