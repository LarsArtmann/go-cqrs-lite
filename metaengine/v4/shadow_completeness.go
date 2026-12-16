package metaengine

// A shadow engine's completeness ([ReplicationStatus.Complete]) is a fact
// apart from its staleness. A stale shadow stopped replicating. An incomplete
// one never held the records the store applied before it was added, while
// replication to it runs healthy: Applied counts up from zero, Stale stays
// false, and nothing else in the status says that its read models miss
// history (GitHub issue #188). The flag is therefore conservative. A
// replicator starts incomplete unless the store can prove the opposite, and
// only a catch-up, replay or backfill that reached the journal's head flips
// it. [Store.PromoteEngine] refuses an incomplete shadow.

// journalEmptyLocked reports whether the store's journal holds no record yet,
// the one case in which a shadow added right now misses nothing: every later
// record reaches it as a live job. A store without an attached EventLog keeps
// no journal and cannot prove it. The caller must hold s.mu; the log's own
// lock nests inside it, the order the apply path records under (s.mu, then
// the log's lock).
func (s *Store) journalEmptyLocked() bool {
	return s.eventLog != nil && s.eventLog.Len() == 0
}

// headRecordID returns the record ID of the journal's newest record. It is
// empty when the journal holds nothing and when its newest record carries no
// ID (an event applied without a record ID): no replay can name such a head,
// so reaching it is never proven.
func (l *EventLog) headRecordID() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.events) == 0 {
		return ""
	}

	return l.events[len(l.events)-1].Record.ID
}

// markComplete records that the shadow holds every record the store applied.
func (r *replicator) markComplete() { r.complete.Store(true) }

// isComplete reports whether the shadow is known to hold every record the
// store applied.
func (r *replicator) isComplete() bool { return r.complete.Load() }

// inheritCompletenessFrom gives a replicator that takes a shadow over from
// the replicator it replaces the shadow's completeness. An emptied engine
// (reset) holds nothing, so a reset catch-up starts incomplete until it
// reaches the head; without a reset the engine's content did not change, and
// neither does the flag.
func (r *replicator) inheritCompletenessFrom(old *replicator, reset bool) {
	r.complete.Store(!reset && old.isComplete())
}

// noteReplayAtHead marks rep complete when the replay that just applied
// events to it reached the journal's head: its last event is the journal's
// newest record. A replay that stopped short of the head, one whose events
// carry no record IDs, and a store without an EventLog prove nothing.
func (s *Store) noteReplayAtHead(rep *replicator, events []EventInput) {
	if len(events) == 0 || s.eventLog == nil {
		return
	}

	last := events[len(events)-1].Record.ID
	if last != "" && last == s.eventLog.headRecordID() {
		rep.markComplete()
	}
}

// noteDemotion marks the shadow a demotion created complete: its mirror
// catch-up replayed the log snapshot the transition took under the store
// write lock, so from there on the mirror holds the journal's head. A
// quarantined engine stays incomplete: while it was quarantined its folds
// were rerouted to a healthy engine, so the collections it served before the
// demotion may be behind.
func (s *Store) noteDemotion(rep *replicator, name string) {
	if !s.engineQuarantined(name) {
		rep.markComplete()
	}
}
