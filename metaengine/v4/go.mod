module github.com/larsartmann/go-cqrs-lite/metaengine/v4

go 1.27

require (
	github.com/dustin/go-humanize v1.1.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/larsartmann/go-codec v0.3.4
	github.com/larsartmann/go-cqrs-lite/claiming/v4 v4.0.2
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6
	github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 v4.10.0
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2
	github.com/larsartmann/go-error-family v0.12.0
	github.com/larsartmann/go-sse v0.7.0
	github.com/larsartmann/go-sse/ssetest v0.5.0
	github.com/onsi/ginkgo/v2 v2.35.0
	github.com/onsi/gomega v1.44.0
	go.uber.org/goleak v1.3.0
	modernc.org/sqlite v1.64.0
	pgregory.net/rapid v1.3.0
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/go-snaps v0.5.26 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261105003125-4bf881d7fb0b // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-sse/sseparse v0.2.1 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/larsartmann/go-cqrs-lite/claiming/v4 => ../../claiming/v4

replace github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 => ../sqliteengine/v4
