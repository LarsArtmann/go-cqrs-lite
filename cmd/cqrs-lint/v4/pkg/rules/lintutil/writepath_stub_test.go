package lintutil_test

// Stub packages of the typed fixtures. Each import path contains the
// fragment its qualifier check matches on ("go-cqrs-lite/system",
// "go-cqrs-lite/metaengine", "go-error-family"), and each declaration mirrors
// the real package's shape so generic instantiation and option calls parse
// and type-check exactly as in consumer code.

const stubSystemPkg = `package system

import "context"

// System mirrors the system handle the read functions take.
type System struct{}

// Get mirrors system.Get: a point lookup on a Lookup projection.
func Get[R any](ctx context.Context, sys *System, name, key string) (R, error) {
	var zero R

	return zero, nil
}

// Find mirrors system.Find: a filtered scan of a QuerySet projection.
func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}

// GetCount mirrors system.GetCount: the counters of a Count projection.
func GetCount(ctx context.Context, sys *System, name string) (map[string]int64, error) {
	return nil, nil
}

// FindOption mirrors the functional option type of Find.
type FindOption func()

// Where mirrors system.Where.
func Where(field string, value any) FindOption { return nil }

// OrderBy mirrors system.OrderBy.
func OrderBy(field string, desc bool) FindOption { return nil }

// Limit mirrors system.Limit.
func Limit(n int) FindOption { return nil }

// Unlimited mirrors system.Unlimited.
func Unlimited() FindOption { return nil }

// Exact mirrors system.Exact.
func Exact() FindOption { return nil }
`

const stubMetaenginePkg = `package metaengine

import "context"

// Store mirrors the metaengine store handle.
type Store struct{}

// ExecuteTyped mirrors metaengine.ExecuteTyped: the typed query execution.
func ExecuteTyped[Q any, R any](ctx context.Context, store *Store, input Q) (R, error) {
	var zero R

	return zero, nil
}

// Execute mirrors metaengine.Execute.
func Execute(ctx context.Context, store *Store, input any) (any, error) {
	return nil, nil
}

// ExecuteRaw mirrors metaengine.ExecuteRaw.
func ExecuteRaw(ctx context.Context, store *Store, name string, input any) (any, error) {
	return nil, nil
}
`

const stubErrorFamilyPkg = `package errorfamily

// Error mirrors the go-error-family error type.
type Error struct{}

// Error implements error.
func (e *Error) Error() string { return "stub error" }

// NewConflict mirrors errorfamily.NewConflict.
func NewConflict(code, message string) *Error { return &Error{} }

// NewRejection mirrors errorfamily.NewRejection.
func NewRejection(code, message string) *Error { return &Error{} }
`
