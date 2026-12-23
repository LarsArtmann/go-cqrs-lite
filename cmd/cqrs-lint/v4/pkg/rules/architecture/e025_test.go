package architecture_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E025: a write path builds a whole-state command from a projection read ---

// e025SupportSrc declares the projection the E025 fixtures copy whole and
// the command they copy it into; the facade (Sys, API, Dispatch, the
// dispatch wrapper) is the E024 one.
const e025SupportSrc = `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/metaengine"
)

// ContactDetailView is a row of the contact detail projection.
type ContactDetailView struct {
	ID    string
	Email string
	Phone string
	Name  string
}

// GetContactDetail reads the contact detail projection (wraps metaengine.ExecuteTyped).
func (s *Sys) GetContactDetail(ctx context.Context, id string) (*ContactDetailView, error) {
	return metaengine.ExecuteTyped[ContactQuery, *ContactDetailView](ctx, s.store, ContactQuery{ID: id})
}

// UpdateContactCmd updates a contact.
type UpdateContactCmd struct {
	ID    string
	Email string
	Phone string
	Name  string
}
`

// e025WholeStateSrc is the snapshot shape: the handler reads the view and
// dispatches it back. Each of view.Email, view.Phone and view.Name is one
// occurrence of the read's result inside the command literal, so the count
// is exactly three.
const e025WholeStateSrc = `package main

import "context"

// updateContact reads the view and dispatches it back.
func (a *API) updateContact(ctx context.Context, id string) error {
	view, err := a.sys.GetContactDetail(ctx, id)
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: view.Email, Phone: view.Phone, Name: view.Name})
}
`

// e025OneFieldSrc copies a single field of the view into the command: one
// copied field is reference resolution, so the rule stays silent.
const e025OneFieldSrc = `package main

import "context"

// setContactEmail copies one field of the view into the command.
func (a *API) setContactEmail(ctx context.Context, id string) error {
	view, err := a.sys.GetContactDetail(ctx, id)
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: view.Email})
}
`

// e025TwoFieldSrc copies two fields of the view into the command: the
// smallest reported snapshot, with medium confidence.
const e025TwoFieldSrc = `package main

import "context"

// setContactDetails copies two fields of the view into the command.
func (a *API) setContactDetails(ctx context.Context, id string) error {
	view, err := a.sys.GetContactDetail(ctx, id)
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: view.Email, Phone: view.Phone})
}
`

// e025GuardedWholeStateSrc is a guard and a snapshot source at once: the
// existence check refuses before the dispatch, so E024 owns the read and
// E025 stays silent (one finding per read site across the two rules).
const e025GuardedWholeStateSrc = `package main

import (
	"context"
	"errors"
)

// updateCheckedContact refuses when the row is missing, then dispatches the
// view back.
func (a *API) updateCheckedContact(ctx context.Context, id string) error {
	view, err := a.sys.GetContactDetail(ctx, id)
	if err != nil {
		return err
	}

	if view == nil {
		return errors.New("contact missing")
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: view.Email, Phone: view.Phone, Name: view.Name})
}
`

// e025IntentOnlySrc sends only what the caller asked for: request values
// and the path ID reach the command, no projection is read.
const e025IntentOnlySrc = `package main

import "net/http"

// renameContact sends the caller's intent.
func (a *API) renameContact(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, UpdateContactCmd{
		ID:    r.PathValue("id"),
		Email: r.FormValue("email"),
		Phone: r.FormValue("phone"),
		Name:  r.FormValue("name"),
	})
}
`

// e025JournalSrc builds the command from a folded state: the accessor
// reaches a read API, but its name marks the fold, so the snapshot is
// journal truth.
const e025JournalSrc = `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// ContactStateFromJournal folds the contact's state from its journal.
func ContactStateFromJournal(ctx context.Context, sys *system.System, id string) (*ContactDetailView, error) {
	return system.Get[*ContactDetailView](ctx, sys, "contacts", id)
}

// updateFromJournal builds the command from the folded state.
func (a *API) updateFromJournal(ctx context.Context, sys *system.System, id string) error {
	state, err := ContactStateFromJournal(ctx, sys, id)
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: state.Email, Phone: state.Phone, Name: state.Name})
}
`

