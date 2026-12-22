package architecture_test

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E024: a write path decides from a projection before it dispatches ---

// Stub packages of the typed fixtures. Each import path contains the
// fragment its qualifier check matches on ("go-cqrs-lite/system",
// "go-cqrs-lite/metaengine", "go-error-family"), and each declaration
// mirrors the real package's shape so generic instantiation type-checks as
// in consumer code.

const e024SystemStub = `package system

import "context"

// System mirrors the system handle the read functions take.
type System struct{}

// Get mirrors system.Get: a point lookup on a Lookup projection.
func Get[R any](ctx context.Context, sys *System, name, key string) (R, error) {
	var zero R

	return zero, nil
}
`

const e024MetaengineStub = `package metaengine

import "context"

// Store mirrors the metaengine store handle.
type Store struct{}

// ExecuteTyped mirrors metaengine.ExecuteTyped: the typed query execution.
func ExecuteTyped[Q any, R any](ctx context.Context, store *Store, input Q) (R, error) {
	var zero R

	return zero, nil
}
`

const e024ErrorFamilyStub = `package errorfamily

// Error mirrors the go-error-family error type.
type Error struct{}

// Error implements error.
func (e *Error) Error() string { return "stub error" }

// NewConflict mirrors errorfamily.NewConflict.
func NewConflict(code, message string) *Error { return &Error{} }

// NewRejection mirrors errorfamily.NewRejection.
func NewRejection(code, message string) *Error { return &Error{} }
`

// e024SupportSrc declares the facade every handler fixture builds on: a
// system with two read accessors and Dispatch, and an API with a refusal
// helper and a dispatch wrapper.
const e024SupportSrc = `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/metaengine"
)

// Sys is the application's system facade.
type Sys struct {
	store *metaengine.Store
}

// ContactView is a projection row.
type ContactView struct {
	ID     string
	DealID string
	Email  string
}

// ContactQuery is the query input of the contact projection.
type ContactQuery struct {
	ID      string
	OwnerID string
}

// GetContact reads the contact projection (wraps metaengine.ExecuteTyped).
func (s *Sys) GetContact(ctx context.Context, id string) (*ContactView, error) {
	return metaengine.ExecuteTyped[ContactQuery, *ContactView](ctx, s.store, ContactQuery{ID: id})
}

// FindContacts lists the contacts of an owner (wraps metaengine.ExecuteTyped).
func (s *Sys) FindContacts(ctx context.Context, ownerID string) ([]ContactView, error) {
	return metaengine.ExecuteTyped[ContactQuery, []ContactView](ctx, s.store, ContactQuery{OwnerID: ownerID})
}

// DealView is a projection row.
type DealView struct {
	ID string
}

// DealQuery is the query input of the deal projection.
type DealQuery struct {
	ID string
}

// GetDeal reads the deal projection (wraps metaengine.ExecuteTyped).
func (s *Sys) GetDeal(ctx context.Context, id string) (*DealView, error) {
	return metaengine.ExecuteTyped[DealQuery, *DealView](ctx, s.store, DealQuery{ID: id})
}

// Dispatch hands a command to the system.
func (s *Sys) Dispatch(ctx context.Context, cmd any) error {
	return nil
}

// API serves the deal endpoints.
type API struct {
	sys *Sys
}

// fail answers the request with a conflict status.
func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusConflict)
}

// dispatch sends a command and answers with the error when it fails.
func (a *API) dispatch(w http.ResponseWriter, r *http.Request, cmd any) {
	if err := a.sys.Dispatch(r.Context(), cmd); err != nil {
		a.fail(w, r, err)
	}
}

// DealAddContactCmd adds a contact to a deal.
type DealAddContactCmd struct {
	DealID    string
	ContactID string
}

// CreateContactCmd creates a contact.
type CreateContactCmd struct {
	Email string
}

// UpdateContactCmd overwrites a contact's email.
type UpdateContactCmd struct {
	Email string
}
`

