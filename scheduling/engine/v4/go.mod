module github.com/larsartmann/go-cqrs-lite/scheduling/engine/v4

go 1.27

require (
	github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 v4.10.0
	github.com/larsartmann/go-cqrs-lite/metaengine/v4 v4.27.0
	github.com/larsartmann/go-cqrs-lite/scheduling/v4 v4.7.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.5 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-codec v0.3.4 // indirect
	github.com/larsartmann/go-cqrs-lite/claiming/v4 v4.0.2 // indirect
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0 // indirect
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6 // indirect
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2 // indirect
	github.com/larsartmann/go-error-family v0.12.0 // indirect
	github.com/larsartmann/go-sse v0.7.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	golang.org/x/sys v0.51.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
)

// Sibling replaces for not-yet-tagged workspace modules; stripped by
// scripts/tag-release.sh at cut time.
replace github.com/larsartmann/go-cqrs-lite/scheduling/v4 => ../../v4

replace github.com/larsartmann/go-cqrs-lite/metaengine/v4 => ../../../metaengine/v4

replace github.com/larsartmann/go-cqrs-lite/claiming/v4 => ../../../claiming/v4

replace github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 => ../../../metaengine/sqliteengine/v4
