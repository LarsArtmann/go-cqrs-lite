module github.com/larsartmann/go-cqrs-lite/decider/v4

go 1.27

// Dev-time sibling replace: keeps GOWORK=off dev builds resolving the
// working-tree snapshot module instead of the latest tag
// (Snapshot.StateShape shipped in snapshot/v4.7.0). tag-release.sh strips
// local replaces at tag time.
replace github.com/larsartmann/go-cqrs-lite/snapshot/v4 => ../../snapshot/v4

require (
	github.com/larsartmann/go-codec v0.3.4
	github.com/larsartmann/go-cqrs-lite/event/v4 v4.15.3
	github.com/larsartmann/go-cqrs-lite/event/v4/eventtest v0.4.0
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6
	github.com/larsartmann/go-cqrs-lite/otel/v4 v4.5.5
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2
	github.com/larsartmann/go-cqrs-lite/snapshot/v4 v4.7.0
	github.com/larsartmann/go-cqrs-lite/storage/memory/v4 v4.6.2
	github.com/larsartmann/go-error-family v0.12.0
	github.com/larsartmann/go-flightrecorder v0.2.2
	github.com/maypok86/otter/v2 v2.4.0
	github.com/onsi/ginkgo/v2 v2.34.0
	github.com/onsi/gomega v1.44.0
	go.uber.org/goleak v1.3.0
	golang.org/x/sync v0.25.0
	pgregory.net/rapid v1.3.0
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.4 // indirect
	github.com/gkampitakis/go-snaps v0.5.25 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/gofrs/flock v0.13.1 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261105003125-4bf881d7fb0b // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/larsartmann/go-atomic-write v0.7.0 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-cqrs-lite/command/v4 v4.14.2 // indirect
	github.com/larsartmann/go-cqrs-lite/dispatcher/v4 v4.5.2 // indirect
	github.com/larsartmann/go-cqrs-lite/metadata/v4 v4.7.3 // indirect
	github.com/larsartmann/go-cqrs-lite/query/v4 v4.11.0 // indirect
	github.com/maruel/natural v1.3.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/sergi/go-diff v1.4.0 // indirect
	github.com/tidwall/gjson v1.20.0 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.2.2 // indirect
	github.com/tidwall/sjson v1.2.6 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.52.1-0.20261106145633-d407941a339a // indirect
)
