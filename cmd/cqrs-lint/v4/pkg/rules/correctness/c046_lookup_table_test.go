package correctness_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// A set the module only reads is a lookup table, not a guard: an allow-list
// of page paths is initialized once and never written, so its lookup never
// selects between admitting and recording a key.
func TestC046_ReadOnlyLookupTableStaysSilent(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import (
	"net/http"
	"net/url"
)

// mutationPages is a static allow-list of page paths: initialized here and
// never written anywhere.
var mutationPages = map[string]bool{
	"/overview": true,
	"/history":  true,
}

func refererPageOr(r *http.Request, fallback string) string {
	referer, err := url.Parse(r.Referer())
	if err != nil || referer.Host != r.Host || !mutationPages[referer.Path] {
		return fallback
	}

	return referer.Path
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 0)
}

// The positive control: the same lookup shape, but another function of the
// module records the key it admits, so the set is a seen-keys guard.
func TestC046_WrittenElsewhereFiresOnce(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

var theSet = map[string]bool{}

func refererPageOr(r *http.Request, fallback string) string {
	if !theSet[r.Referer()] {
		return fallback
	}

	return r.Referer()
}

func trackVisit(key string) {
	theSet[key] = true
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)
}

// A set written only through delete is still a guard: removing an admitted
// key is the module recording state, not reading it.
func TestC046_DeleteOnlyWriteIsStillAGuard(t *testing.T) {
	t.Parallel()

	findings := runC046(t, c046Scoped(map[string]string{
		"handler.go": `package main

import "net/http"

type Server struct {
	theSet map[string]bool
}

func (s *Server) handleDrop(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")

	if s.theSet[key] {
		http.Error(w, "duplicate", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) forget(key string) {
	delete(s.theSet, key)
}
`,
	}))
	ruletest.AssertRule(t, findings, "C046", 1)
}