// e025ReadAfterDispatchSrc dispatches first and builds a command from a
// later read. The read sources three command fields, so the order alone is
// what keeps it silent.
const e025ReadAfterDispatchSrc = `package main

import "context"

// echoAfterDispatch dispatches first and returns a command built from a later read.
func (a *API) echoAfterDispatch(ctx context.Context, id string) (UpdateContactCmd, error) {
	err := a.sys.Dispatch(ctx, UpdateContactCmd{ID: id, Email: "next@example.com"})
	if err != nil {
		return UpdateContactCmd{}, err
	}

	view, err := a.sys.GetContactDetail(ctx, id)
	if err != nil {
		return UpdateContactCmd{}, err
	}

	return UpdateContactCmd{ID: id, Email: view.Email, Phone: view.Phone, Name: view.Name}, nil
}
`

// e025Context builds a typed analysis of the stub packages, the shared
// facade, the E025 support file, and the given application files.
func e025Context(t *testing.T, appFiles map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":         e024SystemStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go": e024MetaengineStub,
		"sys.go":    e024SupportSrc,
		"detail.go": e025SupportSrc,
	}
	maps.Copy(sources, appFiles)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	return ctx
}

// e025Findings runs the detector over the application files.
func e025Findings(t *testing.T, appFiles map[string]string) []finding.Finding {
	t.Helper()

	return ruletest.RunDetector(t, architecture.NewE025Detector(e025Context(t, appFiles)))
}

func TestE025_FiresOnWholeStateCommand(t *testing.T) {
	t.Parallel()

	findings := e025Findings(t, map[string]string{"update.go": e025WholeStateSrc})
	ruletest.AssertRule(t, findings, "E025", 1)

	if len(findings) != 1 {
		return
	}

	// Anchored at the read, not at the dispatch; three copied fields are
	// reported with high confidence.
	if got, want := findings[0].Position.Line, e024Line(e025WholeStateSrc, "a.sys.GetContactDetail("); got != want {
		t.Errorf("finding is anchored at line %d, want the read site at line %d", got, want)
	}

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("three-field snapshot confidence is %s, want high", findings[0].Confidence)
	}

	if !strings.Contains(findings[0].Message, `(3 field(s) copied)`) {
		t.Errorf("message must count the three copied fields: %s", findings[0].Message)
	}

	if !strings.Contains(findings[0].Message, `write path "updateContact" builds a command from projection "GetContactDetail"`) {
		t.Errorf("message must name the function and the projection: %s", findings[0].Message)
	}
}

func TestE025_SilentOnSingleFieldCommand(t *testing.T) {
	t.Parallel()

	// One copied field is reference resolution (an ID the command needs),
	// not a snapshot: the rule stays silent.
	ruletest.AssertRule(t, e025Findings(t, map[string]string{"email.go": e025OneFieldSrc}), "E025", 0)
}

func TestE025_MediumConfidenceOnTwoFields(t *testing.T) {
	t.Parallel()

	findings := e025Findings(t, map[string]string{"details.go": e025TwoFieldSrc})
	ruletest.AssertRule(t, findings, "E025", 1)

	if len(findings) != 1 {
		return
	}

	// Two copied fields are the smallest reported snapshot, with medium
	// confidence.
	if findings[0].Confidence != finding.ConfidenceMedium {
		t.Errorf("two-field snapshot confidence is %s, want medium", findings[0].Confidence)
	}

	if !strings.Contains(findings[0].Message, `write path "setContactDetails" builds a command from projection "GetContactDetail" (2 field(s) copied)`) {
		t.Errorf("message must name the function, the projection and the field count: %s", findings[0].Message)
	}
}

func TestE025_SilentOnGuardRead(t *testing.T) {
	t.Parallel()

	// The read is also a guard (an existence check that refuses before the
	// dispatch): E024 owns it, so E025 stays silent.
	ruletest.AssertRule(t, e025Findings(t, map[string]string{"checked.go": e025GuardedWholeStateSrc}), "E025", 0)
}

func TestE025_SilentOnIntentOnlyCommand(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e025Findings(t, map[string]string{"rename.go": e025IntentOnlySrc}), "E025", 0)
}

func TestE025_SilentOnJournalFold(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e025Findings(t, map[string]string{"journal.go": e025JournalSrc}), "E025", 0)
}

func TestE025_SilentOnReadAfterDispatch(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e025Findings(t, map[string]string{"after.go": e025ReadAfterDispatchSrc}), "E025", 0)
}

// The same source is a finding as production code, so the test-file flag,
// not the fixture, is what silences it.
func TestE025_SilentOnTestFileSource(t *testing.T) {
	t.Parallel()

	ctx := e025Context(t, map[string]string{"update.go": e025WholeStateSrc})
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE025Detector(ctx)), "E025", 1)

	e024File(t, ctx, "update.go").IsTest = true
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE025Detector(ctx)), "E025", 0)
}