// e024GuardSrc is the handler guard: the read's error answers a refusal,
// then the command goes out.
const e024GuardSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addContact refuses with a conflict when the contact is missing.
func (a *API) addContact(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = contact
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`

// e024ScanSrc is the uniqueness scan: the handler ranges over the rows and
// refuses on a matching email before it dispatches.
const e024ScanSrc = `package main

import (
	"net/http"
	"strings"

	"test.example/stub/go-error-family/errorfamily"
)

// createContact refuses when a contact with the same email already exists.
func (a *API) createContact(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")

	existing, err := a.sys.FindContacts(r.Context(), "co1")
	if err != nil {
		return
	}

	for _, c := range existing {
		if strings.EqualFold(c.Email, email) {
			a.fail(w, r, errorfamily.NewConflict("contact.duplicate", "contact already exists"))
			return
		}
	}

	a.sys.Dispatch(r.Context(), CreateContactCmd{Email: email})
}
`

// e024ScanBreakSrc is the uniqueness scan in its break form: the loop only
// marks the match, and the refusal follows it. The read's result never
// selects between refusing and continuing by itself, so only the scan
// shape can report it.
const e024ScanBreakSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// createContactOnce refuses when the email is taken.
func (a *API) createContactOnce(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	taken := false

	existing, err := a.sys.FindContacts(r.Context(), "co1")
	if err != nil {
		return
	}

	for _, c := range existing {
		if c.Email == email {
			taken = true
			break
		}
	}

	if taken {
		a.fail(w, r, errorfamily.NewConflict("contact.duplicate", "contact already exists"))
		return
	}

	a.sys.Dispatch(r.Context(), CreateContactCmd{Email: email})
}
`

// e024PropagateSrc propagates the read's error plainly and copies a field
// of the row into the command: another rule's shape.
const e024PropagateSrc = `package main

import "context"

// updateContact copies projection fields into a command.
func (a *API) updateContact(ctx context.Context) error {
	view, err := a.sys.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{Email: view.Email})
}
`

// e024ReadAfterDispatchSrc dispatches first and guards a later read.
const e024ReadAfterDispatchSrc = `package main

import (
	"encoding/json"
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addThenShow dispatches first and reads the projection afterwards.
func (a *API) addThenShow(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})

	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = json.NewEncoder(w).Encode(contact)
}
`

// e024JournalSrc decides through a journal fold: the accessor reaches a
// read API, but its name marks the fold, so the guard is sanctioned.
const e024JournalSrc = `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/system"
	"test.example/stub/go-error-family/errorfamily"
)

// DealState is the folded state of a deal.
type DealState struct {
	Closed bool
}

// DealStateFromJournal loads the deal's state from its journal.
func DealStateFromJournal(ctx context.Context, sys *system.System, id string) (*DealState, error) {
	return system.Get[*DealState](ctx, sys, "deals", id)
}

// addFromState refuses when the folded state is closed, then dispatches.
func (a *API) addFromState(w http.ResponseWriter, r *http.Request, sys *system.System) {
	state, err := DealStateFromJournal(r.Context(), sys, "d1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.missing", "deal not found"))
		return
	}

	if state.Closed {
		a.fail(w, r, errorfamily.NewRejection("deal.closed", "deal is closed"))
		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`

// e024ShowSrc is a GET handler: it guards on the read but dispatches nothing.
const e024ShowSrc = `package main

import (
	"encoding/json"
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// showContact checks existence before rendering; nothing is dispatched.
func (a *API) showContact(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = json.NewEncoder(w).Encode(contact)
}
`

// e024TwoGuardsSrc guards two projections before dispatching once.
const e024TwoGuardsSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addBoth guards two projections before dispatching once.
func (a *API) addBoth(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	deal, err := a.sys.GetDeal(r.Context(), "d1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.missing", "deal not found"))
		return
	}

	_, _ = contact, deal
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`

// e024Context builds a typed analysis of the stub packages, the shared
// facade, and the given application files.
func e024Context(t *testing.T, appFiles map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":              e024SystemStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go":      e024MetaengineStub,
		"stub/go-error-family/errorfamily/errorfamily.go": e024ErrorFamilyStub,
		"sys.go": e024SupportSrc,
	}
	maps.Copy(sources, appFiles)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	return ctx
}

// e024Findings runs the detector over the application files.
func e024Findings(t *testing.T, appFiles map[string]string) []finding.Finding {
	t.Helper()

	return ruletest.RunDetector(t, architecture.NewE024Detector(e024Context(t, appFiles)))
}

// e024Line returns the 1-based number of the first line of src holding substr.
func e024Line(src, substr string) int {
	before, _, _ := strings.Cut(src, substr)

	return strings.Count(before, "\n") + 1
}

// e024File returns the loaded file with the given base name.
func e024File(t *testing.T, ctx *analyzer.AnalysisContext, name string) *analyzer.GoFile {
	t.Helper()

	for _, gf := range ctx.GoFiles {
		if filepath.Base(gf.Path) == name {
			return gf
		}
	}

	t.Fatalf("file %s was not loaded", name)

	return nil
}

func TestE024_FiresOnHandlerGuardAtReadSite(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"guard.go": e024GuardSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	if len(findings) != 1 {
		return
	}

	// Anchored at the read, not at the guard or the dispatch; a handler
	// guard is reported with high confidence.
	if got, want := findings[0].Position.Line, e024Line(e024GuardSrc, "a.sys.GetContact("); got != want {
		t.Errorf("finding is anchored at line %d, want the read site at line %d", got, want)
	}

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("handler guard confidence is %s, want high", findings[0].Confidence)
	}

	if !strings.Contains(findings[0].Message, `write path "addContact" decides from projection "GetContact"`) {
		t.Errorf("message must name the function and the projection: %s", findings[0].Message)
	}
}

func TestE024_FiresOnUniquenessScan(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"scan.go": e024ScanSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	// The plain error propagation is no guard; the scan alone reports.
	if len(findings) == 1 && !strings.Contains(findings[0].Message, `"FindContacts"`) {
		t.Errorf("message must name the scanned projection: %s", findings[0].Message)
	}
}

// The break form is invisible to the use classification: only the scan
// shape (a loop over the rows that stops at a match) reports it.
func TestE024_FiresOnUniquenessScanWithBreak(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"scan.go": e024ScanBreakSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	if len(findings) == 1 && findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("uniqueness scan confidence is %s, want high", findings[0].Confidence)
	}
}

func TestE024_SilentOnPlainErrorPropagation(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"update.go": e024PropagateSrc}), "E024", 0)
}

func TestE024_SilentOnReadAfterDispatch(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"show.go": e024ReadAfterDispatchSrc}), "E024", 0)
}

func TestE024_SilentOnJournalFold(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"journal.go": e024JournalSrc}), "E024", 0)
}

func TestE024_SilentOnGuardWithoutDispatchAfter(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"show.go": e024ShowSrc}), "E024", 0)
}

func TestE024_FiresPerGuardRead(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"both.go": e024TwoGuardsSrc})
	ruletest.AssertRule(t, findings, "E024", 2)

	if len(findings) == 2 && findings[0].Position.Line >= findings[1].Position.Line {
		t.Error("the findings must follow the reads in source order")
	}
}

// The same source is a finding as production code, so the test-file flag,
// not the fixture, is what silences it.
func TestE024_SilentOnTestFileSource(t *testing.T) {
	t.Parallel()

	ctx := e024Context(t, map[string]string{"guard.go": e024GuardSrc})
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE024Detector(ctx)), "E024", 1)

	e024File(t, ctx, "guard.go").IsTest = true
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE024Detector(ctx)), "E024", 0)
}
