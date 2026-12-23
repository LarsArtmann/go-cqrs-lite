package correctness_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The lookup may be bound to a variable first: the ok of a two-value
// assignment, tested by a later if, is the same memory-only guard.
func TestC046_BoundOkVariableGuardsLater(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"server.go": c046ServerFile,
		"handler.go": `package main

import "net/http"

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	_, ok := s.seen[key]
	if !ok {
		s.seen[key] = struct{}{}
		w.WriteHeader(http.StatusCreated)

		return
	}

	http.Error(w, "duplicate", http.StatusConflict)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)
}

// A switch on the lookup guards exactly like an if.
func TestC046_SwitchGuardFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"server.go": c046ServerFile,
		"handler.go": `package main

import "net/http"

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	switch _, ok := s.seen[key]; ok {
	case true:
		http.Error(w, "duplicate", http.StatusConflict)
		return
	default:
		s.seen[key] = struct{}{}
	}

	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)
}

// A branch that neither returns nor refuses does not guard: the request
// goes on to the write regardless of the lookup.
func TestC046_NonGuardingLookupStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

type Server struct {
	seen       map[string]struct{}
	duplicates int
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if _, ok := s.seen[key]; ok {
		s.duplicates++
	}

	s.seen[key] = struct{}{}
	w.WriteHeader(http.StatusCreated)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

// Storing an error status for a seen key is a refusal too, even when the
// branch does not return.
func TestC046_StoredErrorStatusFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"server.go": c046ServerFile,
		"handler.go": `package main

import "net/http"

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	status := http.StatusCreated
	if _, ok := s.seen[key]; ok {
		status = http.StatusConflict
	}

	s.seen[key] = struct{}{}
	w.WriteHeader(status)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)
}

// A lookup outside a request path is out of scope even when a handler
// calls the function holding it: the handler itself never consults the set.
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

// A top-level function literal is a request path too; its finding is named
// after the variable it is bound to.
func TestC046_TopLevelHandlerLiteralFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

var seen = map[string]bool{}

var handler = func(w http.ResponseWriter, r *http.Request) {
	if seen[r.Header.Get("Idempotency-Key")] {
		return
	}

	seen[r.Header.Get("Idempotency-Key")] = true
	w.WriteHeader(http.StatusAccepted)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)

	if len(findings) == 0 {
		t.Fatal("expected one C046 finding")
	}

	if !strings.Contains(findings[0].Message, `"handler"`) {
		t.Fatalf("finding should be named after the bound variable: %s", findings[0].Message)
	}
}

// The durable claim may sit one call away: a same-package method the
// handler calls by name makes the map a cache in front of the store.
func TestC046_HelperWithDurableGuardStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"stub/go-cqrs-lite/system/system.go": stubSystemPkg,
		"handler.go": `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/system"
)

type Server struct {
	seen map[string]struct{}
	sys  *system.System
}

func (s *Server) claim(key string) bool {
	already, err := s.sys.DedupCheckAndRecord(context.Background(), key)

	return err != nil || already
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if s.claim(key) {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	if _, ok := s.seen[key]; ok {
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
