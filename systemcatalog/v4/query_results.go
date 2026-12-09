package systemcatalog

import (
	"reflect"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

const (
	queryResultStatus = "200"
	queryResultText   = "Query result"
)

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

		for queryIndex := range queries {
			sch, derivable := results[queries[queryIndex].ID]
			if !derivable || len(queries[queryIndex].Responses) > 0 {
				continue
			}

			queries[queryIndex].Responses = []catalog.ResponseSpec{{
				StatusCode:  queryResultStatus,
				Description: queryResultText,
				Examples:    nil,
				Headers:     nil,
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
		if !derivableResult(reg.ResultType) {
			continue
		}

		schemas[catalog.MessageID(reg.Type)] = schemaForType(reg.ResultType)
	}

	return schemas
}

// derivableResult reports whether a result type carries a contract: nil,
// any and error have none.
func derivableResult(result reflect.Type) bool {
	if result == nil || result.Kind() == reflect.Interface && result.NumMethod() == 0 {
		return false
	}

	return result != reflect.TypeOf((*error)(nil)).Elem()
}
