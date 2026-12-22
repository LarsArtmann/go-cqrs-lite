package lintutil_test

// Fixtures of the conversion tests: the calls the type checker places as
// something that is not a function declaration (a type conversion, a
// builtin, a call through a value) next to projection readers of the same
// names, which the bare-name fallback mistook for edges.

// appPkg declares the accessor of the conversion defect: a method named
// like the evidence package's type.
const appPkg = `package app

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// Sys is the application's system handle.
type Sys struct {
	handle *system.System
}

// VerdictView is a row of the verdicts projection.
type VerdictView struct {
	ID string
}

// Verdict reads the verdicts projection.
func (s *Sys) Verdict(ctx context.Context, id string) (*VerdictView, error) {
	return system.Get[*VerdictView](ctx, s.handle, "verdicts", id)
}
`

// evidencePkg declares the named string type and the pure parser: its body
// converts to the type, and reads nothing.
const evidencePkg = `package evidence

import (
	"errors"
	"strings"
)

// Verdict is the verdict of an evidence check.
type Verdict string

// Parse parses a verdict line: it converts to the type and reads no
// projection.
func Parse(raw string) (Verdict, error) {
	verdict := Verdict(strings.TrimSpace(raw))
	if verdict == Verdict("") {
		return Verdict(""), errors.New("evidence: empty verdict")
	}

	return verdict, nil
}
`

// conversionDecoyPkg declares projection readers under the names of a type
// parameter, of the builtins and of a function-typed field.
const conversionDecoyPkg = `package decoy

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// View is a projection row.
type View struct {
	ID string
}

// T reads the rows projection; its name is that of a type parameter.
func T(ctx context.Context, sys *system.System) ([]View, error) {
	return system.Find[View](ctx, sys, "rows")
}

// Counter reads the counters under the names of the builtins (a
// predeclared identifier is not reserved, and a method name shadows
// nothing).
type Counter struct{}

// len reads the row count projection.
func (c *Counter) len(ctx context.Context, sys *system.System) (int, error) {
	return system.Get[int](ctx, sys, "row_counts", "total")
}

// append reads the last row of the rows projection.
func (c *Counter) append(ctx context.Context, sys *system.System) (*View, error) {
	return system.Get[*View](ctx, sys, "rows", "last")
}

// make reads the first row of the rows projection.
func (c *Counter) make(ctx context.Context, sys *system.System) (*View, error) {
	return system.Get[*View](ctx, sys, "rows", "first")
}

// lookup reads a row of the rows projection; its name is that of the
// function-typed field another package calls through.
func (c *Counter) lookup(ctx context.Context, sys *system.System, id string) (*View, error) {
	return system.Get[*View](ctx, sys, "rows", id)
}
`

// conversionSrc holds the callers: a handler that validates through the
// parser, a generic helper that converts to its type parameter, a helper
// built on the builtins, and calls through a function-typed field and a
// closure next to a dispatch wrapper of the same name.
const conversionSrc = `package main

import (
	"context"
	"errors"
	"net/http"

	"test.example/pkg/evidence"
)

// decideFromEvidence validates the verdict text with the evidence parser,
// then dispatches.
func (a *API) decideFromEvidence(w http.ResponseWriter, r *http.Request, raw string) {
	verdict, err := evidence.Parse(raw)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	if verdict == "" {
		a.fail(w, r, errors.New("verdict missing"))

		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}

// DealStatus is the string-like status of a deal.
type DealStatus string

// parseAs parses raw into the string-like type the caller asks for: the
// conversion to the type parameter touches no projection.
func parseAs[T ~string](raw string) (T, error) {
	if raw == "" {
		return T(""), errors.New("empty status")
	}

	return T(raw), nil
}

// decideFromText decides from a parsed status, then dispatches.
func (a *API) decideFromText(w http.ResponseWriter, r *http.Request, raw string) {
	status, err := parseAs[DealStatus](raw)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	if status == "archived" {
		a.fail(w, r, errors.New("deal archived"))

		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}

// tally sums the line lengths; the builtins it calls are no accessors.
func tally(lines []string) []int {
	counts := make([]int, 0, len(lines))

	for _, line := range lines {
		counts = append(counts, len(line))
	}

	return counts
}

// decideByTally refuses on an empty tally, then dispatches.
func (a *API) decideByTally(w http.ResponseWriter, r *http.Request, lines []string) {
	if len(tally(lines)) == 0 {
		a.fail(w, r, errors.New("no lines"))

		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}

// Dispatcher hands commands to the engine.
type Dispatcher struct{}

// Dispatch hands a command over and reads nothing.
func (d *Dispatcher) Dispatch(ctx context.Context, cmd any) error {
	return nil
}

// lookup hands the command over under the name of a projection reader: a
// dispatch wrapper of this package.
func (d *Dispatcher) lookup(ctx context.Context, cmd RenameDealCmd) error {
	return d.Dispatch(ctx, cmd)
}

// RenameDealCmd renames a deal.
type RenameDealCmd struct {
	Name string
}

// Renamer renames deals through an injected lookup: a field that holds a
// function, not a method.
type Renamer struct {
	lookup func(ctx context.Context, id string) (string, error)
}

// renameField decides through the lookup field, then dispatches directly.
func (n *Renamer) renameField(ctx context.Context, engine *Dispatcher, id string) error {
	name, err := n.lookup(ctx, id)
	if err != nil {
		return err
	}

	return engine.Dispatch(ctx, RenameDealCmd{Name: name})
}

// renameByClosure decides through a local closure that carries the
// accessor's name, then dispatches directly.
func renameByClosure(ctx context.Context, engine *Dispatcher, id string) error {
	lookup := func(_ context.Context, key string) (string, error) {
		return "deal-" + key, nil
	}

	name, err := lookup(ctx, id)
	if err != nil {
		return err
	}

	return engine.Dispatch(ctx, RenameDealCmd{Name: name})
}

// renameViaWrapper hands the command to the wrapper of the same name: the
// control that proves the name is in this package's wrapper set.
func renameViaWrapper(ctx context.Context, engine *Dispatcher) error {
	return engine.lookup(ctx, RenameDealCmd{Name: "renamed"})
}
`

// conversionSources is the typed module of the conversion tests.
func conversionSources() map[string]string {
	return map[string]string{
		"sys.go":                   supportSrc,
		"conversion.go":            conversionSrc,
		"pkg/app/app.go":           appPkg,
		"pkg/evidence/evidence.go": evidencePkg,
		"pkg/decoy/decoy.go":       conversionDecoyPkg,
	}
}
