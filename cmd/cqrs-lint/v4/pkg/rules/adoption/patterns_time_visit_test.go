package adoption

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func parseVisitSource(t *testing.T, src string) *ast.File {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "src.go", src, 0)
	if err != nil {
		t.Fatalf("parse test source: %v", err)
	}

	return file
}

func callCalleeName(t *testing.T, call *ast.CallExpr) string {
	t.Helper()

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		t.Fatalf("recorded call callee is not a selector expression")
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		t.Fatalf("recorded call callee qualifier is not a plain identifier")
	}

	return pkg.Name + "." + sel.Sel.Name
}

func firstSelectStmt(t *testing.T, file *ast.File) *ast.SelectStmt {
	t.Helper()

	var sel *ast.SelectStmt
	ast.Inspect(file, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectStmt); ok && sel == nil {
			sel = s
		}

		return true
	})
	if sel == nil {
		t.Fatalf("parsed test source contains no select statement")
	}

	return sel
}

// TestVisitWalkFromProductionScan pins what a fresh timeAfterScan built like
// firstUnboundedTimeAfterPosIn records when driven through ast.Walk: the
// timeout arm of a select is deliberately skipped, while any other time.After
// call lands in hit.
func TestVisitWalkFromProductionScan(t *testing.T) {
	t.Parallel()

	t.Run("select timeout arm is not recorded", func(t *testing.T) {
		t.Parallel()

		file := parseVisitSource(t, `package p

func f() {
	select {
	case <-time.After(time.Second):
	}
}
`)

		w := &timeAfterScan{}
		ast.Walk(w, file)

		if w.hit != nil {
			t.Fatalf(
				"Visit recorded %v, want no hit: the timeout arm of a select is skipped",
				callCalleeName(t, w.hit),
			)
		}
	})

	t.Run("for select timeout arm is not recorded", func(t *testing.T) {
		t.Parallel()

		file := parseVisitSource(t, `package p

func f() {
	for {
		select {
		case <-time.After(time.Second):
		}
	}
}
`)

		w := &timeAfterScan{}
		ast.Walk(w, file)

		if w.hit != nil {
			t.Fatalf(
				"Visit recorded %v, want no hit: the timeout arm of a for-select is skipped",
				callCalleeName(t, w.hit),
			)
		}
	})

	t.Run("plain time.After call is recorded", func(t *testing.T) {
		t.Parallel()

		file := parseVisitSource(t, `package p

func f() {
	time.After(time.Second)
}
`)

		w := &timeAfterScan{}
		ast.Walk(w, file)

		if w.hit == nil {
			t.Fatalf("Visit recorded no hit, want the time.After call")
		}

		if got := callCalleeName(t, w.hit); got != "time.After" {
			t.Fatalf("recorded callee = %q, want time.After", got)
		}
	})
}

// TestVisitNonMatchingNodeReturnsReceiver pins the default branch of Visit:
// for every non-matching node it returns the receiver itself so ast.Walk
// keeps descending, and hit stays nil.
func TestVisitNonMatchingNodeReturnsReceiver(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		node ast.Node
	}{
		{"identifier", &ast.Ident{Name: "x"}},
		{"bare call", &ast.CallExpr{Fun: &ast.Ident{Name: "After"}}},
		{"other time function", &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   &ast.Ident{Name: "time"},
				Sel: &ast.Ident{Name: "Sleep"},
			},
		}},
		{"other package After", &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   &ast.Ident{Name: "net"},
				Sel: &ast.Ident{Name: "After"},
			},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := &timeAfterScan{}

			if got := w.Visit(tt.node); got != ast.Visitor(w) {
				t.Fatalf("Visit(%T) = %v, want the receiver itself", tt.node, got)
			}

			if w.hit != nil {
				t.Fatalf("Visit(%T) set hit, want nil", tt.node)
			}
		})
	}
}

// TestVisitNilNodeReturnsReceiver pins the nil-node contract ast.Walk relies
// on: Visit(nil) matches no case of the type switch, so it returns the
// receiver and leaves hit nil.
func TestVisitNilNodeReturnsReceiver(t *testing.T) {
	t.Parallel()

	w := &timeAfterScan{}

	if got := w.Visit(nil); got != ast.Visitor(w) {
		t.Fatalf("Visit(nil) = %v, want the receiver itself", got)
	}

	if w.hit != nil {
		t.Fatalf("Visit(nil) set hit, want nil")
	}
}

// TestVisitSelectCommRecording pins the select comm handling of the scanner:
// only the bare receive of time.After is skipped as a timeout arm, while an
// assigned receive of the same call and a time.After inside the arm body are
// still recorded.
func TestVisitSelectCommRecording(t *testing.T) {
	t.Parallel()

	t.Run("assigned receive comm is recorded", func(t *testing.T) {
		t.Parallel()

		sel := firstSelectStmt(t, parseVisitSource(t, `package p

func f() {
	select {
	case v := <-time.After(time.Second):
		_ = v
	}
}
`))

		w := &timeAfterScan{}
		ast.Walk(w, sel)

		if w.hit == nil {
			t.Fatalf("recorded no hit, want the time.After call of the assigned comm")
		}

		if got := callCalleeName(t, w.hit); got != "time.After" {
			t.Fatalf("recorded callee = %q, want time.After", got)
		}
	})

	t.Run("time.After in the timeout arm body is recorded", func(t *testing.T) {
		t.Parallel()

		sel := firstSelectStmt(t, parseVisitSource(t, `package p

func f() {
	select {
	case <-time.After(time.Second):
		time.After(time.Minute)
	}
}
`))

		w := &timeAfterScan{}
		ast.Walk(w, sel)

		if w.hit == nil {
			t.Fatalf("recorded no hit, want the time.After call in the arm body")
		}

		if got := callCalleeName(t, w.hit); got != "time.After" {
			t.Fatalf("recorded callee = %q, want time.After", got)
		}
	})
}

// TestVisitReturnsNilOnceHitIsSet pins the early-out branch of Visit: once
// hit holds a call, Visit returns nil for any node so ast.Walk stops
// descending and the recorded call is never replaced.
func TestVisitReturnsNilOnceHitIsSet(t *testing.T) {
	t.Parallel()

	first := &ast.CallExpr{
		Fun: &ast.SelectorExpr{
			X:   &ast.Ident{Name: "time"},
			Sel: &ast.Ident{Name: "After"},
		},
	}
	second := &ast.Ident{Name: "x"}

	w := &timeAfterScan{}

	if got := w.Visit(first); got != ast.Visitor(w) {
		t.Fatalf("first Visit = %v, want the receiver itself", got)
	}

	if w.hit != first {
		t.Fatalf("hit = %v, want the time.After call itself", w.hit)
	}

	if got := w.Visit(second); got != nil {
		t.Fatalf("Visit after hit = %v, want nil", got)
	}

	if w.hit != first {
		t.Fatalf("hit was replaced by a later Visit, want the first call kept")
	}
}
