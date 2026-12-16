module github.com/larsartmann/go-cqrs-lite/kv/v4

go 1.27

require (
	github.com/larsartmann/go-codec v0.3.4
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2
	github.com/larsartmann/go-error-family v0.12.0
	github.com/maypok86/otter/v2 v2.4.0
	pgregory.net/rapid v1.3.0
)

require (
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.5 // indirect
	github.com/gkampitakis/go-snaps v0.5.26 // indirect
	github.com/onsi/gomega v1.45.0 // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

// Sibling replace for unpublished record symbols (DeferClose, ADR-0144);
// stripped by scripts/tag-release.sh at cut time.
replace github.com/larsartmann/go-cqrs-lite/record/v4 => ../../record/v4
