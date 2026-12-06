package metaengine_test

import (
	"context"
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

type errorCodesSampleCreated struct{ ID string }

type errorCodesSampleUpdated struct{ ID string }

type errorCodesSampleDeleted struct{ ID string }

type errorCodesOtherCreated struct{ ID string }

type errorCodesOtherUpdated struct{ ID string }

type errorCodesOtherDeleted struct{ ID string }

type errorCodesIntCreated int

type errorCodesBadKeyCreated struct{ Name string }

type errorCodesFailingRule struct{}

func (errorCodesFailingRule) Name() string { return "codes-failing" }

func (errorCodesFailingRule) Apply(_ *metaengine.PlanResult, _ metaengine.PlanContext) error {
	return errors.New("boom")
}

func errorCodesAssert(t *testing.T, err error, code string) {
	t.Helper()

	if err == nil {
		t.Fatalf("want error with code %s, got nil", code)
	}

	if got := errorfamily.Code(err); got != code {
		t.Errorf("code = %q, want %q (err: %v)", got, code, err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection (err: %v)", got, err)
	}
}

func TestErrorCodes_AutoNamedEvents(t *testing.T) {
	t.Parallel()

	type view struct{ ID string }

	cases := []struct {
		name    string
		code    string
		samples []metaengine.NamedSample
	}{
		{
			name:    "nil sample",
			code:    "metaengine.auto_named_events_nil_sample",
			samples: []metaengine.NamedSample{metaengine.NamedEvent("a.created", nil)},
		},
		{
			name: "multiple created",
			code: "metaengine.auto_named_events_multiple_created",
			samples: []metaengine.NamedSample{
				metaengine.NamedEvent("a.created", errorCodesSampleCreated{}),
				metaengine.NamedEvent("b.created", errorCodesOtherCreated{}),
			},
		},
		{
			name: "multiple updated",
			code: "metaengine.auto_named_events_multiple_updated",
			samples: []metaengine.NamedSample{
				metaengine.NamedEvent("a.created", errorCodesSampleCreated{}),
				metaengine.NamedEvent("a.updated", errorCodesSampleUpdated{}),
				metaengine.NamedEvent("b.updated", errorCodesOtherUpdated{}),
			},
		},
		{
			name: "multiple deleted",
			code: "metaengine.auto_named_events_multiple_deleted",
			samples: []metaengine.NamedSample{
				metaengine.NamedEvent("a.created", errorCodesSampleCreated{}),
				metaengine.NamedEvent("a.deleted", errorCodesSampleDeleted{}),
				metaengine.NamedEvent("b.deleted", errorCodesOtherDeleted{}),
			},
		},
		{
			name:    "suffix mismatch",
			code:    "metaengine.auto_named_events_suffix_mismatch",
			samples: []metaengine.NamedSample{metaengine.NamedEvent("a.created", struct{}{})},
		},
		{
			name:    "no created sample",
			code:    "metaengine.auto_named_events_no_created_sample",
			samples: []metaengine.NamedSample{metaengine.NamedEvent("a.updated", errorCodesSampleUpdated{})},
		},
		{
			name: "sample not struct",
			code: "metaengine.auto_named_events_sample_not_struct",
			samples: []metaengine.NamedSample{
				metaengine.NamedEvent("a.created", errorCodesIntCreated(7)),
			},
		},
		{
			name: "sample unusable",
			code: "metaengine.auto_named_events_sample_unusable",
			samples: []metaengine.NamedSample{
				metaengine.NamedEvent("a.created", errorCodesBadKeyCreated{}),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := metaengine.AutoCRUDByNamedEvents[view]("ID", tc.samples...)
			errorCodesAssert(t, err, tc.code)
		})
	}
}

func TestErrorCodes_ValidateQueryIdents(t *testing.T) {
	t.Parallel()

	badFilter := []metaengine.FilterSpec{{
		Column: "na\"me", Op: metaengine.FilterEq, Value: 1,
	}}
	badSort := &metaengine.SortSpec{Column: "na;me"}

	cases := []struct {
		name    string
		code    string
		filters []metaengine.FilterSpec
		sort    *metaengine.SortSpec
		columns []string
	}{
		{
			name: "filter column invalid", code: "metaengine.filter_column_invalid",
			filters: badFilter,
		},
		{
			name: "query column invalid via sort", code: "metaengine.query_column_invalid",
			sort: badSort,
		},
		{
			name: "query column invalid via extra column", code: "metaengine.query_column_invalid",
			columns: []string{"ok_col", "drop(1)"},
		},
		{
			name: "filter in list required", code: "metaengine.filter_in_list_required",
			filters: []metaengine.FilterSpec{{
				Column: "Status", Op: metaengine.FilterIn, Value: []string{"open"},
			}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := metaengine.ValidateQueryIdents(tc.filters, tc.sort, tc.columns...)
			errorCodesAssert(t, err, tc.code)
		})
	}
}

func errorCodesReader(t *testing.T) *metaengine.TypedReader[FindTaskResult] {
	t.Helper()

	eng := &fakeEngine{profile: metaengine.EngineProfile{
		Name: "codes-agg-only",
		Supports: map[metaengine.ADT]metaengine.Complexity{
			metaengine.ADTMap: metaengine.ComplexityO1,
		},
	}}

	store, err := metaengine.Plan([]metaengine.Engine{eng}, findTaskQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	return metaengine.NewReader[FindTaskResult](store, "find_task")
}

func TestErrorCodes_TypedReaderAggregates(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	badGroup := metaengine.FilterSpec{Column: "Status", Op: metaengine.FilterEq, Value: "open"}

	cases := []struct {
		name string
		code string
		call func(r *metaengine.TypedReader[FindTaskResult]) error
	}{
		{
			name: "sum column invalid", code: "metaengine.aggregate_column_invalid",
			call: func(r *metaengine.TypedReader[FindTaskResult]) error {
				_, err := r.Sum(ctx, "pri)ority")
				return err
			},
		},
		{
			name: "distinct column invalid", code: "metaengine.aggregate_column_invalid",
			call: func(r *metaengine.TypedReader[FindTaskResult]) error {
				_, err := r.Distinct(ctx, "sta'tus")
				return err
			},
		},
		{
			name: "grouped count column invalid", code: "metaengine.aggregate_column_invalid",
			call: func(r *metaengine.TypedReader[FindTaskResult]) error {
				_, err := r.GroupedCount(ctx, "sta tus;--")
				return err
			},
		},
		{
			name: "or groups need go scan", code: "metaengine.or_groups_need_go_scan",
			call: func(r *metaengine.TypedReader[FindTaskResult]) error {
				_, err := r.Count(ctx, metaengine.WithOr(badGroup))
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errorCodesAssert(t, tc.call(errorCodesReader(t)), tc.code)
		})
	}
}

func TestErrorCodes_RulePipeline(t *testing.T) {
	t.Parallel()

	pipeline := metaengine.NewRulePipeline(errorCodesFailingRule{})
	err := pipeline.Apply(&metaengine.PlanResult{}, metaengine.PlanContext{})

	if err == nil {
		t.Fatal("want a rule failure error, got nil")
	}

	if got := errorfamily.Code(err); got != "metaengine.rule_apply_failed" {
		t.Errorf("code = %q, want metaengine.rule_apply_failed (err: %v)", got, err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Infrastructure {
		t.Errorf("family = %v, want Infrastructure (err: %v)", got, err)
	}
}
