package docserver

import (
	"net/http/httptest"
	"os"
	"testing"
)

func TestZZDump(t *testing.T) {
	srv := catalogTestServer(t)
	rec := httptest.NewRecorder()
	srv.serveEventCatalog(rec, newTestRequest("/docs/eventcatalog"))
	if err := os.WriteFile("testdata/eventcatalog_overview.golden.html", rec.Body.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
