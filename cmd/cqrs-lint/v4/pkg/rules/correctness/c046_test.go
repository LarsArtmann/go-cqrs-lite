package correctness_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// stubSQLitePkg is a local stub whose import path contains the
// "go-cqrs-lite/stack/sqlite" fragment the feature profile maps to the
// persistent sqlite backend, so C046's module scope is satisfied exactly
// like a real sqlite-stack consumer's.
const stubSQLitePkg = `package sqlite

// Name mirrors the real preset's exported name constant.
const Name = "sqlite"
`

// stubSystemPkg mirrors the composition root's durable dedup surface, so a
// durable-first fixture can claim its key the way production code does.
const stubSystemPkg = `package system

import "context"

// System mirrors the real composition root type.
type System struct{}

// DedupCheckAndRecord mirrors the durable claim: true when key was recorded before.
func (s *System) DedupCheckAndRecord(ctx context.Context, key string) (bool, error) {
	return false, nil
}
`

// c046ScopeFile imports the persistent-store stub from a non-test file, so
// the module profile (and with it C046's scope) is populated.
const c046ScopeFile = `package main

import "test.example/stub/go-cqrs-lite/stack/sqlite"

var _ = sqlite.Name
`

// c046ServerFile declares the receiver type whose seen set the handler
// fixtures consult.
const c046ServerFile = `package main

// Server mirrors a consumer's HTTP API type.
type Server struct {
	seen map[string]struct{}
}
`

// c046MutexHandler is the positive shape: a receiver field seen set guarded
// by a mutex, checked before the write and recorded after it.
const c046MutexHandler = `package main

import (
	"net/http"
	"sync"
)

type Server struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.seen[key]; ok {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	s.seen[key] = struct{}{}
	w.WriteHeader(http.StatusCreated)
}
`

// c046Scoped adds the persistent-store stub and the file importing it to a
// fixture's sources: the module then has a persistent store.
func c046Scoped(sources map[string]string) map[string]string {
	scoped := map[string]string{
		"stub/go-cqrs-lite/stack/sqlite/sqlite.go": stubSQLitePkg,
		"scope.go":                                 c046ScopeFile,
	}
	maps.Copy(scoped, sources)

	return scoped
}

// runC046 builds a typed context from sources and runs the C046 detector.
func runC046(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	defer cleanup()

	return ruletest.RunDetector(t, correctness.NewC046Detector(ctx))
}

func TestC046_ReceiverFieldLookupFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{"handler.go": c046MutexHandler}))
	ruletest.AssertRule(t, findings, "C046", 1)

	if len(findings) == 0 {
		t.Fatal("expected one C046 finding")
	}

	want := `"handleCreate" guards with an in-memory seen-keys set (s.seen)`
	if !strings.Contains(findings[0].Message, want) {
		t.Fatalf("finding should name the path and the set: %s", findings[0].Message)
	}

	if findings[0].Severity != finding.SeverityWarning || findings[0].Confidence != finding.ConfidenceMedium {
		t.Fatalf("C046 must be warning/medium, got %s/%v", findings[0].Severity, findings[0].Confidence)
	}

	if !strings.Contains(findings[0].Suggestion, "DedupCheckAndRecord") {
		t.Fatalf("suggestion should name the durable claim: %s", findings[0].Suggestion)
	}
}

func TestC046_PackageLevelBoolSetFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

var seen = map[string]bool{}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if seen[key] {
		return
	}

	seen[key] = true
	w.WriteHeader(http.StatusNoContent)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)

	if len(findings) == 0 {
		t.Fatal("expected one C046 finding")
	}

	if !strings.Contains(findings[0].Message, `"handleDelete"`) || !strings.Contains(findings[0].Message, "(seen)") {
		t.Fatalf("finding should name the path and the package-level set: %s", findings[0].Message)
	}
}

func TestC046_DurableFirstShapeStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"handler.go": `package main

import (
	"net/http"
	"sync"

	"test.example/stub/go-cqrs-lite/system"
)

type Server struct {
	mu   sync.Mutex
	seen map[string]struct{}
	sys  *system.System
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	already, err := s.sys.DedupCheckAndRecord(r.Context(), key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.seen[key]; ok || already {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	s.seen[key] = struct{}{}
	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

func TestC046_RateLimiterSetsStaySilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

// Limiter throttles requests per key; its sets are rate limiters, not
// replay guards.
type Limiter struct {
	rateLimiter map[string]struct{}
	seenLimit   map[string]bool
}

func (l *Limiter) allowStruct(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if _, ok := l.rateLimiter[key]; ok {
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}

	l.rateLimiter[key] = struct{}{}
}

func (l *Limiter) allowBool(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if l.seenLimit[key] {
		return
	}

	l.seenLimit[key] = true
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

func TestC046_OtherValueTypeStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import (
	"net/http"
	"time"
)

type Server struct {
	seenAt map[string]time.Time
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if _, ok := s.seenAt[key]; ok {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	s.seenAt[key] = time.Now()
	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

func TestC046_NonRequestFunctionStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"server.go": c046ServerFile,
		"handler.go": `package main

import "net/http"

func (s *Server) remember(key string) bool {
	if _, ok := s.seen[key]; ok {
		return true
	}

	s.seen[key] = struct{}{}

	return false
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if s.remember(key) {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

func TestC046_ModuleWithoutPersistentStoreStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, map[string]string{"handler.go": c046MutexHandler})
	ruletest.AssertRule(t, findings, "C046", 0)
}

func TestC046_WriteOnlyUseStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"server.go": c046ServerFile,
		"handler.go": `package main

import "net/http"

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	s.seen[key] = struct{}{}
	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

// NP: test file sources stay silent, mirrors the detector's IsTest skip.
// The typed builder cannot load _test.go files, so this uses the syntax-only
// builder, where the flag is observable; the identical handler in a
// non-test file fires once there (the control), so the skip is what keeps
// the test-file variant at zero.
func TestC046_TestFileSourceStaysSilent(t *testing.T) {
	t.Parallel()

	// Control: the identical sources with the handler in a non-test file
	// fire once, so the zero below is the test-file skip's doing.
	control := analyzer.BuildContextFromSource(t, map[string]string{
		"scope.go":   c046ScopeFile,
		"handler.go": c046MutexHandler,
	})
	ruletest.AssertRule(t, ruletest.RunDetector(t, correctness.NewC046Detector(control)), "C046", 1)

	skipped := analyzer.BuildContextFromSource(t, map[string]string{
		"scope.go":        c046ScopeFile,
		"handler_test.go": c046MutexHandler,
	})
	ruletest.AssertRule(t, ruletest.RunDetector(t, correctness.NewC046Detector(skipped)), "C046", 0)
}
