package query

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// ForUser returns the persisted queries a user was recorded issuing, in
// journal order (oldest first). A zero userID matches the records that carry
// no user, which are the anonymous reads.
//
// One call reads the whole journal and keeps the matching records, so it
// costs O(journal): about 20 µs per record on a SQLite-backed store
// (measured 2026-11-26: 30,000 records in 594 ms). That stays inside an
// interactive request to tens of thousands of records. A query log that
// outgrows it should be read through subject-keyed streams, which return one
// subject's records without scanning the journal.
//
// A nil journal is [ErrJournalRequired]. A read failure is returned as the
// journal reported it.
func ForUser(ctx context.Context, journal QueryJournal, userID id.UserID) ([]*PersistedQuery, error) {
	return selectJournal(ctx, journal, func(meta Metadata) bool { return meta.UserID == userID })
}

// ForActor returns the persisted queries an actor was recorded issuing, in
// journal order (oldest first). A zero actorID matches the records that carry
// no actor. Cost and error contract are those of [ForUser].
func ForActor(ctx context.Context, journal QueryJournal, actorID id.ActorID) ([]*PersistedQuery, error) {
	return selectJournal(ctx, journal, func(meta Metadata) bool { return meta.ActorID == actorID })
}

// selectJournal reads the journal and keeps the records whose metadata the
// predicate accepts. It reads the unexported metadata field on purpose:
// Metadata clones on every call, and a journal scan must not clone each
// record's map.
func selectJournal(
	ctx context.Context,
	journal QueryJournal,
	keep func(Metadata) bool,
) ([]*PersistedQuery, error) {
	if journal == nil {
		return nil, ErrJournalRequired
	}

	records, err := journal.ReadAllQueries(ctx)
	if err != nil {
		return nil, err
	}

	matched := make([]*PersistedQuery, 0)

	for _, record := range records {
		if keep(record.metadata) {
			matched = append(matched, record)
		}
	}

	return matched, nil
}
