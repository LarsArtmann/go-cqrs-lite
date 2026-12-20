module github.com/larsartmann/go-cqrs-lite/cmd/cqrs-bench/v4

go 1.27

require (
	github.com/larsartmann/cmdguard/v5 v5.1.0
	github.com/larsartmann/go-atomic-write v0.7.0
	github.com/larsartmann/go-codec v0.3.4
	github.com/larsartmann/go-cqrs-lite/benchkit/v4 v4.7.0
	github.com/larsartmann/go-cqrs-lite/metaengine/v4 v4.27.0
	github.com/larsartmann/go-cqrs-lite/stack/bbolt/v4 v4.2.3
	github.com/larsartmann/go-cqrs-lite/stack/duckdb/v4 v4.2.3
	github.com/larsartmann/go-cqrs-lite/stack/memory/v4 v4.4.3
	github.com/larsartmann/go-cqrs-lite/stack/mysql/v4 v4.2.3
	github.com/larsartmann/go-cqrs-lite/stack/pebble/v4 v4.4.3
	github.com/larsartmann/go-cqrs-lite/stack/postgres/v4 v4.4.3
	github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4 v4.3.5
	github.com/larsartmann/go-cqrs-lite/stack/turso/v4 v4.4.3
	github.com/larsartmann/go-cqrs-lite/stack/v4 v4.5.2
	github.com/larsartmann/go-cqrs-lite/system/v4 v4.20.0
	github.com/larsartmann/go-output v0.38.7
	github.com/larsartmann/go-output/delimited v0.38.7
	github.com/larsartmann/go-output/markdown v0.38.7
	github.com/larsartmann/go-output/table v0.38.7
	github.com/mattn/go-sqlite3 v1.14.55
)

