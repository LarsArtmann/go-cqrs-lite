package otelobserver_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
	cqrsprom "github.com/larsartmann/go-cqrs-lite/prometheus/v4"

	"github.com/larsartmann/go-cqrs-lite/metaengine/otelobserver/v4"
)

// scrapeMetrics GETs the provider's /metrics handler once and returns the
// body (the prometheus/v4 exporter_test scrape pattern).
func scrapeMetrics(t *testing.T, provider *cqrsprom.Provider) string {
	t.Helper()

	ts := httptest.NewServer(provider.Handler())
	defer ts.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read /metrics body: %v", err)
	}

	return string(body)
}

// assertScrapedHistograms checks the scraped body for both histogram bucket
// families and their label values. The exporter appends the declared unit
// ("ms") to the instrument name, hence the _milliseconds suffix.
func assertScrapedHistograms(t *testing.T, body string) {
	t.Helper()

	for _, series := range []string{
		"cqrs_metaengine_fold_milliseconds_bucket",
		"cqrs_metaengine_execute_milliseconds_bucket",
		`outcome="ok"`,
		`collection="items"`,
	} {
		if !strings.Contains(body, series) {
			t.Fatalf("/metrics missing %q; body:\n%s", series, body)
		}
	}
}

// The consumer smoke from issue #205: prometheus.Setup with NewCQRSViews,
// Attach over a real store, one fold and one Execute through the public
// API — the scrape exposes both histogram bucket families.
func TestObserver_PrometheusScrapeExposesFoldAndExecuteHistograms(t *testing.T) {
	t.Parallel()

	provider, err := cqrsprom.Setup(cqrsprom.WithViews(cqrsotel.NewCQRSViews()...))
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	defer func() { _ = provider.Shutdown(context.Background()) }()

	store, _, _ := observerTestStore(t)

	if _, err := otelobserver.Attach(store, provider.AsMeterProvider().Meter("cqrs")); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	if err := store.Apply(ctx, "itemCreated", itemCreated{ID: "i1", Name: "n1"}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Execute(findItem{ID: "i1"}); err != nil {
		t.Fatal(err)
	}

	assertScrapedHistograms(t, scrapeMetrics(t, provider))
}
