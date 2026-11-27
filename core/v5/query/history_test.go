package query_test

import (
	"context"
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
	"github.com/larsartmann/go-cqrs-lite/core/v5/metadata"
	"github.com/larsartmann/go-cqrs-lite/core/v5/query"
	"github.com/larsartmann/go-cqrs-lite/core/v5/record"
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
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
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

func TestForUser_KeepsOnlyThatUserInJournalOrder(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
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
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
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
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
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
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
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
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	readErr := errors.New("journal unavailable")
	journal := &journalFake{err: readErr}

	if _, err := query.ForUser(context.Background(), journal, id.NewUserID()); !errors.Is(err, readErr) {
		t.Errorf("ForUser error = %v, want the journal's own error", err)
	}
}

// TestForActor_ResolvesTheStringlyActor pins the v5 actor resolution: a
// record stamped through the id.ActorID twin resolves to the structural
// actor, so ForActor finds it.
func TestForActor_ResolvesTheStringlyActor(t *testing.T) {
	t.Parallel()

	user := id.NewUserID()
	scheduler := record.Actor{Kind: record.ActorSystem, Raw: "scheduler"}
	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Search", query.WithActor(id.NewUserActor(user))),
		recordedQuery(t, "Search", query.WithActor(id.NewSystemActor("scheduler"))),
		recordedQuery(t, "Report.Run", query.WithActor(id.NewSystemActor("scheduler"))),
	}}

	got, err := query.ForActor(context.Background(), journal, scheduler)
	if err != nil {
		t.Fatalf("ForActor: %v", err)
	}

	if want := []query.Type{"Search", "Report.Run"}; !equalTypes(recordedTypes(got), want) {
		t.Errorf("ForActor types = %v, want %v (only the scheduler's records, journal order)", recordedTypes(got), want)
	}
}

// TestForActor_MatchesTheStructuralActor pins the canonical v5 shape: a
// record that carries only the structural Actor field is found.
func TestForActor_MatchesTheStructuralActor(t *testing.T) {
	t.Parallel()

	bot := record.Actor{Kind: record.ActorBot, Raw: "indexer"}
	structural := query.Metadata{Tracing: metadata.Tracing{Actor: bot}}
	journal := &journalFake{records: []*query.PersistedQuery{
		recordedQuery(t, "Reindex", query.WithUserID(id.NewUserID())),
	}}

	structuralRecord, err := query.NewPersistedQuery("Reindex", nil, query.WithQueryMetadata(structural))
	if err != nil {
		t.Fatalf("query.NewPersistedQuery: %v", err)
	}

	journal.records = append(journal.records, structuralRecord)

	got, err := query.ForActor(context.Background(), journal, bot)
	if err != nil {
		t.Fatalf("ForActor: %v", err)
	}

	if len(got) != 1 || got[0].Metadata().Actor != bot {
		t.Errorf("ForActor returned %d records, want the one carrying the structural actor", len(got))
	}
}

func TestForActor_NilJournalIsRejected(t *testing.T) {
	t.Parallel()

	_, err := query.ForActor(context.Background(), nil, record.Actor{Kind: record.ActorUser, Raw: "01J"})
	if !errors.Is(err, query.ErrJournalRequired) {
		t.Errorf("ForActor(nil) error = %v, want ErrJournalRequired", err)
	}
}
