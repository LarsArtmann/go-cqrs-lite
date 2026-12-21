package correctness_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// stubMetaenginePkg is a local stub whose import path contains the
// "go-cqrs-lite/metaengine" qualifier fragment IsQualifierFor matches on,
// and whose declaration shapes mirror the real package: generic Query with
// two type arguments, fold arms with the handler last, and Delta/Append as
// the relative-return types.
const stubMetaenginePkg = `package metaengine

// Query mirrors the real generic declaration shape.
func Query[Q any, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

// QueryDecl mirrors the real declaration handle.
type QueryDecl[Q any, R any] struct{}

// Delta mirrors the real relative-counter return type.
type Delta map[string]int64

// Append mirrors the real log-append return type.
type Append struct{ Value any }

// Fold mirrors the real arm handle.
type Fold struct{}

// On mirrors the real fold arm constructor (handler last).
func On[E any](sample E, handler any) Fold { return Fold{} }

// OnTyped mirrors the real typed arm constructor (handler last).
func OnTyped[E any](eventType string, sample E, handler any) Fold { return Fold{} }

// OnRecord mirrors the real record arm constructor (handler last).
func OnRecord[E any](sample E, handler any) Fold { return Fold{} }

// OnRecordTyped mirrors the real typed record arm constructor (handler last).
func OnRecordTyped[E any](eventType string, sample E, handler any) Fold { return Fold{} }
`

// stubForeignPkg defines a Delta type OUTSIDE the metaengine qualifier, so
// the foreign-origin test can pin the qualifier check on result types.
const stubForeignPkg = `package foreigndelta

// Delta is a non-metaengine type that shares the relative-return name.
type Delta map[string]int64
`

// runC045 builds a typed context from sources and runs the C045 detector.
func runC045(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	defer cleanup()

	return ruletest.RunDetector(t, correctness.NewC045Detector(ctx))
}

func TestC045_DeltaReturnArmFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var CountUsers = metaengine.Query[Input, metaengine.Delta]("count_users",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) metaengine.Delta {
		return metaengine.Delta{"total": 1}
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)

	if !strings.Contains(findings[0].Message, "count_users") {
		t.Fatalf("finding should name the collection: %s", findings[0].Message)
	}

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Fatalf("Delta return must be high confidence, got %v", findings[0].Confidence)
	}
}

func TestC045_MixedDeltaAndAppendArmsFireOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type A struct{}
type B struct{}
type C struct{}
type D struct{}

var Mixed = metaengine.Query[Input, metaengine.Delta]("mixed",
	metaengine.On(A{}, func(s State, e A) metaengine.Delta { return metaengine.Delta{} }),
	metaengine.On(B{}, func(s State, e B) metaengine.Delta { return metaengine.Delta{} }),
	metaengine.OnRecord(C{}, func(s State, e C) metaengine.Delta { return metaengine.Delta{} }),
	metaengine.OnRecord(D{}, func(s State, e D) metaengine.Append { return metaengine.Append{} }),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)

	if !strings.Contains(findings[0].Message, `"mixed": 4`) {
		t.Fatalf("finding should count 4 relative arms for the collection: %s", findings[0].Message)
	}
}

func TestC045_AppendOnlyQueryFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var AuditLog = metaengine.Query[Input, metaengine.Append]("audit",
	metaengine.OnRecord(UserCreated{}, func(s State, e UserCreated) metaengine.Append {
		return metaengine.Append{Value: e}
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)

	if !strings.Contains(findings[0].Message, "Append log return(s)") {
		t.Fatalf("finding should name the Append kind: %s", findings[0].Message)
	}
}

func TestC045_InPlaceIncrementFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var Counter = metaengine.Query[Input, State]("counter",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) State {
		s.Count++
		return s
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)

	if findings[0].Confidence != finding.ConfidenceMedium {
		t.Fatalf("in-place mutation must be medium confidence, got %v", findings[0].Confidence)
	}
}

func TestC045_LocalAccumulatorStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var Safe = metaengine.Query[Input, int]("safe",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) int {
		total := 0
		total++
		return total
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 0)
}

func TestC045_AbsoluteValueFoldsStaySilent(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var Absolute = metaengine.Query[Input, State]("absolute",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) (string, State) {
		return e.ID, State{Count: s.Count + 1}
	}),
	metaengine.On(UserCreated{}, func(s State, e UserCreated) State {
		return State{Count: 1}
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 0)
}

func TestC045_IdempotentArmsStaySilent(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }
type UserDeleted struct{ ID string }

var Pure = metaengine.Query[Input, State]("pure",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) State { return s }),
	metaengine.OnRecord(UserDeleted{}, func(_ State, e UserDeleted) State {
		return State{}
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 0)
}

func TestC045_ForeignDeltaTypeStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"stub/other/foreigndelta/foreigndelta.go":    stubForeignPkg,
		"proj.go": `package main

import (
	"test.example/stub/go-cqrs-lite/metaengine"
	foreign "test.example/stub/other/foreigndelta"
)

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var Foreign = metaengine.Query[Input, foreign.Delta]("foreign",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) foreign.Delta {
		return foreign.Delta{}
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 0)
}

func TestC045_CompoundAssignOnTypedArmFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var TypedCounter = metaengine.Query[Input, State]("typed_counter",
	metaengine.OnRecordTyped("user.created", UserCreated{}, func(s State, e UserCreated) State {
		s.Count += 1
		return s
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)

	if !strings.Contains(findings[0].Message, "typed_counter") {
		t.Fatalf("finding should name the collection: %s", findings[0].Message)
	}
}

func TestC045_SelfRefAssignAndCapturedVarFireOnce(t *testing.T) {
	t.Parallel()

	findings := runC045(t, map[string]string{
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"proj.go": `package main

import "test.example/stub/go-cqrs-lite/metaengine"

var total int

type Input struct{ ID string }
type State struct{ Count int }
type UserCreated struct{ ID string }

var Mixed = metaengine.Query[Input, State]("mixed_mutation",
	metaengine.On(UserCreated{}, func(s State, e UserCreated) State {
		s.Count = s.Count - 1
		return s
	}),
	metaengine.OnRecord(UserCreated{}, func(s State, e UserCreated) int {
		total++
		return total
	}),
)
`,
	})
	ruletest.AssertRule(t, findings, "C045", 1)
}
