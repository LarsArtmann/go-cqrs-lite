package performance_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/performance"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// stubSystemPkg is a local stub whose import path contains the
// "go-cqrs-lite/system" qualifier fragment IsQualifierFor matches on, so the
// typed fixtures resolve system.Find and its six options exactly like
// production code does.
const stubSystemPkg = `package system

import "context"

type System struct{}

type SortOrder bool

const (
	Asc  SortOrder = false
	Desc SortOrder = true
)

type FindOption func(*findConfig)

type findConfig struct{}

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}

func Where(field string, value any) FindOption { return nil }

func OrderBy(field string, order SortOrder) FindOption { return nil }

func Limit(n int) FindOption { return nil }

func Unlimited() FindOption { return nil }

func Exact() FindOption { return nil }

func After(cursor string) FindOption { return nil }
`

// stubCachePkg is a second stub with a DIFFERENT qualifier, so the
// other-package Find case exercises the qualifier resolution, not just the
// generic-instantiation shape.
const stubCachePkg = `package cache

import "context"

type Cache struct{}

type FindOption func(*cacheConfig)

type cacheConfig struct{}

func Find[R any](ctx context.Context, c *Cache, key string, opts ...FindOption) ([]R, error) {
	return nil, nil
}
`

// p016Main renders a main-package fixture that imports the system stub and
// declares the Task read model used across the P016 cases.
func p016Main(body string) string {
	return `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

type Task struct{ Priority int }

` + body
}

// p016CacheMain renders a main-package fixture that imports the cache stub.
func p016CacheMain(body string) string {
	return fmt.Sprintf(`package main

import (
	"context"

	"test.example/stub/cache"
)

type Task struct{ Priority int }

%s`, body)
}

// runP016 builds a typed analysis context from the given sources, runs the
// P016 detector and returns its findings.
func runP016(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	defer cleanup()

	return ruletest.RunDetector(t, performance.NewP016Detector(ctx))
}

// TP: system.Limit without system.OrderBy caps an unsorted read.
func TestP016_DetectsLimitWithoutOrderBy(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", system.Limit(10))

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 1)

	if !strings.Contains(findings[0].Message, `"tasks"`) {
		t.Fatalf("finding should name the collection: %s", findings[0].Message)
	}
}

// NP: adding system.OrderBy gives the cap a stable order.
func TestP016_NoFindingWithOrderBy(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks",
		system.OrderBy("priority", system.Asc),
		system.Limit(10))

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 0)
}

// NP: system.Unlimited reads the whole collection, nothing is truncated.
func TestP016_NoFindingForUnlimited(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", system.Unlimited())

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 0)
}

// TP: a filter does not give the cap a stable order.
func TestP016_DetectsWhereAndLimitWithoutOrderBy(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks",
		system.Where("status", "active"),
		system.Limit(10))

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 1)
}

// TP: system.Exact flags a truncation at runtime but the subset is still
// arbitrary without a sort order.
func TestP016_DetectsLimitWithExact(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", system.Limit(10), system.Exact())

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 1)
}

// NP: an opts... spread leaves the option set unknown at the call site.
func TestP016_NoFindingForOptionSpread(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`func page(ctx context.Context, sys *system.System, opts ...system.FindOption) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", opts...)

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 0)
}

// NP: a generic Find from another package is never the system read.
func TestP016_NoFindingForOtherPackageFind(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/cache/cache.go": stubCachePkg,
		"page.go": p016CacheMain(`func Limit(n int) cache.FindOption { return nil }

func page(ctx context.Context, c *cache.Cache) ([]Task, error) {
	tasks, err := cache.Find[Task](ctx, c, "tasks", Limit(10))

	return tasks, err
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 0)
}

// NP: a plain Find call without a type argument is not the generic read
// shape. A result-only type parameter can never be inferred, so this shape
// cannot type-check: the syntax-only builder keeps it a parse-level fixture
// while still proving the instantiation wrapper is required.
func TestP016_NoFindingForNonGenericFind(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"page.go": `package main

func page(ctx context.Context, sys *System) ([]Task, error) {
	return system.Find(ctx, sys, "tasks")
}
`,
	})

	findings := ruletest.RunDetector(t, performance.NewP016Detector(ctx))
	ruletest.AssertRule(t, findings, "P016", 0)
}

// NP: a Find method on a local type is not the system read.
func TestP016_NoFindingForMethodFind(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": p016Main(`type Store struct{}

func (s *Store) Find(ctx context.Context, name string, opts ...system.FindOption) ([]Task, error) {
	return nil, nil
}

func page(ctx context.Context, s *Store) ([]Task, error) {
	return s.Find(ctx, "tasks", system.Limit(10))
}
`),
	})
	ruletest.AssertRule(t, findings, "P016", 0)
}

// TP: sorting the truncated result afterwards only orders the arbitrary
// subset, so the finding carries the sort-after-truncation note.
func TestP016_DetectsSortAfterTruncation(t *testing.T) {
	t.Parallel()

	findings := runP016(t, map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"page.go": `package main

import (
	"context"
	"slices"

	"test.example/stub/go-cqrs-lite/system"
)

type Task struct{ Priority int }

func page(ctx context.Context, sys *system.System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", system.Limit(10))
	if err != nil {
		return nil, err
	}

	slices.SortFunc(tasks, func(a, b Task) int { return a.Priority - b.Priority })

	return tasks, nil
}
`,
	})
	ruletest.AssertRule(t, findings, "P016", 1)

	if !strings.Contains(findings[0].Message, "sorted after truncation") {
		t.Fatalf("finding should note the post-truncation sort: %s", findings[0].Message)
	}
}

// NP: test file sources stay silent, mirrors the detector's IsTest skip
// (the typed builder cannot even load _test.go files, so this uses the
// syntax-only builder where the flag is observable).
func TestP016_NoFindingInTestFile(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"page_test.go": `package main

func page(ctx context.Context, sys *System) ([]Task, error) {
	tasks, err := system.Find[Task](ctx, sys, "tasks", system.Limit(10))

	return tasks, err
}
`,
	})

	findings := ruletest.RunDetector(t, performance.NewP016Detector(ctx))
	ruletest.AssertRule(t, findings, "P016", 0)
}
