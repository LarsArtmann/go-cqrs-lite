package systemcatalog

import (
	"context"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// TestFromDomainConfig_TypedQueryResultBecomesResponse pins that a query
// handler's result type R is derived as the 200 response schema of its
// message, and that the derived catalog stays valid.
func TestFromDomainConfig_TypedQueryResultBecomesResponse(t *testing.T) {
	cat := deriveFixture(t)

	qry := messageByID(t, cat.Services[0].Queries, "task.list")

	if len(qry.Responses) != 1 {
		t.Fatalf("responses = %+v, want exactly one", qry.Responses)
	}

	resp := qry.Responses[0]
	if resp.StatusCode != queryResultStatus || resp.Schema == nil {
		t.Fatalf("response = %+v, want a %s with a schema", resp, queryResultStatus)
	}

	if violations := cat.Validate(); len(violations) > 0 {
		t.Fatalf("derived catalog invalid: %v", violations)
	}
}

// TestFromDomainConfig_UntypedQueryResultDerivesNoResponse pins that a
// handler returning any has no contract to derive.
func TestFromDomainConfig_UntypedQueryResultDerivesNoResponse(t *testing.T) {
	domain := fixtureDomain()
	fixtureQueries := domain.Queries
	domain.Queries = func(sys *system.System) {
		fixtureQueries(sys)
		system.RegisterQuery[listTasksQuery, any](sys, "task.any",
			func(ctx context.Context, _ listTasksQuery) (any, error) { return nil, nil })
	}

	cat, err := FromDomainConfig(context.Background(), domain)
	if err != nil {
		t.Fatalf("FromSystem: %v", err)
	}

	qry := messageByID(t, cat.Services[0].Queries, "task.any")

	if len(qry.Responses) != 0 {
		t.Fatalf("responses = %+v, want none for an untyped result", qry.Responses)
	}
}
