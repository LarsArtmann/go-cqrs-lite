package query_test

import (
	"context"
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
)

// journalFake is a query.QueryJournal over a fixed trail.
type journalFake struct {
	records []*query.PersistedQuery
	err     error
}

func (j *journalFake) ReadAllQueries(context.Context) ([]*query.PersistedQuery, error) {
	return j.records, j.err
}

// recordedQuery builds one persisted query the way the audit middleware does:
// the metadata a transport stamped onto the query rides onto the record.
func recordedQuery(t *testing.T, queryType query.Type, opts ...query.Option) *query.PersistedQuery {
	t.Helper()

	basic, err := query.New(queryType, opts...)
	if err != nil {
		t.Fatalf("query.New(%s): %v", queryType, err)
	}

	persisted, err := query.NewPersistedQuery(queryType, nil, query.WithQueryMetadata(basic.Metadata()))
	if err != nil {
		t.Fatalf("query.NewPersistedQuery(%s): %v", queryType, err)
	}

	return persisted
}

// recordedTypes lists the types of a trail, in order.
func recordedTypes(records []*query.PersistedQuery) []query.Type {
	types := make([]query.Type, 0, len(records))
	for _, record := range records {
		types = append(types, record.Type())
	}

	return types
}

func TestForUser_KeepsOnlyThatUserInJournalOrder(t *testing.T) {
	t.Parallel()

	alice, bob := id.NewUserID(), id.NewUserID()
	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Cart.View", query.WithUserID(alice)),
		recordedQuery(t, "Cart.View", query.WithUserID(bob)),
		recordedQuery(t, "Search", query.WithUserID(alice)),
	}}

	got, err := query.ForUser(context.Background(), journal, alice)
	if err != nil {
		t.Fatalf("ForUser: %v", err)
	}

	if want := []query.Type{"Cart.View", "Search"}; !equalTypes(recordedTypes(got), want) {
		t.Errorf("ForUser types = %v, want %v (only Alice's records, journal order)", recordedTypes(got), want)
	}
}

func TestForUser_AUserWithoutRecordsIsEmpty(t *testing.T) {
	t.Parallel()

	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Cart.View", query.WithUserID(id.NewUserID())),
	}}

	got, err := query.ForUser(context.Background(), journal, id.NewUserID())
	if err != nil {
		t.Fatalf("ForUser: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("ForUser returned %d records for a user that issued none", len(got))
	}
}

// TestForUser_ZeroUserMatchesAnonymousReads pins the zero-ID contract: the
// records that carry no user are exactly the anonymous reads.
func TestForUser_ZeroUserMatchesAnonymousReads(t *testing.T) {
	t.Parallel()

	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Search"),
		recordedQuery(t, "Search", query.WithUserID(id.NewUserID())),
	}}

	got, err := query.ForUser(context.Background(), journal, id.UserID{})
	if err != nil {
		t.Fatalf("ForUser: %v", err)
	}

	if len(got) != 1 {
		t.Errorf("ForUser(zero) returned %d records, want the one anonymous read", len(got))
	}
}

func TestForUser_NilJournalIsRejected(t *testing.T) {
	t.Parallel()

	got, err := query.ForUser(context.Background(), nil, id.NewUserID())
	if !errors.Is(err, query.ErrJournalRequired) {
		t.Fatalf("ForUser(nil) error = %v, want ErrJournalRequired", err)
	}

	if got != nil {
		t.Errorf("ForUser(nil) records = %v, want nil", recordedTypes(got))
	}

	if family := errorfamily.Classify(err); family != errorfamily.Rejection {
		t.Errorf("ForUser(nil) family = %v, want Rejection", family)
	}

	if code := errorfamily.Code(err); code != "query.journal_required" {
		t.Errorf("ForUser(nil) code = %q, want %q", code, "query.journal_required")
	}
}

func TestForUser_ReadFailureIsReturnedAsReported(t *testing.T) {
	t.Parallel()

	readErr := errors.New("journal unavailable")
	journal := &journalFake{err: readErr}

	if _, err := query.ForUser(context.Background(), journal, id.NewUserID()); !errors.Is(err, readErr) {
		t.Errorf("ForUser error = %v, want the journal's own error", err)
	}
}

func TestForActor_KeepsOnlyThatActorInJournalOrder(t *testing.T) {
	t.Parallel()

	user, scheduler := id.NewUserActor(id.NewUserID()), id.NewSystemActor("scheduler")
	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Search", query.WithActor(user)),
		recordedQuery(t, "Search", query.WithActor(scheduler)),
		recordedQuery(t, "Report.Run", query.WithActor(scheduler)),
	}}

	got, err := query.ForActor(context.Background(), journal, scheduler)
	if err != nil {
		t.Fatalf("ForActor: %v", err)
	}

	if want := []query.Type{"Search", "Report.Run"}; !equalTypes(recordedTypes(got), want) {
		t.Errorf("ForActor types = %v, want %v (only the scheduler's records, journal order)", recordedTypes(got), want)
	}
}

func TestForActor_NilJournalIsRejected(t *testing.T) {
	t.Parallel()

	if _, err := query.ForActor(context.Background(), nil, id.NewUserActor(id.NewUserID())); !errors.Is(
		err, query.ErrJournalRequired,
	) {
		t.Errorf("ForActor(nil) error = %v, want ErrJournalRequired", err)
	}
}

func equalTypes(got, want []query.Type) bool {
	if len(got) != len(want) {
		return false
	}

	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}

	return true
}
