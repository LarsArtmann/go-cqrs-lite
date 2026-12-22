package architecture_test

// Stub packages of the typed E024 fixtures. Each import path contains the
// fragment its qualifier check matches on ("go-cqrs-lite/system",
// "go-cqrs-lite/metaengine", "go-error-family"), and each declaration
// mirrors the real package's shape so generic instantiation type-checks as
// in consumer code.

const e024SystemStub = `package system

import "context"

// System mirrors the system handle the read functions take.
type System struct{}

// Get mirrors system.Get: a point lookup on a Lookup projection.
func Get[R any](ctx context.Context, sys *System, name, key string) (R, error) {
	var zero R

	return zero, nil
}
`

const e024MetaengineStub = `package metaengine

import "context"

// Store mirrors the metaengine store handle.
type Store struct{}

// ExecuteTyped mirrors metaengine.ExecuteTyped: the typed query execution.
func ExecuteTyped[Q any, R any](ctx context.Context, store *Store, input Q) (R, error) {
	var zero R

	return zero, nil
}
`

const e024ErrorFamilyStub = `package errorfamily

// Error mirrors the go-error-family error type.
type Error struct{}

// Error implements error.
func (e *Error) Error() string { return "stub error" }

// NewConflict mirrors errorfamily.NewConflict.
func NewConflict(code, message string) *Error { return &Error{} }

// NewRejection mirrors errorfamily.NewRejection.
func NewRejection(code, message string) *Error { return &Error{} }
`
