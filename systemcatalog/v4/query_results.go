package systemcatalog

import (
	"reflect"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

const (
	queryResultStatus  = "200"
	queryResultSummary = "Query result"
)

// untypedResult is the result type of a handler whose R is any: there is no
// contract to derive, so the query keeps no response.
var untypedResult = reflect.TypeFor[any]()

// attachQueryResults records each registered query's result type R on its
// derived message as the 200 response schema. A query with an untyped or
// error result, or one that already declares responses, is left untouched.
func attachQueryResults(cat *catalog.Catalog, sys *system.System) {
	results := queryResultSchemas(sys)
	if len(results) == 0 {
		return
	}

	for si := range cat.Services {
		queries := cat.Services[si].Queries

		for qi := range queries {
			sch, derivable := results[queries[qi].ID]
			if !derivable || len(queries[qi].Responses) > 0 {
				continue
			}

			queries[qi].Responses = []catalog.ResponseSpec{{
				StatusCode:  queryResultStatus,
				Description: queryResultSummary,
				Schema:      sch,
			}}
		}
	}
}

// queryResultSchemas maps each query id whose handler returns a typed,
// non-error result to the schema of that result.
func queryResultSchemas(sys *system.System) map[catalog.MessageID]*catalog.Schema {
	schemas := make(map[catalog.MessageID]*catalog.Schema)

	for _, reg := range sys.QueryRegistrations() {
		if reg.ResultType == nil || reg.ResultType == untypedResult || reflect.TypeOf((*error)(nil)).Elem() == reg.ResultType {
			continue
		}

		schemas[catalog.MessageID(reg.Type)] = schemaForType(reg.ResultType)
	}

	return schemas
}
