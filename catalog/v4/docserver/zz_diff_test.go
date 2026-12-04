package docserver

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestZZDiff(t *testing.T) {
	srv := catalogTestServer(t)
	rec := httptest.NewRecorder()
	srv.serveEventCatalog(rec, newTestRequest("/docs/eventcatalog"))
	page := rec.Body.String()
	start := strings.Index(page, groupingNoteHTML)
	end := strings.Index(page[start:], "</p>")
	flat := normalizeNonce(page[:start] + page[start+end+len("</p>"):])
	gb, _ := os.ReadFile("testdata/eventcatalog_overview.golden.html")
	golden := []byte(normalizeNonce(string(gb)))
	for i := 0; i < min(len(flat), len(golden)); i++ {
		if flat[i] != golden[i] {
			t.Fatalf("first diff at %d: new=%q golden=%q\nctx new=%q\ngolden=%q", i, flat[i:i+80], golden[i:i+80], flat[max(0, i-120):i+120], string(golden[max(0, i-120):i+120]))
		}
	}
	t.Fatalf("len new=%d golden=%d tail new=%q tail golden=%q", len(flat), len(golden), flat[min(len(flat), len(golden)):], string(golden[min(len(flat), len(golden)):]))
}
