package query_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
	"github.com/larsartmann/go-cqrs-lite/core/v5/query"
)

func TestQuery_WithClientID(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	clientID := id.NewClientID()

	qry, err := query.New("ListItems", query.WithClientID(clientID))
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if key, want := query.MetadataKeyClientID, query.MetadataKey("client.id"); key != want {
		t.Errorf("MetadataKeyClientID = %q, want the event convention %q", key, want)
	}

	if got := qry.Metadata().Custom[query.MetadataKeyClientID]; got != clientID.String() {
		t.Errorf("Custom[%q] = %q, want the device key %q", query.MetadataKeyClientID, got, clientID)
	}
}

// TestQuery_WithClientID_AfterDecoding pins the transport path: a decoder
// builds the query, then the dispatch pipeline stamps the device key onto it.
func TestQuery_WithClientID_AfterDecoding(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	clientID := id.NewClientID()

	qry, err := query.New("ListItems")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if _, stamped := qry.Metadata().Custom[query.MetadataKeyClientID]; stamped {
		t.Fatalf("a query built without WithClientID carries the key %q", query.MetadataKeyClientID)
	}

	qry.ApplyOptions(query.WithClientID(clientID))

	if got := qry.Metadata().Custom[query.MetadataKeyClientID]; got != clientID.String() {
		t.Errorf("Custom[%q] = %q after ApplyOptions, want the device key %q",
			query.MetadataKeyClientID, got, clientID)
	}
}
