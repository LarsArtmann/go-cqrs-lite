package catalog

import (
	"strings"
	"testing"
)

func TestWarnings(t *testing.T) {
	t.Parallel()

	storeless := Service{ID: "relay-svc", Name: "Relay", Version: "1.0.0"}
	reader := Service{
		ID: "reader-svc", Name: "Reader", Version: "1.0.0",
		ReadsFrom: []DataStoreID{"orders-db"},
	}
	writer := Service{
		ID: "writer-svc", Name: "Writer", Version: "1.0.0",
		WritesTo: []DataStoreID{"orders-db"},
	}

	cat := &Catalog{
		Title:    "Test",
		Version:  "1.0.0",
		Services: []Service{storeless, reader, writer},
	}

	warnings := cat.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}

	if warnings[0].Path != "services[relay-svc]" {
		t.Errorf("path = %q", warnings[0].Path)
	}

	if !strings.Contains(warnings[0].String(), "services[relay-svc]: service declares no data store") {
		t.Errorf("String() = %q", warnings[0].String())
	}

	if violations := cat.Validate(); len(violations) != 0 {
		t.Errorf("a store-less service must not violate, got %v", violations)
	}
}

func TestWarnings_NoneAndNil(t *testing.T) {
	t.Parallel()

	var nilCat *Catalog
	if warnings := nilCat.Warnings(); warnings != nil {
		t.Errorf("nil catalog: %v", warnings)
	}

	empty := &Catalog{Title: "Test", Version: "1.0.0"}
	if warnings := empty.Warnings(); len(warnings) != 0 {
		t.Errorf("no services: %v", warnings)
	}
}
