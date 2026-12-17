module github.com/larsartmann/go-cqrs-lite/metaengine/mysqlengine/v4

go 1.27

require (
	github.com/go-sql-driver/mysql v1.11.0
	github.com/larsartmann/go-cqrs-lite/claiming/v4 v4.0.2
	github.com/larsartmann/go-cqrs-lite/metaengine/v4 v4.27.0
	github.com/onsi/gomega v1.45.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.5 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/klauspost/compress v1.20.3 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-codec v0.3.4 // indirect
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0 // indirect
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6 // indirect
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2 // indirect
	github.com/larsartmann/go-error-family v0.12.0 // indirect
	github.com/larsartmann/go-sse v0.7.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

// Unpublished sibling symbols (ErrPlannedColumnTypeMismatch, PlannedColumnType*) —
// stripped by scripts/tag-release.sh when metaengine is tagged.
replace github.com/larsartmann/go-cqrs-lite/metaengine/v4 => ../../v4

replace github.com/larsartmann/go-cqrs-lite/claiming/v4 => ../../../claiming/v4