require (
	charm.land/fang/v2 v2.0.1 // indirect
	charm.land/lipgloss/v2 v2.1.0 // indirect
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/DataDog/zstd v1.5.7 // indirect
	github.com/ThreeDotsLabs/watermill v1.5.3 // indirect
	github.com/a-h/templ v0.3.1118 // indirect
	github.com/apache/arrow-go/v18 v18.8.0 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/charmbracelet/colorprofile v0.4.3 // indirect
	github.com/charmbracelet/ultraviolet v0.0.0-20261023060817-a45b7c86333f // indirect
	github.com/charmbracelet/x/ansi v0.11.9 // indirect
	github.com/charmbracelet/x/exp/charmtone v0.1.1 // indirect
	github.com/charmbracelet/x/term v0.2.2 // indirect
	github.com/charmbracelet/x/termios v0.1.1 // indirect
	github.com/charmbracelet/x/windows v0.2.2 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/cockroachdb/errors v1.14.0 // indirect
	github.com/cockroachdb/fifo v0.0.0-20240816210425-c5d0cb0b6fc0 // indirect
	github.com/cockroachdb/logtags v0.0.0-20241215232642-bb51bb14a506 // indirect
	github.com/cockroachdb/pebble v1.1.5 // indirect
	github.com/cockroachdb/redact v1.1.8 // indirect
	github.com/cockroachdb/tokenbucket v0.0.0-20250429170803-42689b6311bb // indirect
	github.com/duckdb/duckdb-go-bindings v0.20001.0 // indirect
	github.com/duckdb/duckdb-go/v2 v2.20001.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/getsentry/sentry-go v0.50.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.5 // indirect
	github.com/go-faster/errors v0.8.0 // indirect
	github.com/go-faster/jx v1.2.0 // indirect
	github.com/go-faster/yaml v0.4.6 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/gofrs/flock v0.13.1 // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/flatbuffers v25.12.19+incompatible // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.13.0 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/klauspost/compress v1.20.3 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/knadh/koanf/maps v0.1.3 // indirect
	github.com/knadh/koanf/parsers/json v1.0.1 // indirect
	github.com/knadh/koanf/parsers/toml v0.1.0 // indirect
	github.com/knadh/koanf/parsers/yaml v1.1.1 // indirect
	github.com/knadh/koanf/providers/env v1.1.0 // indirect
	github.com/knadh/koanf/providers/file v1.2.1 // indirect
	github.com/knadh/koanf/v2 v2.4.1 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-cqrs-lite/claiming/v4 v4.0.2 // indirect
	github.com/larsartmann/go-cqrs-lite/command/v4 v4.14.2 // indirect
	github.com/larsartmann/go-cqrs-lite/commandlifecycle/projections/v4 v4.2.3 // indirect
	github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4 v4.3.2 // indirect
	github.com/larsartmann/go-cqrs-lite/decider/v4 v4.8.1 // indirect
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0 // indirect
	github.com/larsartmann/go-cqrs-lite/dispatcher/v4 v4.5.2 // indirect
	github.com/larsartmann/go-cqrs-lite/event/v4 v4.15.3 // indirect
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6 // indirect
	github.com/larsartmann/go-cqrs-lite/kv/v4 v4.4.1 // indirect
	github.com/larsartmann/go-cqrs-lite/listing/v4 v4.4.4 // indirect
	github.com/larsartmann/go-cqrs-lite/metadata/v4 v4.7.3 // indirect
	github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4 v4.6.3 // indirect
	github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 v4.10.0 // indirect
	github.com/larsartmann/go-cqrs-lite/otel/v4 v4.5.5 // indirect
	github.com/larsartmann/go-cqrs-lite/projection/v4 v4.4.2 // indirect
	github.com/larsartmann/go-cqrs-lite/projectionhost/v4 v4.7.2 // indirect
	github.com/larsartmann/go-cqrs-lite/query/v4 v4.11.0 // indirect
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2 // indirect
	github.com/larsartmann/go-cqrs-lite/scheduling/v4 v4.7.0 // indirect
	github.com/larsartmann/go-cqrs-lite/schema/v4 v4.7.2 // indirect
	github.com/larsartmann/go-cqrs-lite/snapshot/v4 v4.7.0 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/bbolt/v4 v4.2.3 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/memory/v4 v4.6.2 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/pebble/v4 v4.4.4 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/turso/v4 v4.3.6 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/v4 v4.11.2 // indirect
	github.com/larsartmann/go-cqrs-lite/watermill/v4 v4.7.0 // indirect
	github.com/larsartmann/go-error-family v0.12.0 // indirect
	github.com/larsartmann/go-flightrecorder v0.2.2 // indirect
	github.com/larsartmann/go-ndjson v0.0.1 // indirect
	github.com/larsartmann/go-output/d2 v0.38.7 // indirect
	github.com/larsartmann/go-output/daghtml v0.38.7 // indirect
	github.com/larsartmann/go-output/escape v0.38.7 // indirect
	github.com/larsartmann/go-output/graph v0.38.7 // indirect
	github.com/larsartmann/go-output/markup v0.38.7 // indirect
	github.com/larsartmann/go-output/plantuml v0.38.7 // indirect
	github.com/larsartmann/go-output/serialization v0.38.7 // indirect
	github.com/larsartmann/go-output/tree v0.38.7 // indirect
	github.com/larsartmann/go-sqlitestore v0.1.2 // indirect
	github.com/larsartmann/go-sse v0.7.0 // indirect
	github.com/larsartmann/samber-do-auditlog v0.12.3 // indirect
	github.com/lithammer/shortuuid/v3 v3.0.7 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/maypok86/otter/v2 v2.4.0 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/muesli/mango v0.2.0 // indirect
	github.com/muesli/mango-cobra v1.3.0 // indirect
	github.com/muesli/mango-pflag v0.2.0 // indirect
	github.com/muesli/roff v0.1.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/oklog/ulid v1.3.1 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/pelletier/go-toml v1.9.5 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/pierrec/lz4/v4 v4.1.33 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.74.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/samber/do/v2 v2.1.0 // indirect
	github.com/samber/go-type-to-string v1.8.0 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/sony/gobreaker v1.0.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/testcontainers/testcontainers-go/modules/mysql v0.45.0 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	github.com/tursodatabase/turso-go-platform-libs v0.8.4 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/xo/terminfo v1.3.1 // indirect
	github.com/zeebo/xxh3 v1.1.0 // indirect
	go.duckdb.org/libduckdb/darwin-amd64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/darwin-arm64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/linux-amd64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/linux-arm64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/windows-amd64 v0.20001.0 // indirect
	go.etcd.io/bbolt v1.5.1 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/exp v0.0.0-20261113113407-e3970619a1a4 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	turso.tech/database/tursogo v0.8.4 // indirect
)

// Sibling replace for the unreleased benchkit usage fields
// (Result.CPUShare, SysShare and PeakRSSBytes); stripped by tag-release.sh at
// cut time (benchkit+cmd/cqrs-bench co-release).
replace github.com/larsartmann/go-cqrs-lite/benchkit/v4 => ../../../benchkit/v4
