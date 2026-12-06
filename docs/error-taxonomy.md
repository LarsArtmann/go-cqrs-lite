# Error Taxonomy

> The go-cqrs-lite library uses [go-error-family](https://github.com/LarsArtmann/go-error-family) v0.12.0 for structured, classified error handling.

## The 6 Error Families

Every error produced by the library belongs to exactly one family. This enables consumers to make **programmable decisions** — retry, reject, escalate — without string matching or type assertions.

| Family             | Semantic                                    | Retryable?            | Example                                      |
| ------------------ | ------------------------------------------- | --------------------- | -------------------------------------------- |
| **Rejection**      | Business rule violation or invalid input    | No                    | `email is required`, `handler not found`     |
| **Conflict**       | Optimistic concurrency or state collision   | No (consumer decides) | `version conflict`, `user already exists`    |
| **Transient**      | Temporary failure likely to resolve         | Yes                   | `connection reset`, `timeout`                |
| **Infrastructure** | System-level failure requiring intervention | Maybe                 | `dispatcher closed`, `database unavailable`  |
| **Orchestration**  | Internal coordination failure (a bug)       | No                    | `projection worker setup`, `lifecycle error` |
| **Corruption**     | Data integrity violation                    | No                    | `type assertion failed`, `checksum mismatch` |

## Usage from Consumer Code

### Creating Classified Errors

```go
import errorfamily "github.com/larsartmann/go-error-family"

// Business rule violation — consumer's input is invalid
err := errorfamily.NewRejection("order.create.negative_total", "total must be positive")

// Optimistic concurrency — another write beat us
err := errorfamily.NewConflict("order.version_conflict", "order was modified by another request")

// Transient — network blip, safe to retry
err := errorfamily.NewTransient("order.publish.timeout", "failed to publish event within deadline")
```

### Classifying Errors

```go
family := errorfamily.Classify(err)
switch family {
case errorfamily.Rejection:
    // Return 400 to the client
case errorfamily.Conflict:
    // Return 409, maybe ask user to refresh
case errorfamily.Transient:
    // Retry with backoff
case errorfamily.Infrastructure:
    // Alert on-call, return 500
case errorfamily.Orchestration:
    // Internal bug — log diagnostic context, return 500
case errorfamily.Corruption:
    // Page on-call, investigate data integrity
}

// Or use the boolean helper
if errorfamily.IsRetryable(err) {
    // Exponential backoff and retry
}
```

### Wrapping Errors

```go
// Preserve classification through fmt.Errorf wrapping
err := fmt.Errorf("save order %s: %w", orderID, errorfamily.NewConflict("order.version_conflict", "version mismatch"))

// Classification still works
errorfamily.Classify(err) // => Conflict
```

## Error Families by Module

> Every module table below is GENERATED: `scripts/generate-error-taxonomy.sh`
> regenerates the region from erraudit's errorflow export (`erraudit errorflow
> ./...` per module — its codes array sees inline New/Newf/Wrap/Wrapf mints a
> plain regex cannot), and `scripts/check-error-taxonomy.sh` (CI + `nix run
> .#verify`) diffs the document against the modules' `errorfamily.*` call sites
> in both directions — a code missing here, a stale entry, or a wrong family
> label fails the build. Extend both by adding modules to `GATED_MODULES` in
> the gate script (the generator shares the table).

<!-- generate-error-taxonomy:begin (scripts/generate-error-taxonomy.sh writes this region — edit outside the markers) -->

### middleware/v4

| Error                 | Family         | Code                                               |
| --------------------- | -------------- | -------------------------------------------------- |
| -                     | Infrastructure | `deadletter.clear`                                 |
| -                     | Transient      | `deadletter.count`                                 |
| -                     | Infrastructure | `deadletter.create_table`                          |
| -                     | Infrastructure | `deadletter.migrate`                               |
| -                     | Transient      | `deadletter.query`                                 |
| -                     | Transient      | `deadletter.rows_err`                              |
| -                     | Corruption     | `deadletter.scan`                                  |
| -                     | Rejection      | `middleware.cb_invalid_failure_threshold`          |
| -                     | Rejection      | `middleware.cb_invalid_success_threshold`          |
| -                     | Rejection      | `middleware.cb_invalid_timeout`                    |
| ErrCircuitBreakerOpen | Infrastructure | `middleware.circuit_breaker_open`                  |
| -                     | Transient      | `middleware.circuit_open`                          |
| ErrUnexpectedTimeType | Corruption     | `middleware.deadletter.unexpected_time_type`       |
| -                     | Corruption     | `middleware.deadletter_sql.parse_time`             |
| -                     | Corruption     | `middleware.deadletter_sql.unexpected_string_type` |
| -                     | Corruption     | `middleware.deadletter_sql.unexpected_time_type`   |
| -                     | Rejection      | `middleware.invalid_initial_delay`                 |
| -                     | Rejection      | `middleware.invalid_max_attempts`                  |
| -                     | Rejection      | `middleware.invalid_multiplier`                    |
| ErrMeterRequired      | Rejection      | `middleware.meter_required`                        |
| -                     | Infrastructure | `middleware.otel_recorder_init`                    |
| -                     | Corruption     | `middleware.panic_detail`                          |
| ErrPanicRecovered     | Corruption     | `middleware.panic_recovered`                       |
| -                     | Corruption     | `middleware.recovery`                              |
| ErrRetryCanceled      | Infrastructure | `middleware.retry_canceled`                        |
| ErrRetryExhausted     | Infrastructure | `middleware.retry_exhausted`                       |
| ErrValidationFailed   | Rejection      | `middleware.validation_failed`                     |

- Unreferenced named errors (dead-sentinel candidates): `ErrMeterRequired`
- 20 of 27 codes are inline mints (no named sentinel)

### graph/v4

| Error                        | Family         | Code                                  |
| ---------------------------- | -------------- | ------------------------------------- |
| -                            | Rejection      | `graph.edge_from`                     |
| -                            | Rejection      | `graph.edge_to`                       |
| errEmptyEdgeType             | Rejection      | `graph.edgeref.type_required`         |
| errEmptyKeyProp              | Rejection      | `graph.noderef.key_prop_required`     |
| errEmptyLabel                | Rejection      | `graph.noderef.label_required`        |
| -                            | Infrastructure | `graph.projection.close`              |
| errNilDriver                 | Rejection      | `graph.projection.driver_required`    |
| errNilHandler                | Rejection      | `graph.projection.handler_required`   |
| errNoName                    | Rejection      | `graph.projection.name_required`      |
| ErrPathNotFound              | Rejection      | `graph.read.path_not_found`           |
| errSchemaDuplicateEdgeType   | Rejection      | `graph.schema.duplicate_edge_type`    |
| errSchemaDuplicateNodeLabel  | Rejection      | `graph.schema.duplicate_node_label`   |
| errSchemaDuplicateProp       | Rejection      | `graph.schema.duplicate_prop`         |
| errSchemaEmptyEdgeType       | Rejection      | `graph.schema.edge_type_required`     |
| errSchemaEmptyFromLabel      | Rejection      | `graph.schema.from_label_required`    |
| errSchemaEmptyIndexName      | Rejection      | `graph.schema.index_name_required`    |
| errSchemaKeyPropInProperties | Rejection      | `graph.schema.key_prop_in_properties` |
| errSchemaEmptyKeyProp        | Rejection      | `graph.schema.key_prop_required`      |
| errSchemaEmptyLabel          | Rejection      | `graph.schema.label_required`         |
| errSchemaNoNodeTypes         | Rejection      | `graph.schema.no_node_types`          |
| errSchemaEmptyPropName       | Rejection      | `graph.schema.prop_name_required`     |
| errSchemaEmptyToLabel        | Rejection      | `graph.schema.to_label_required`      |
| errSchemaUnknownFromLabel    | Rejection      | `graph.schema.unknown_from_label`     |
| errSchemaUnknownIndexLabel   | Rejection      | `graph.schema.unknown_index_label`    |
| errSchemaUnknownIndexProp    | Rejection      | `graph.schema.unknown_index_prop`     |
| errSchemaUnknownToLabel      | Rejection      | `graph.schema.unknown_to_label`       |
| -                            | Rejection      | `graph.shortest_path_from`            |
| -                            | Rejection      | `graph.shortest_path_to`              |
| errSinkEdgeEndpointMismatch  | Rejection      | `graph.sink.edge_endpoint_mismatch`   |
| errSinkUnknownEdgeType       | Rejection      | `graph.sink.unknown_edge_type`        |
| errSinkUnknownNodeLabel      | Rejection      | `graph.sink.unknown_node_label`       |
| errSinkUnknownProp           | Rejection      | `graph.sink.unknown_prop`             |
| errSinkWrongKeyProp          | Rejection      | `graph.sink.wrong_key_prop`           |

- Unreferenced named errors (dead-sentinel candidates): `ErrPathNotFound`, `errEmptyEdgeType`, `errEmptyKeyProp`, `errEmptyLabel`, `errNilDriver`, `errNilHandler`, `errNoName`, `errSchemaNoNodeTypes`
- 5 of 33 codes are inline mints (no named sentinel)

### storage/v4/relational

| Error                        | Family     | Code                                      |
| ---------------------------- | ---------- | ----------------------------------------- |
| -                            | Rejection  | `relational.conditions`                   |
| -                            | Transient  | `relational.count`                        |
| -                            | Transient  | `relational.migrate`                      |
| errRelationalNilDB           | Rejection  | `relational.nil_db`                       |
| errRelationalNilDialect      | Rejection  | `relational.nil_dialect`                  |
| errRelationalNilHandler      | Rejection  | `relational.nil_handler`                  |
| errRelationalNoName          | Rejection  | `relational.no_name`                      |
| -                            | Transient  | `relational.projection_begin_tx`          |
| -                            | Transient  | `relational.projection_commit`            |
| -                            | Transient  | `relational.projection_reset`             |
| -                            | Transient  | `relational.query`                        |
| -                            | Rejection  | `relational.query_no_columns`             |
| -                            | Transient  | `relational.rows_err`                     |
| -                            | Corruption | `relational.scan_row`                     |
| errSchemaColumnNoName        | Rejection  | `relational.schema.column_name_required`  |
| errSchemaColumnNoType        | Rejection  | `relational.schema.column_type_required`  |
| errSchemaTableNoColumns      | Rejection  | `relational.schema.columns_required`      |
| errSchemaDuplicateColumn     | Rejection  | `relational.schema.duplicate_column`      |
| errSchemaDuplicateTable      | Rejection  | `relational.schema.duplicate_table`       |
| errSchemaIndexNoName         | Rejection  | `relational.schema.index_no_name`         |
| errSchemaNoTables            | Rejection  | `relational.schema.no_tables`             |
| errSchemaTableNoName         | Rejection  | `relational.schema.table_name_required`   |
| errSchemaUniqueNoName        | Rejection  | `relational.schema.unique_no_name`        |
| errSchemaUnknownIndexColumn  | Rejection  | `relational.schema.unknown_index_column`  |
| errSchemaUnknownPKColumn     | Rejection  | `relational.schema.unknown_pk_column`     |
| errSchemaUnknownUniqueColumn | Rejection  | `relational.schema.unknown_unique_column` |
| -                            | Rejection  | `relational.schema_column_no_name`        |
| -                            | Rejection  | `relational.schema_column_no_type`        |
| -                            | Rejection  | `relational.schema_duplicate_column`      |
| -                            | Rejection  | `relational.schema_duplicate_table`       |
| -                            | Rejection  | `relational.schema_index_no_name`         |
| -                            | Rejection  | `relational.schema_table`                 |
| -                            | Rejection  | `relational.schema_unique_no_name`        |
| -                            | Rejection  | `relational.schema_unknown_index_col`     |
| -                            | Rejection  | `relational.schema_unknown_pk`            |
| -                            | Rejection  | `relational.schema_unknown_unique_col`    |
| errSinkCounterInKey          | Rejection  | `relational.sink.counter_in_key`          |
| errSinkEmptyRow              | Rejection  | `relational.sink.empty_row`               |
| errSinkKeyMissingPK          | Rejection  | `relational.sink.key_missing_pk`          |
| errSinkNoRows                | Rejection  | `relational.sink.no_rows`                 |
| errSinkUnknownColumn         | Rejection  | `relational.sink.unknown_column`          |
| errSinkUnknownTable          | Rejection  | `relational.sink.unknown_table`           |
| -                            | Rejection  | `relational.sink_counter_in_key`          |
| -                            | Transient  | `relational.sink_delete`                  |
| -                            | Transient  | `relational.sink_ensure`                  |
| -                            | Transient  | `relational.sink_increment`               |
| -                            | Rejection  | `relational.sink_key_missing_pk`          |
| -                            | Rejection  | `relational.sink_no_rows`                 |
| -                            | Corruption | `relational.sink_query`                   |
| -                            | Rejection  | `relational.sink_unknown_column`          |
| -                            | Rejection  | `relational.sink_unknown_table`           |
| -                            | Transient  | `relational.sink_update`                  |
| -                            | Transient  | `relational.sink_upsert`                  |
| -                            | Transient  | `relational.sink_upsert_cols`             |
| -                            | Transient  | `relational.sink_upsert_expr`             |
| -                            | Rejection  | `relational.unknown_column`               |
| -                            | Rejection  | `relational.unknown_table`                |
| -                            | Rejection  | `relational.unsupported_operator`         |

- Unreferenced named errors (dead-sentinel candidates): `errRelationalNilDB`, `errRelationalNilDialect`, `errRelationalNilHandler`, `errRelationalNoName`, `errSchemaNoTables`, `errSchemaTableNoColumns`, `errSchemaTableNoName`, `errSinkEmptyRow`
- 36 of 58 codes are inline mints (no named sentinel)

### projectionhost/v4

| Error              | Family         | Code                                        |
| ------------------ | -------------- | ------------------------------------------- |
| -                  | Rejection      | `projectionhost.already_started`            |
| -                  | Infrastructure | `projectionhost.check_projection_staleness` |
| -                  | Transient      | `projectionhost.check_projection_staleness` |
| -                  | Infrastructure | `projectionhost.check_staleness`            |
| -                  | Transient      | `projectionhost.check_staleness`            |
| -                  | Rejection      | `projectionhost.checkpoint_store_required`  |
| -                  | Corruption     | `projectionhost.dlq_corrupt_event_id`       |
| -                  | Corruption     | `projectionhost.dlq_corrupt_failed_at`      |
| -                  | Infrastructure | `projectionhost.dlq_count`                  |
| -                  | Infrastructure | `projectionhost.dlq_delete`                 |
| -                  | Infrastructure | `projectionhost.dlq_list`                   |
| -                  | Infrastructure | `projectionhost.dlq_list_paged`             |
| -                  | Infrastructure | `projectionhost.dlq_purge`                  |
| -                  | Infrastructure | `projectionhost.dlq_purge_before`           |
| -                  | Corruption     | `projectionhost.dlq_reconstruct`            |
| -                  | Infrastructure | `projectionhost.dlq_scan`                   |
| -                  | Infrastructure | `projectionhost.dlq_schema`                 |
| -                  | Infrastructure | `projectionhost.dlq_store`                  |
| -                  | Rejection      | `projectionhost.duplicate_name`             |
| -                  | Rejection      | `projectionhost.empty_projection_name`      |
| -                  | Rejection      | `projectionhost.journal_required`           |
| -                  | Infrastructure | `projectionhost.list_dead_letters`          |
| -                  | Rejection      | `projectionhost.nil_db`                     |
| -                  | Rejection      | `projectionhost.no_dead_letter_store`       |
| -                  | Rejection      | `projectionhost.register_after_start`       |
| -                  | Infrastructure | `projectionhost.reset_checkpoint`           |
| -                  | Infrastructure | `projectionhost.reset_dlq_purge`            |
| -                  | Infrastructure | `projectionhost.reset_projection`           |
| -                  | Rejection      | `projectionhost.reset_while_running`        |
| -                  | Infrastructure | `projectionhost.save_checkpoint_live`       |
| -                  | Infrastructure | `projectionhost.shutdown_timeout`           |
| ErrProjectionStale | Transient      | `projectionhost.stale`                      |
| -                  | Rejection      | `projectionhost.unknown_projection`         |
| ErrWorkerFailed    | Infrastructure | `projectionhost.worker_failed`              |

- 32 of 34 codes are inline mints (no named sentinel)

### claiming/v4

| Error           | Family         | Code                      |
| --------------- | -------------- | ------------------------- |
| ErrLeaseNotHeld | Orchestration  | `claiming.lease_not_held` |
| -               | Infrastructure | `claiming.stamp_lease`    |

- Unreferenced named errors (dead-sentinel candidates): `ErrLeaseNotHeld`, `ErrUnsupported`
- 1 of 2 codes are inline mints (no named sentinel)

### queue/v4

| Error           | Family        | Code                   |
| --------------- | ------------- | ---------------------- |
| ErrDanglingDep  | Rejection     | `queue.dangling_dep`   |
| ErrLeaseNotHeld | Orchestration | `queue.lease_not_held` |

- Unreferenced named errors (dead-sentinel candidates): `ErrDanglingDep`, `ErrDuplicateID`, `ErrEmptyType`, `ErrInvalidTransition`, `ErrLeaseNotHeld`, `ErrNoTaskDue`, `ErrNotFound`, `errObservationAbandoned`

### watermill/v4

| Error               | Family         | Code                                    |
| ------------------- | -------------- | --------------------------------------- |
| -                   | Infrastructure | `watermill.catchup.load_checkpoint`     |
| -                   | Orchestration  | `watermill.catchup.replay_nacked`       |
| -                   | Infrastructure | `watermill.catchup.replay_read`         |
| -                   | Infrastructure | `watermill.catchup_subscriber_closed`   |
| -                   | Infrastructure | `watermill.command_bus_publish`         |
| -                   | Corruption     | `watermill.convert_message_failed`      |
| -                   | Corruption     | `watermill.corrupt_metadata`            |
| -                   | Rejection      | `watermill.create_catchup_subscriber`   |
| -                   | Corruption     | `watermill.create_command_failed`       |
| -                   | Corruption     | `watermill.create_event_failed`         |
| -                   | Infrastructure | `watermill.event_bus_publish`           |
| ErrMissingMetadata  | Rejection      | `watermill.missing_metadata`            |
| -                   | Rejection      | `watermill.parse_event_id_failed`       |
| -                   | Rejection      | `watermill.parse_failed`                |
| -                   | Rejection      | `watermill.parse_id_field_failed`       |
| -                   | Rejection      | `watermill.parse_occurred_at_failed`    |
| -                   | Rejection      | `watermill.parse_optional`              |
| -                   | Rejection      | `watermill.parse_schema_version_failed` |
| -                   | Rejection      | `watermill.parse_stream_id_failed`      |
| -                   | Rejection      | `watermill.parse_tombstone_status`      |
| -                   | Rejection      | `watermill.parse_version_failed`        |
| -                   | Infrastructure | `watermill.publish_command_failed`      |
| -                   | Infrastructure | `watermill.publish_event_failed`        |
| ErrReentrantPublish | Orchestration  | `watermill.reentrant_publish`           |
| -                   | Infrastructure | `watermill.subscribe_failed`            |
| -                   | Infrastructure | `watermill.topic_cancelled`             |
| -                   | Infrastructure | `watermill.topic_closed`                |

- Unreferenced named errors (dead-sentinel candidates): `ErrMissingMetadata`
- 25 of 27 codes are inline mints (no named sentinel)

### storage/pebble/v4

| Error                 | Family         | Code                               |
| --------------------- | -------------- | ---------------------------------- |
| -                     | Infrastructure | `pebble.adapter.get`               |
| -                     | Infrastructure | `pebble.adapter.has`               |
| -                     | Infrastructure | `pebble.adapter.new_iterator`      |
| -                     | Infrastructure | `pebble.adapter.set_if_absent_get` |
| -                     | Infrastructure | `pebble.adapter.set_if_absent_set` |
| -                     | Infrastructure | `pebble.add_to_batch`              |
| -                     | Infrastructure | `pebble.batch_dup_check`           |
| -                     | Conflict       | `pebble.batch_existing_dup`        |
| -                     | Conflict       | `pebble.batch_internal_dup`        |
| -                     | Corruption     | `pebble.checkpoint_cbor`           |
| -                     | Corruption     | `pebble.checkpoint_json`           |
| -                     | Infrastructure | `pebble.command_batch_commit`      |
| -                     | Infrastructure | `pebble.command_commit`            |
| -                     | Corruption     | `pebble.command_corrupt`           |
| -                     | Infrastructure | `pebble.command_iter`              |
| -                     | Infrastructure | `pebble.command_iter_error`        |
| -                     | Infrastructure | `pebble.command_journal_key`       |
| -                     | Infrastructure | `pebble.command_stream_key`        |
| -                     | Infrastructure | `pebble.commit_batch`              |
| -                     | Infrastructure | `pebble.concurrency_check`         |
| -                     | Corruption     | `pebble.corrupt_event`             |
| -                     | Infrastructure | `pebble.create_iterator`           |
| -                     | Infrastructure | `pebble.delete_snapshot`           |
| -                     | Corruption     | `pebble.deserialize_checkpoint`    |
| -                     | Corruption     | `pebble.deserialize_snapshot`      |
| -                     | Conflict       | `pebble.duplicate_command`         |
| -                     | Infrastructure | `pebble.duplicate_command_check`   |
| -                     | Conflict       | `pebble.duplicate_query`           |
| -                     | Infrastructure | `pebble.duplicate_query_check`     |
| -                     | Rejection      | `pebble.empty_projection_name`     |
| -                     | Infrastructure | `pebble.event_load_filtered`       |
| -                     | Corruption     | `pebble.invalid_key_format`        |
| -                     | Infrastructure | `pebble.iterator_error`            |
| -                     | Corruption     | `pebble.journal_corrupt_event`     |
| -                     | Infrastructure | `pebble.journal_iterator`          |
| ErrNilDatabase        | Rejection      | `pebble.nil_database`              |
| -                     | Infrastructure | `pebble.open_backend`              |
| -                     | Corruption     | `pebble.parse_version`             |
| -                     | Infrastructure | `pebble.parse_version`             |
| -                     | Corruption     | `pebble.query_corrupt`             |
| -                     | Infrastructure | `pebble.query_iter`                |
| -                     | Infrastructure | `pebble.query_iter_error`          |
| -                     | Infrastructure | `pebble.query_write`               |
| -                     | Infrastructure | `pebble.read_checkpoint`           |
| -                     | Infrastructure | `pebble.read_snapshot`             |
| -                     | Corruption     | `pebble.reconstruct_command`       |
| -                     | Corruption     | `pebble.reconstruct_event`         |
| -                     | Corruption     | `pebble.reconstruct_query`         |
| -                     | Infrastructure | `pebble.scan_journal`              |
| -                     | Corruption     | `pebble.serialize_checkpoint`      |
| -                     | Corruption     | `pebble.serialize_command`         |
| -                     | Corruption     | `pebble.serialize_command_batch`   |
| -                     | Corruption     | `pebble.serialize_event`           |
| -                     | Corruption     | `pebble.serialize_query`           |
| -                     | Corruption     | `pebble.serialize_snapshot`        |
| -                     | Corruption     | `pebble.snapshot_cbor`             |
| -                     | Corruption     | `pebble.snapshot_json`             |
| -                     | Corruption     | `pebble.stream_corrupt_event`      |
| -                     | Infrastructure | `pebble.stream_create_iterator`    |
| ErrStreamIDMismatch   | Conflict       | `pebble.stream_id_mismatch`        |
| -                     | Infrastructure | `pebble.stream_iterator`           |
| ErrStreamTypeMismatch | Conflict       | `pebble.stream_type_mismatch`      |
| -                     | Corruption     | `pebble.validate_event`            |
| -                     | Conflict       | `pebble.version_conflict`          |
| ErrVersionMismatch    | Conflict       | `pebble.version_mismatch`          |
| -                     | Infrastructure | `pebble.write_checkpoint`          |
| -                     | Infrastructure | `pebble.write_snapshot`            |

- Unreferenced named errors (dead-sentinel candidates): `ErrNilDatabase`
- 63 of 67 codes are inline mints (no named sentinel)

### core/event

| Error                     | Family         | Code                                 |
| ------------------------- | -------------- | ------------------------------------ |
| -                         | Corruption     | `event.build_failed`                 |
| ErrBusClosed              | Infrastructure | `event.bus_closed`                   |
| -                         | Rejection      | `event.date_cbor_decode`             |
| -                         | Rejection      | `event.date_parse`                   |
| -                         | Corruption     | `event.decode_custom_bytes`          |
| -                         | Corruption     | `event.decode_payload_auto_no_codec` |
| -                         | Corruption     | `event.decode_payload_failed`        |
| ErrEmptyEventType         | Rejection      | `event.empty_event_type`             |
| -                         | Rejection      | `event.empty_source`                 |
| ErrEmptyStreamType        | Rejection      | `event.empty_stream_type`            |
| -                         | Rejection      | `event.encoding_mismatch`            |
| ErrEventNotFound          | Rejection      | `event.event_not_found`              |
| ErrInnerStoreNotBackwards | Rejection      | `event.inner_store_not_backwards`    |
| ErrInnerStoreNotJournal   | Rejection      | `event.inner_store_not_journal`      |
| ErrInnerStoreNotMultiSink | Rejection      | `event.inner_store_not_multi_sink`   |
| ErrInnerStoreNotSeekable  | Rejection      | `event.inner_store_not_seekable`     |
| ErrInnerStoreNotStreaming | Rejection      | `event.inner_store_not_streaming`    |
| -                         | Rejection      | `event.instant_cbor_decode`          |
| -                         | Rejection      | `event.instant_parse`                |
| ErrInvalidDate            | Rejection      | `event.invalid_date`                 |
| ErrInvalidHour            | Rejection      | `event.invalid_hour`                 |
| -                         | Rejection      | `event.invalid_ip_address`           |
| ErrInvalidMinute          | Rejection      | `event.invalid_minute`               |
| -                         | Rejection      | `event.invalid_schema_version`       |
| -                         | Corruption     | `event.marshal_payload_failed`       |
| ErrMismatchedEventCount   | Rejection      | `event.mismatched_event_count`       |
| ErrNilBus                 | Infrastructure | `event.nil_bus`                      |
| -                         | Rejection      | `event.nil_event`                    |
| ErrNilPayload             | Rejection      | `event.nil_payload`                  |
| ErrNilStreamID            | Rejection      | `event.nil_stream_id`                |
| ErrSchemaVersionUnderflow | Rejection      | `event.schema_version_underflow`     |
| ErrStoreClosed            | Infrastructure | `event.store_closed`                 |
| -                         | Rejection      | `event.store_not_backwards`          |
| -                         | Rejection      | `event.store_not_journal`            |
| -                         | Rejection      | `event.store_not_multi_sink`         |
| -                         | Rejection      | `event.store_not_streaming`          |
| ErrStreamNotFound         | Rejection      | `event.stream_not_found`             |
| ErrVersionConflict        | Conflict       | `event.version_conflict`             |
| ErrVersionNotPositive     | Rejection      | `event.version_not_positive`         |
| ErrVersionUnderflow       | Rejection      | `event.version_underflow`            |
| -                         | Rejection      | `event.walltime_cbor_decode`         |
| -                         | Rejection      | `event.walltime_invalid_tz`          |

- Unreferenced named errors (dead-sentinel candidates): `ErrBusClosed`, `ErrEventNotFound`, `ErrNilBus`, `ErrStoreClosed`
- 20 of 42 codes are inline mints (no named sentinel)

### core/command

| Error                 | Family         | Code                               |
| --------------------- | -------------- | ---------------------------------- |
| ErrDispatcherClosed   | Infrastructure | `command.dispatcher_closed`        |
| ErrDuplicateCommand   | Conflict       | `command.duplicate`                |
| ErrEmptyCommandType   | Rejection      | `command.empty_command_type`       |
| ErrEmptyStreamType    | Rejection      | `command.empty_stream_type`        |
| ErrHandlerNotFound    | Rejection      | `command.handler_not_found`        |
| -                     | Rejection      | `command.memory_bus.subscribe`     |
| errNilBusHandler      | Rejection      | `command.nil_handler`              |
| ErrNilStreamID        | Rejection      | `command.nil_stream_id`            |
| errNilBusSubscribeAll | Rejection      | `command.nil_subscribe_all`        |
| ErrCommandNotFound    | Rejection      | `command.not_found`                |
| -                     | Rejection      | `command.parse_stream_type`        |
| ErrStoreClosed        | Infrastructure | `command.store_closed`             |
| ErrTypeAssertion      | Rejection      | `command.type_assertion`           |
| -                     | Corruption     | `command.typed_store.decode`       |
| -                     | Corruption     | `command.typed_store.encode`       |
| -                     | Corruption     | `command.typed_store.encode_batch` |
| -                     | Infrastructure | `command.typed_store.load`         |

- Unreferenced named errors (dead-sentinel candidates): `ErrCommandNotFound`, `ErrDispatcherClosed`, `ErrDuplicateCommand`, `ErrStoreClosed`, `ErrTypeAssertion`, `errNilBusSubscribeAll`
- 6 of 17 codes are inline mints (no named sentinel)

### core/query

| Error               | Family         | Code                       |
| ------------------- | -------------- | -------------------------- |
| ErrDispatcherClosed | Infrastructure | `query.dispatcher_closed`  |
| ErrDuplicateQuery   | Conflict       | `query.duplicate`          |
| ErrEmptyQueryType   | Rejection      | `query.empty_query_type`   |
| ErrHandlerNotFound  | Rejection      | `query.handler_not_found`  |
| -                   | Rejection      | `query.invalid_page`       |
| -                   | Rejection      | `query.invalid_page_size`  |
| ErrJournalRequired  | Rejection      | `query.journal_required`   |
| ErrQueryNotFound    | Rejection      | `query.not_found`          |
| ErrStoreClosed      | Infrastructure | `query.store_closed`       |
| ErrTypeAssertion    | Rejection      | `query.type_assertion`     |
| -                   | Corruption     | `query.type_mismatch`      |
| -                   | Corruption     | `query.typed_store.decode` |
| -                   | Corruption     | `query.typed_store.encode` |
| -                   | Infrastructure | `query.typed_store.load`   |

- Unreferenced named errors (dead-sentinel candidates): `ErrDispatcherClosed`, `ErrDuplicateQuery`, `ErrJournalRequired`, `ErrQueryNotFound`, `ErrStoreClosed`, `ErrTypeAssertion`
- 6 of 14 codes are inline mints (no named sentinel)

### storage/v4/view

| Error                    | Family         | Code                                       |
| ------------------------ | -------------- | ------------------------------------------ |
| -                        | Corruption     | `storage.view.auto.scan_row`               |
| -                        | Transient      | `storage.view.batch_chunk`                 |
| -                        | Rejection      | `storage.view.batch_nil`                   |
| -                        | Rejection      | `storage.view.conditions`                  |
| -                        | Transient      | `storage.view.count`                       |
| -                        | Infrastructure | `storage.view.create_index`                |
| -                        | Infrastructure | `storage.view.create_indexes`              |
| -                        | Infrastructure | `storage.view.create_table`                |
| -                        | Transient      | `storage.view.delete`                      |
| -                        | Transient      | `storage.view.delete_all`                  |
| -                        | Corruption     | `storage.view.get`                         |
| errMapperColumnNameEmpty | Rejection      | `storage.view.mapper.column_name_required` |
| errMapperColumnsRequired | Rejection      | `storage.view.mapper.columns_required`     |
| errMapperDuplicateColumn | Rejection      | `storage.view.mapper.duplicate_column`     |
| errMapperExtractRequired | Rejection      | `storage.view.mapper.extract_required`     |
| errMapperKeyReserved     | Rejection      | `storage.view.mapper.key_reserved`         |
| errMapperScanRowRequired | Rejection      | `storage.view.mapper.scan_row_required`    |
| errMapperTableRequired   | Rejection      | `storage.view.mapper.table_required`       |
| -                        | Infrastructure | `storage.view.migrate`                     |
| -                        | Infrastructure | `storage.view.new_handle`                  |
| errNilViewValue          | Rejection      | `storage.view.nil_value`                   |
| -                        | Transient      | `storage.view.query`                       |
| -                        | Transient      | `storage.view.scan`                        |
| -                        | Corruption     | `storage.view.scan_row`                    |
| -                        | Transient      | `storage.view.scan_rows_err`               |
| -                        | Transient      | `storage.view.set`                         |
| -                        | Rejection      | `storage.view.set_nil`                     |
| -                        | Rejection      | `storage.view.unknown_column`              |
| -                        | Rejection      | `storage.view.unsupported_operator`        |
| -                        | Rejection      | `storage.view.validate_mapper`             |

- Unreferenced named errors (dead-sentinel candidates): `errMapperColumnsRequired`, `errMapperScanRowRequired`, `errMapperTableRequired`
- 22 of 30 codes are inline mints (no named sentinel)

### stack

| Error                | Family         | Code                                    |
| -------------------- | -------------- | --------------------------------------- |
| -                    | Infrastructure | `bbolt_preset.open_backend`             |
| -                    | Infrastructure | `bbolt_preset.wire_bundle`              |
| -                    | Infrastructure | `duckdb.create_secondary_backend`       |
| -                    | Infrastructure | `duckdb.init_schema`                    |
| -                    | Infrastructure | `duckdb.open`                           |
| -                    | Infrastructure | `duckdb_preset.finalize_bundle`         |
| -                    | Infrastructure | `duckdb_preset.init_schema`             |
| -                    | Infrastructure | `duckdb_preset.init_stack`              |
| -                    | Infrastructure | `memory.wire_bundle`                    |
| ErrNoDatabase        | Rejection      | `mysql.no_database`                     |
| -                    | Infrastructure | `mysql_preset.create_secondary_backend` |
| -                    | Infrastructure | `mysql_preset.finalize_bundle`          |
| -                    | Infrastructure | `mysql_preset.init_schema`              |
| -                    | Infrastructure | `mysql_preset.init_stack`               |
| -                    | Infrastructure | `mysql_preset.open_secondary`           |
| -                    | Infrastructure | `mysql_preset.secondary_init_schema`    |
| -                    | Infrastructure | `pebble_preset.checkpoint`              |
| -                    | Infrastructure | `pebble_preset.flush`                   |
| -                    | Infrastructure | `pebble_preset.open_backend`            |
| -                    | Infrastructure | `pebble_preset.wire_bundle`             |
| -                    | Infrastructure | `postgres.create_secondary_backend`     |
| -                    | Infrastructure | `postgres.init_schema`                  |
| ErrNoDatabase        | Rejection      | `postgres.no_database`                  |
| -                    | Infrastructure | `postgres.open_secondary`               |
| -                    | Infrastructure | `postgres_preset.finalize_bundle`       |
| -                    | Infrastructure | `postgres_preset.init_schema`           |
| -                    | Infrastructure | `postgres_preset.init_stack`            |
| -                    | Infrastructure | `sqlite.create_secondary_backend`       |
| -                    | Infrastructure | `sqlite.enable_fk`                      |
| -                    | Infrastructure | `sqlite.enable_wal`                     |
| -                    | Infrastructure | `sqlite.init_schema`                    |
| ErrNoDatabase        | Rejection      | `sqlite.no_database`                    |
| -                    | Infrastructure | `sqlite.open`                           |
| -                    | Infrastructure | `sqlite.optimize`                       |
| -                    | Infrastructure | `sqlite_preset.apply_durability`        |
| -                    | Infrastructure | `sqlite_preset.apply_optimizations`     |
| -                    | Infrastructure | `sqlite_preset.cache_size`              |
| -                    | Infrastructure | `sqlite_preset.enable_foreign_keys`     |
| -                    | Infrastructure | `sqlite_preset.enable_wal`              |
| -                    | Infrastructure | `sqlite_preset.finalize_bundle`         |
| -                    | Infrastructure | `sqlite_preset.init_schema`             |
| -                    | Infrastructure | `sqlite_preset.init_stack`              |
| -                    | Infrastructure | `stack.bundle.graceful_drain`           |
| -                    | Infrastructure | `stack.bundle.health_check`             |
| ErrEmpty             | Rejection      | `stack.bundle_empty`                    |
| -                    | Rejection      | `stack.invalid_subscriber_type`         |
| -                    | Corruption     | `stack.materialize.decode`              |
| -                    | Rejection      | `stack.materialize.extract_key`         |
| ErrMissingCheckpoint | Rejection      | `stack.missing_checkpoint`              |
| ErrMissingEventStore | Rejection      | `stack.missing_event_store`             |
| ErrMissingJournal    | Rejection      | `stack.missing_journal`                 |
| ErrMissingPublisher  | Rejection      | `stack.missing_publisher`               |
| ErrMissingQueryStore | Rejection      | `stack.missing_query_store`             |
| ErrMissingReadModels | Rejection      | `stack.missing_read_models`             |
| ErrMissingSubscriber | Rejection      | `stack.missing_subscriber`              |
| -                    | Infrastructure | `stack.run_projections.catchup`         |
| -                    | Corruption     | `stack.run_projections.decode`          |
| -                    | Infrastructure | `stack.run_projections.subscribe`       |
| -                    | Infrastructure | `turso.apply_durability`                |
| -                    | Infrastructure | `turso.create_backend`                  |
| -                    | Infrastructure | `turso.create_secondary_backend`        |
| -                    | Infrastructure | `turso.create_view_backend`             |
| -                    | Infrastructure | `turso.enable_fk`                       |
| -                    | Infrastructure | `turso.enable_wal`                      |
| -                    | Infrastructure | `turso.init_schema`                     |
| -                    | Infrastructure | `turso.kv_store`                        |
| ErrNoDatabase        | Rejection      | `turso.no_database`                     |
| -                    | Infrastructure | `turso.open`                            |
| -                    | Infrastructure | `turso.open_secondary`                  |
| -                    | Infrastructure | `turso.open_view_db`                    |
| -                    | Infrastructure | `turso.view_kv_store`                   |
| -                    | Infrastructure | `turso_preset.create_backend`           |
| -                    | Infrastructure | `turso_preset.kv_store`                 |
| -                    | Rejection      | `turso_preset.multi_db_incompatible`    |
| -                    | Infrastructure | `turso_preset.open_event_db`            |
| -                    | Infrastructure | `turso_preset.open_local_backend`       |
| -                    | Infrastructure | `turso_preset.open_query_db`            |
| -                    | Infrastructure | `turso_preset.open_sync_db`             |
| -                    | Infrastructure | `turso_preset.schema_pragmas`           |
| -                    | Infrastructure | `turso_preset.view_options`             |
| -                    | Infrastructure | `turso_preset.wire_local_bundle`        |
| -                    | Infrastructure | `turso_preset.wire_sync_bundle`         |

- Unreferenced named errors (dead-sentinel candidates): `ErrEmpty`, `ErrMissingCheckpoint`, `ErrMissingEventStore`, `ErrMissingJournal`, `ErrMissingProjection`, `ErrMissingPublisher`, `ErrMissingQueryStore`, `ErrMissingReadModels`, `ErrMissingSubscriber`, `ErrNoDatabase`
- 70 of 82 codes are inline mints (no named sentinel)

### deriver/v4

| Error            | Family        | Code                     |
| ---------------- | ------------- | ------------------------ |
| ErrDepthExceeded | Orchestration | `deriver.depth_exceeded` |
| ErrNilDispatcher | Rejection     | `deriver.nil_dispatcher` |

- Unreferenced named errors (dead-sentinel candidates): `ErrNilDispatcher`

### storage/v4 (SQL facade)

| Error                    | Family         | Code                                       |
| ------------------------ | -------------- | ------------------------------------------ |
| -                        | Infrastructure | `backend.checkpoint_store`                 |
| -                        | Infrastructure | `backend.command_store`                    |
| -                        | Infrastructure | `backend.event_store`                      |
| -                        | Infrastructure | `backend.kv_store`                         |
| -                        | Infrastructure | `backend.query_store`                      |
| -                        | Infrastructure | `backend.snapshot_store`                   |
| -                        | Infrastructure | `kv_sql.begin_batch`                       |
| -                        | Infrastructure | `kv_sql.create_handle`                     |
| -                        | Transient      | `kv_sql.get`                               |
| -                        | Transient      | `kv_sql.has`                               |
| -                        | Transient      | `kv_sql.iterator`                          |
| -                        | Corruption     | `kv_sql.scan`                              |
| -                        | Infrastructure | `listing.create_table`                     |
| -                        | Rejection      | `listing.invalid_prefix`                   |
| -                        | Rejection      | `listing.invalid_table_prefix`             |
| -                        | Infrastructure | `listing.sql_list`                         |
| -                        | Infrastructure | `listing.sql_parse_id`                     |
| -                        | Infrastructure | `listing.sql_rows`                         |
| -                        | Infrastructure | `listing.sql_scan`                         |
| -                        | Rejection      | `listing.type_required`                    |
| -                        | Infrastructure | `sql.invalid_identifier`                   |
| -                        | Infrastructure | `storage.batch_insert_events`              |
| -                        | Infrastructure | `storage.begin_tx`                         |
| -                        | Infrastructure | `storage.check_version`                    |
| ErrClosed                | Infrastructure | `storage.closed`                           |
| -                        | Infrastructure | `storage.commit_tx`                        |
| -                        | Infrastructure | `storage.delete_by_stream`                 |
| -                        | Infrastructure | `storage.due_timers`                       |
| -                        | Conflict       | `storage.duplicate_command`                |
| -                        | Conflict       | `storage.duplicate_query`                  |
| -                        | Infrastructure | `storage.enable_foreign_keys`              |
| -                        | Rejection      | `storage.event_not_found`                  |
| -                        | Infrastructure | `storage.exec_ddl`                         |
| -                        | Infrastructure | `storage.insert_event`                     |
| -                        | Infrastructure | `storage.insert_events`                    |
| -                        | Infrastructure | `storage.iterate_rows`                     |
| -                        | Infrastructure | `storage.iterate_timers`                   |
| -                        | Rejection      | `storage.listing_table_prefix`             |
| -                        | Infrastructure | `storage.load_checkpoint`                  |
| -                        | Infrastructure | `storage.load_snapshot`                    |
| -                        | Infrastructure | `storage.load_snapshot_version`            |
| -                        | Corruption     | `storage.marshal_metadata`                 |
| ErrNilDB                 | Infrastructure | `storage.nil_db`                           |
| -                        | Infrastructure | `storage.open_duckdb`                      |
| -                        | Infrastructure | `storage.open_sqlite`                      |
| -                        | Infrastructure | `storage.open_sqlite_in_memory`            |
| -                        | Corruption     | `storage.parse_command_id`                 |
| -                        | Corruption     | `storage.parse_command_metadata`           |
| -                        | Corruption     | `storage.parse_event_id`                   |
| -                        | Corruption     | `storage.parse_fire_at`                    |
| -                        | Corruption     | `storage.parse_occurred_at`                |
| -                        | Corruption     | `storage.parse_processed_at`               |
| -                        | Corruption     | `storage.parse_query_metadata`             |
| -                        | Corruption     | `storage.parse_received_at`                |
| -                        | Corruption     | `storage.parse_request_id`                 |
| -                        | Corruption     | `storage.parse_snapshot_created_at`        |
| -                        | Corruption     | `storage.parse_stream_id`                  |
| -                        | Corruption     | `storage.parse_stream_type`                |
| -                        | Infrastructure | `storage.postgres_ddl_lock`                |
| -                        | Infrastructure | `storage.query_by_event_id`                |
| -                        | Infrastructure | `storage.query_from_position`              |
| -                        | Infrastructure | `storage.query_queries`                    |
| -                        | Infrastructure | `storage.read_stream`                      |
| -                        | Corruption     | `storage.reconstruct_command`              |
| -                        | Corruption     | `storage.reconstruct_query`                |
| -                        | Infrastructure | `storage.resolve_cursor_timestamp`         |
| -                        | Infrastructure | `storage.save_checkpoint`                  |
| -                        | Infrastructure | `storage.save_snapshot`                    |
| -                        | Infrastructure | `storage.scan_by_event_id`                 |
| -                        | Infrastructure | `storage.scan_command`                     |
| -                        | Infrastructure | `storage.scan_event`                       |
| -                        | Infrastructure | `storage.scan_query`                       |
| -                        | Infrastructure | `storage.scan_snapshot`                    |
| -                        | Corruption     | `storage.scan_timer`                       |
| -                        | Infrastructure | `storage.schedule_timer`                   |
| -                        | Corruption     | `storage.schedule_timer_marshal`           |
| -                        | Infrastructure | `storage.set_synchronous`                  |
| -                        | Infrastructure | `storage.set_synchronous_commit`           |
| -                        | Corruption     | `storage.snapshot_column_mixed`            |
| -                        | Infrastructure | `storage.snapshot_column_probe`            |
| -                        | Infrastructure | `storage.snapshot_column_rename`           |
| -                        | Rejection      | `storage.snapshot_not_found`               |
| -                        | Infrastructure | `storage.snapshot_state_shape_add`         |
| -                        | Infrastructure | `storage.snapshot_state_shape_probe`       |
| -                        | Rejection      | `storage.sql.invalid_column`               |
| -                        | Rejection      | `storage.sql.invalid_operator`             |
| -                        | Infrastructure | `storage.sql_load`                         |
| -                        | Infrastructure | `storage.stream_from_start`                |
| ErrStreamIDMismatch      | Conflict       | `storage.stream_id_mismatch`               |
| -                        | Infrastructure | `storage.stream_iterate`                   |
| -                        | Infrastructure | `storage.stream_query`                     |
| -                        | Infrastructure | `storage.stream_query_from`                |
| -                        | Infrastructure | `storage.stream_read_all`                  |
| -                        | Infrastructure | `storage.stream_read_from`                 |
| -                        | Infrastructure | `storage.stream_resolve_cursor`            |
| ErrStreamTypeMismatch    | Conflict       | `storage.stream_type_mismatch`             |
| ErrUnexpectedTimeType    | Corruption     | `storage.unexpected_time_type`             |
| -                        | Corruption     | `storage.unmarshal_timer_payload`          |
| ErrUnsupportedTimestamp  | Corruption     | `storage.unsupported_timestamp`            |
| ErrVersionMismatch       | Conflict       | `storage.version_mismatch`                 |
| -                        | Corruption     | `storage.view.auto.scan_row`               |
| -                        | Transient      | `storage.view.batch_chunk`                 |
| -                        | Rejection      | `storage.view.batch_nil`                   |
| -                        | Rejection      | `storage.view.conditions`                  |
| -                        | Transient      | `storage.view.count`                       |
| -                        | Infrastructure | `storage.view.create_index`                |
| -                        | Infrastructure | `storage.view.create_indexes`              |
| -                        | Infrastructure | `storage.view.create_table`                |
| -                        | Transient      | `storage.view.delete`                      |
| -                        | Transient      | `storage.view.delete_all`                  |
| -                        | Corruption     | `storage.view.get`                         |
| errMapperColumnNameEmpty | Rejection      | `storage.view.mapper.column_name_required` |
| errMapperColumnsRequired | Rejection      | `storage.view.mapper.columns_required`     |
| errMapperDuplicateColumn | Rejection      | `storage.view.mapper.duplicate_column`     |
| errMapperExtractRequired | Rejection      | `storage.view.mapper.extract_required`     |
| errMapperKeyReserved     | Rejection      | `storage.view.mapper.key_reserved`         |
| errMapperScanRowRequired | Rejection      | `storage.view.mapper.scan_row_required`    |
| errMapperTableRequired   | Rejection      | `storage.view.mapper.table_required`       |
| -                        | Infrastructure | `storage.view.migrate`                     |
| -                        | Infrastructure | `storage.view.new_handle`                  |
| errNilViewValue          | Rejection      | `storage.view.nil_value`                   |
| -                        | Transient      | `storage.view.query`                       |
| -                        | Transient      | `storage.view.scan`                        |
| -                        | Corruption     | `storage.view.scan_row`                    |
| -                        | Transient      | `storage.view.scan_rows_err`               |
| -                        | Transient      | `storage.view.set`                         |
| -                        | Rejection      | `storage.view.set_nil`                     |
| -                        | Rejection      | `storage.view.unknown_column`              |
| -                        | Rejection      | `storage.view.unsupported_operator`        |
| -                        | Rejection      | `storage.view.validate_mapper`             |

- Unreferenced named errors (dead-sentinel candidates): `ErrClosed`, `ErrNilDB`, `ErrVersionMismatch`, `errMapperColumnsRequired`, `errMapperScanRowRequired`, `errMapperTableRequired`, `errRelationalNilDB`, `errRelationalNilDialect`, `errRelationalNilHandler`, `errRelationalNoName`, `errSchemaNoTables`, `errSchemaTableNoColumns`, `errSchemaTableNoName`, `errSinkEmptyRow`
- 115 of 130 codes are inline mints (no named sentinel)

### metaengine/v4

| Error                        | Family        | Code                                             |
| ---------------------------- | ------------- | ------------------------------------------------ |
| -                            | Rejection     | `keycodec.encode_value`                          |
| -                            | Corruption    | `metaengine.apply.encoded_codec`                 |
| -                            | Corruption    | `metaengine.apply.encoded_decode`                |
| -                            | Rejection     | `metaengine.auto_named_events_multiple_created`  |
| -                            | Rejection     | `metaengine.auto_named_events_multiple_deleted`  |
| -                            | Rejection     | `metaengine.auto_named_events_multiple_updated`  |
| -                            | Rejection     | `metaengine.auto_named_events_nil_sample`        |
| -                            | Rejection     | `metaengine.auto_named_events_no_created_sample` |
| -                            | Rejection     | `metaengine.auto_named_events_sample_not_struct` |
| -                            | Rejection     | `metaengine.auto_named_events_suffix_mismatch`   |
| ErrBackfillUnsupported       | Rejection     | `metaengine.backfill_unsupported`                |
| ErrClaimLeaseNotHeld         | Orchestration | `metaengine.claim_lease_not_held`                |
| ErrCollectionCountMismatch   | Corruption    | `metaengine.collection_count_mismatch`           |
| -                            | Rejection     | `metaengine.encode_stream_value`                 |
| -                            | Corruption    | `metaengine.encoded.empty_payload`               |
| -                            | Corruption    | `metaengine.encoded.unknown_encoding`            |
| -                            | Rejection     | `metaengine.filter_in_list_required`             |
| -                            | Rejection     | `metaengine.invalid_aggregate_fn`                |
| ErrNoEventLog                | Rejection     | `metaengine.no_event_log`                        |
| ErrNoQueryDecls              | Rejection     | `metaengine.no_query_decls`                      |
| -                            | Rejection     | `metaengine.or_groups_need_go_scan`              |
| ErrPlannedColumnTypeMismatch | Rejection     | `metaengine.planned_column_type_mismatch`        |
| ErrVectorDimensionMismatch   | Rejection     | `metaengine.vector_dimension_mismatch`           |
| ErrVerifyDrift               | Corruption    | `metaengine.verify_drift`                        |

- Unreferenced named errors (dead-sentinel candidates): `ErrCollectionCountMismatch`, `ErrDuplicateEvent`, `ErrLayoutConflict`, `ErrNoEventLog`, `ErrNoQueryDecls`, `ErrPlannedColumnTypeMismatch`, `ErrVersionConflict`, `errCannotInferADT`, `errEdgeRemoval`, `errNoEngine`, `errNoQuery`, `errNotBinaryVector`, `errSSENoFlusher`, `errUndirectedGraph`, `errUnsupportedCounterOps`, `errUnsupportedCounterReads`, `errUnsupportedGraphOps`, `errUnsupportedGraphReads`, `errUnsupportedLogOps`, `errUnsupportedLogReads`, `errUnsupportedMapOps`, `errUnsupportedMultiReads`, `errUnsupportedMultimapOps`, `errUnsupportedSearchOps`, `errUnsupportedSearchReads`, `errUnsupportedSetOps`, `errUnsupportedSpatialOps`, `errUnsupportedSpatialReads`, `errUnsupportedVectorFilters`, `errUnsupportedVectorOps`, `errUnsupportedVectorReads`
- 16 of 24 codes are inline mints (no named sentinel)

<!-- generate-error-taxonomy:end -->

### metaengine/v4 (mints the gate pool cannot see)

Manual claims (outside the generated region): these five codes are minted
through the family-specific f-form constructors (`WrapRejectionf`,
`WrapInfrastructuref`), which neither the rg extraction nor erraudit's
errorflow export links to a code yet. Listing them in the gated
`### metaengine/v4` table fails the gate as "stale entry", so they live
here until the pool sees the `Wrap<Family>f` form; then move them up.

| Error | Family         | Code                                           | Meaning                                        |
| ----- | -------------- | ---------------------------------------------- | ---------------------------------------------- |
| -     | Rejection      | `metaengine.aggregate_column_invalid`          | an aggregate references an invalid column      |
| -     | Rejection      | `metaengine.auto_named_events_sample_unusable` | an auto-named event sample cannot be inspected |
| -     | Rejection      | `metaengine.filter_column_invalid`             | a filter references an invalid column          |
| -     | Rejection      | `metaengine.query_column_invalid`              | a query references an invalid column           |
| -     | Infrastructure | `metaengine.rule_apply_failed`                 | a plan rule failed while being applied         |

### storage (SQL facade)

Manual claims (outside the generated region): the erraudit errorflow export
cannot yet link these turso-sync mints (still true for the installed build
`cb96501`, 2026-11-26), but the source mints them (`storage/turso/sync.go`)
and check-error-taxonomy's rg pool demands them. Retire these rows once the
installed erraudit links them: regenerate and check whether the generated
storage section lists the four codes.

| Error | Family         | Code                        |
| ----- | -------------- | --------------------------- |
| -     | Infrastructure | `storage.turso_stats`       |
| -     | Rejection      | `storage.turso_memory_sync` |
| -     | Infrastructure | `storage.turso_pull`        |
| -     | Infrastructure | `storage.open_turso_sync`   |

### metaengine/sqliteengine/v4

Manual claims (outside the generated region): minted with the errorfamily constructors, but these modules are not in the gate's GATED_MODULES table, so `scripts/check-error-taxonomy.sh` does not diff them yet. The Family column is taken from the constructor at each mint site. The trailing Meaning column is descriptive only; the Error column names the sentinel (or `-` for inline mints), as in the generated tables.

| Error | Family         | Code                                        | Meaning                                                |
| ----- | -------------- | ------------------------------------------- | ------------------------------------------------------ |
| -     | Rejection      | `sqliteengine.encode_value`                 | encoding a map value to its stored bytes failed        |
| -     | Infrastructure | `sqliteengine.create_tables`                | the DDL that creates the engine tables failed          |
| -     | Infrastructure | `sqliteengine.graph_add_edge`               | inserting a graph edge failed                          |
| -     | Infrastructure | `sqliteengine.graph_neighbors`              | the neighbors query failed                             |
| -     | Infrastructure | `sqliteengine.graph_neighbors_row`          | scanning a neighbor row failed                         |
| -     | Infrastructure | `sqliteengine.graph_neighbors_rows`         | iterating neighbor rows failed                         |
| -     | Infrastructure | `sqliteengine.graph_remove_edge`            | deleting a graph edge failed                           |
| -     | Infrastructure | `sqliteengine.graph_undirected_query`       | the undirected neighbors query failed                  |
| -     | Infrastructure | `sqliteengine.graph_undirected_row`         | scanning an undirected neighbor row failed             |
| -     | Infrastructure | `sqliteengine.map_delete_flush`             | the planned-table flush before a map delete failed     |
| -     | Rejection      | `sqliteengine.map_scan_filter_column`       | a map scan filter column is not a valid identifier     |
| -     | Rejection      | `sqliteengine.map_scan_sort_column`         | a map scan sort column is not a valid identifier       |
| -     | Rejection      | `sqliteengine.stream_query_filter_column`   | a stream query filter column is not a valid identifier |
| -     | Rejection      | `sqliteengine.stream_query_sort_column`     | a stream query sort column is not a valid identifier   |
| -     | Infrastructure | `sqliteengine.typed_wal_add_column`         | adding a column to a typed WAL table failed            |
| -     | Infrastructure | `sqliteengine.typed_wal_backfill`           | backfilling typed WAL rows failed                      |
| -     | Infrastructure | `sqliteengine.typed_wal_table_info`         | reading typed WAL table info failed                    |
| -     | Infrastructure | `sqliteengine.typed_wal_table_info_rows`    | iterating typed WAL table info rows failed             |
| -     | Infrastructure | `sqliteengine.typed_wal_table_info_scan`    | scanning a typed WAL table info row failed             |
| -     | Corruption     | `sqliteengine.typed_wal_unique_index`       | a typed WAL table is missing its unique index          |
| -     | Infrastructure | `sqliteengine.typed_wal_unbackfilled_index` | checking for unbackfilled typed WAL rows failed        |

### system/v4

Manual claims (outside the generated region): minted with the errorfamily constructors, but these modules are not in the gate's GATED_MODULES table, so `scripts/check-error-taxonomy.sh` does not diff them yet. The Family column is taken from the constructor at each mint site. The trailing Meaning column is descriptive only; the Error column names the sentinel (or `-` for inline mints), as in the generated tables.

| Error              | Family         | Code                             | Meaning                                                                  |
| ------------------ | -------------- | -------------------------------- | ------------------------------------------------------------------------ |
| ErrTrimUnavailable | Rejection      | `system.trim_unavailable`        | the backend cannot trim (no stream backend, adapter, or journal sweeper) |
| -                  | Infrastructure | `system.snapshot_delete`         | deleting a shadowed snapshot failed                                      |
| -                  | Infrastructure | `system.sweep_audit_log`         | sweeping the audit log journal before a cutoff failed                    |
| -                  | Infrastructure | `system.sweep_journal`           | sweeping the journal before a cutoff failed                              |
| -                  | Infrastructure | `system.trim_resolve_stream_key` | resolving the stream key for trimming failed                             |
| -                  | Infrastructure | `system.trim_stream`             | trimming one stream failed                                               |

### catalog/v4

Manual claims (outside the generated region): minted with the errorfamily constructors, but these modules are not in the gate's GATED_MODULES table, so `scripts/check-error-taxonomy.sh` does not diff them yet. The Family column is taken from the constructor at each mint site. The trailing Meaning column is descriptive only; the Error column names the sentinel (or `-` for inline mints), as in the generated tables.

| Error             | Family         | Code                                  | Meaning                                                      |
| ----------------- | -------------- | ------------------------------------- | ------------------------------------------------------------ |
| errD2EmptyOutput  | Rejection      | `catalog.d2_cli_empty_output`         | the d2 CLI produced no diagram                               |
| ErrDomainNotFound | Rejection      | `catalog.domain_not_found`            | a domain ID is not in the registry                           |
| -                 | Infrastructure | `catalog.d2_cli_binary_not_found`     | no d2 binary configured or found in PATH                     |
| -                 | Infrastructure | `catalog.d2_cli_layout_failed`        | the d2 layout step failed                                    |
| -                 | Infrastructure | `catalog.d2_cli_render_failed`        | the d2 render step failed                                    |
| ErrEmptyChannelID | Rejection      | `catalog.empty_channel_id`            | a channel ID is empty                                        |
| ErrEmptyDomainID  | Rejection      | `catalog.empty_domain_id`             | a domain ID is empty                                         |
| ErrEmptyMessageID | Rejection      | `catalog.empty_message_id`            | a message ID is empty                                        |
| ErrEmptyServiceID | Rejection      | `catalog.empty_service_id`            | a service ID is empty                                        |
| -                 | Corruption     | `catalog.marshal_frontmatter`         | marshaling MDX frontmatter to YAML failed                    |
| -                 | Corruption     | `catalog.marshal_ubiquitous_language` | marshaling the ubiquitous-language dictionary to YAML failed |
| ErrNilSchema      | Rejection      | `catalog.nil_schema`                  | the schema is nil                                            |

#### Numbered mints (grouped by code prefix)

Remaining mint sites, grouped by code prefix; each prefix corresponds to one mint-site file, rows follow mint order.

| Error                | Family         | Code                                  | Meaning                                                                 |
| -------------------- | -------------- | ------------------------------------- | ----------------------------------------------------------------------- |
| -                    | Infrastructure | `catalog.architecture.1`              | rendering the architecture reference document failed                    |
| -                    | Transient      | `catalog.architecture.3`              | writing the rendered architecture reference failed                      |
| -                    | Infrastructure | `catalog.architecture.4`              | writing the architecture reference output file failed                   |
| -                    | Infrastructure | `catalog.architecture.5`              | reading an architecture export spec file failed                         |
| -                    | Rejection      | `catalog.architecture.6`              | an export spec's frontmatter fence is broken or not valid YAML          |
| -                    | Rejection      | `catalog.architecture.7`              | an export spec is invalid (title, includes, selectors, references mode) |
| -                    | Rejection      | `catalog.eventcatalog.server.1`       | the eventcatalog server got a nil filesystem                            |
| -                    | Infrastructure | `catalog.exporter.1`                  | writing a service MDX file failed                                       |
| -                    | Infrastructure | `catalog.exporter.2`                  | writing a domain failed                                                 |
| -                    | Infrastructure | `catalog.exporter.3`                  | writing a channel failed                                                |
| -                    | Infrastructure | `catalog.exporter.4`                  | writing a data store failed                                             |
| -                    | Infrastructure | `catalog.exporter.5`                  | writing a flow failed                                                   |
| -                    | Infrastructure | `catalog.exporter.6`                  | writing a team failed                                                   |
| -                    | Infrastructure | `catalog.exporter.7`                  | writing a user failed                                                   |
| -                    | Infrastructure | `catalog.exporter.8`                  | writing the EventCatalog config failed                                  |
| -                    | Infrastructure | `catalog.exporter.9`                  | writing a command/event/query message failed                            |
| -                    | Infrastructure | `catalog.exporter.12`                 | creating the service output directory failed                            |
| -                    | Infrastructure | `catalog.exporter.12b`                | rendering a service index MDX failed                                    |
| -                    | Infrastructure | `catalog.exporter.13`                 | creating the domain output directory failed                             |
| -                    | Infrastructure | `catalog.exporter.13b`                | rendering a domain index MDX failed                                     |
| -                    | Infrastructure | `catalog.exporter.13c`                | writing a domain index MDX file failed                                  |
| -                    | Infrastructure | `catalog.exporter.13d`                | writing a domain's ubiquitous-language file failed                      |
| -                    | Infrastructure | `catalog.exporter.14`                 | writing an entity failed                                                |
| -                    | Infrastructure | `catalog.exporter.15`                 | writing a data product failed                                           |
| -                    | Infrastructure | `catalog.exporter.16`                 | writing an agent failed                                                 |
| -                    | Infrastructure | `catalog.exporter.17`                 | writing llms.txt failed                                                 |
| -                    | Infrastructure | `catalog.exporter.18`                 | writing a custom doc failed                                             |
| -                    | Infrastructure | `catalog.exporter.19`                 | writing coeffects.md failed                                             |
| -                    | Infrastructure | `catalog.exporter.20`                 | writing an ADR failed                                                   |
| -                    | Rejection      | `catalog.exporter.unsupported.1`      | a resource group cannot be exported; remove ResourceGroups first        |
| -                    | Rejection      | `catalog.exporter.errorflow.read.1`   | reading the errorflow file failed                                       |
| -                    | Rejection      | `catalog.exporter.errorflow.parse.1`  | parsing the errorflow file as JSON failed                               |
| -                    | Rejection      | `catalog.exporter.errorflow.schema.1` | the errorflow file's schemaVersion is outside the supported window      |
| -                    | Infrastructure | `catalog.exporter_adr.1`              | creating the ADR output directory failed                                |
| -                    | Rejection      | `catalog.exporter_adr.2`              | an ADR is invalid (id, name, version, status, date, or appliesTo type)  |
| -                    | Infrastructure | `catalog.exporter_adr.3`              | rendering an ADR MDX failed                                             |
| -                    | Infrastructure | `catalog.exporter_customdoc.1`        | creating the custom doc output directory failed                         |
| -                    | Infrastructure | `catalog.exporter_customdoc.2`        | marshaling custom doc frontmatter failed                                |
| -                    | Infrastructure | `catalog.exporter_message.1`          | creating the message output directory failed                            |
| -                    | Infrastructure | `catalog.exporter_message.2`          | rendering a message MDX failed                                          |
| -                    | Infrastructure | `catalog.exporter_message.3`          | writing a message MDX file failed                                       |
| -                    | Infrastructure | `catalog.exporter_message.4`          | writing a message schema failed                                         |
| -                    | Infrastructure | `catalog.exporter_message.5`          | writing a message changelog failed                                      |
| -                    | Infrastructure | `catalog.exporter_new.1`              | creating the entity output directory failed                             |
| -                    | Infrastructure | `catalog.exporter_new.2`              | rendering an entity MDX failed                                          |
| -                    | Infrastructure | `catalog.exporter_new.2b`             | writing an entity MDX file failed                                       |
| -                    | Infrastructure | `catalog.exporter_new.3`              | creating the data product output directory failed                       |
| -                    | Infrastructure | `catalog.exporter_new.4`              | rendering a data product MDX failed                                     |
| -                    | Infrastructure | `catalog.exporter_new.5`              | creating the agent output directory failed                              |
| -                    | Infrastructure | `catalog.exporter_new.6`              | rendering an agent MDX failed                                           |
| -                    | Infrastructure | `catalog.exporter_resources.1`        | creating the channel output directory failed                            |
| -                    | Infrastructure | `catalog.exporter_resources.1b`       | rendering a channel MDX failed                                          |
| -                    | Infrastructure | `catalog.exporter_resources.2`        | creating the data store output directory failed                         |
| -                    | Infrastructure | `catalog.exporter_resources.2b`       | rendering a data store MDX failed                                       |
| -                    | Infrastructure | `catalog.exporter_resources_extra.1`  | creating the flow output directory failed                               |
| -                    | Infrastructure | `catalog.exporter_resources_extra.1b` | rendering a flow MDX failed                                             |
| -                    | Infrastructure | `catalog.exporter_resources_extra.2`  | creating the teams output directory failed                              |
| -                    | Infrastructure | `catalog.exporter_resources_extra.2b` | rendering a team MDX failed                                             |
| -                    | Infrastructure | `catalog.exporter_resources_extra.3`  | creating the users output directory failed                              |
| -                    | Infrastructure | `catalog.exporter_resources_extra.3b` | rendering a user MDX failed                                             |
| -                    | Infrastructure | `catalog.index_manifest.1`            | marshaling the catalog index manifest failed                            |
| -                    | Infrastructure | `catalog.reflect.1`                   | marshaling a schema to JSON failed                                      |
| -                    | Infrastructure | `catalog.reflect.2`                   | unmarshaling a schema to any failed                                     |
| -                    | Infrastructure | `catalog.registry.1`                  | adding a service to a domain in the registry failed                     |
| ErrCatalogValidation | Rejection      | `catalog.simple.validation_failed`    | the simple catalog failed validation                                    |
| -                    | Infrastructure | `catalog.writer.1`                    | creating the schema directory failed                                    |
| -                    | Infrastructure | `catalog.writer.2`                    | marshaling a schema failed                                              |
| -                    | Infrastructure | `catalog.writer.3`                    | creating the examples directory failed                                  |
| -                    | Infrastructure | `catalog.writer.3b`                   | marshaling an example failed                                            |
| -                    | Infrastructure | `catalog.writer.3c`                   | writing an example file failed                                          |
| -                    | Infrastructure | `catalog.writer.4`                    | writing the EventCatalog config failed                                  |
| -                    | Infrastructure | `catalog.writer.5`                    | marshaling package.json failed                                          |
| -                    | Infrastructure | `catalog.yaml.1`                      | unmarshaling JSON failed                                                |
| -                    | Infrastructure | `catalog.yaml.2`                      | marshaling YAML failed                                                  |

### cmd/cqrs-lint/v4

Manual claims (outside the generated region): minted with the errorfamily constructors, but these modules are not in the gate's GATED_MODULES table, so `scripts/check-error-taxonomy.sh` does not diff them yet. The Family column is taken from the constructor at each mint site. The trailing Meaning column is descriptive only; the Error column names the sentinel (or `-` for inline mints), as in the generated tables.

| Error                      | Family         | Code                                               | Meaning                                                    |
| -------------------------- | -------------- | -------------------------------------------------- | ---------------------------------------------------------- |
| errAbortClean              | Rejection      | `cqrs_lint.nothing_to_lint`                        | nothing to analyze; the run exits zero                     |
| errFindingsWithErrors      | Rejection      | `cqrs_lint.findings_with_errors`                   | error-severity findings were reported                      |
| errInvalidScope            | Rejection      | `cqrs_lint.invalid_scope`                          | --scope is neither workspace nor module                    |
| -                          | Rejection      | `cqrs_lint.invalid_scope_value`                    | the given --scope value is unknown                         |
| -                          | Rejection      | `cqrs_lint.invalid_min_confidence`                 | --min-confidence does not parse                            |
| errStaleSuppressions       | Rejection      | `cqrs_lint.stale_suppressions`                     | stale or unknown suppression directives were found         |
| -                          | Rejection      | `cqrs_lint.stale_suppressions_found`               | the suppression audit found stale or unknown directives    |
| -                          | Rejection      | `cqrs_lint.stale_suppressions_found_doctor`        | doctor reports stale or unknown suppression directives     |
| errSuppressionAudit        | Rejection      | `cqrs_lint.suppression_audit`                      | the suppression audit failed                               |
| -                          | Rejection      | `cqrs_lint.pruned_suppressions_still_live`         | a pruned suppression is still needed                       |
| -                          | Infrastructure | `cqrs_lint.load_packages`                          | loading the packages to lint failed                        |
| -                          | Infrastructure | `cqrs_lint.output_findings`                        | writing the findings report failed                         |
| -                          | Infrastructure | `cqrs_lint.resolve_path`                           | making the lint path absolute failed                       |
| -                          | Infrastructure | `cqrs_lint.suppression_audit_pipeline`             | the detector pipeline inside the suppression audit failed  |
| -                          | Infrastructure | `cqrs_lint.suppression_audit_prune_verify_rerun`   | the prune verification re-run failed                       |
| policy.Err                 | Rejection      | `cqrs_lint.policy_violation`                       | an owner-policy violation                                  |
| policy.ErrLocked           | Rejection      | `cqrs_lint.policy_locked`                          | a locked rule was disabled, waived, or demoted             |
| policy.ErrRefused          | Rejection      | `cqrs_lint.policy_refused`                         | a reason cites a reason class the owner refused            |
| -                          | Rejection      | `cqrs_lint.policy_refused_reason`                  | a disable or waiver reason matches a refused class         |
| -                          | Rejection      | `cqrs_lint.policy_waiver_not_locked`               | an owner waiver targets a rule that is not locked          |
| -                          | Rejection      | `cqrs_lint.policy_waiver_duplicate`                | a rule has more than one owner waiver                      |
| -                          | Rejection      | `cqrs_lint.policy_waiver_no_reason`                | an owner waiver carries no reason                          |
| -                          | Rejection      | `cqrs_lint.policy_waiver_bad_until`                | an owner waiver until-date does not parse                  |
| -                          | Rejection      | `cqrs_lint.policy_waiver_expired`                  | an owner waiver until-date lies in the past                |
| -                          | Rejection      | `cqrs_lint.policy_locked_disable`                  | a locked rule is disabled without an owner waiver          |
| -                          | Rejection      | `cqrs_lint.policy_waived_no_reason`                | a rule is disabled-reasons waived without a reason         |
| -                          | Rejection      | `cqrs_lint.policy_locked_demotion`                 | a locked rule is demoted to info                           |
| -                          | Rejection      | `cqrs_lint.policy_command_violations`              | the policy command found owner-policy violations           |
| -                          | Rejection      | `cqrs_lint.policy_command_violation_count`         | the violation count for one path                           |
| -                          | Rejection      | `cqrs_lint.policy_check_ancestor_violation`        | a violation reported against an ancestor directory config  |
| -                          | Orchestration  | `cqrs_lint.policy_check_violations`                | the policy check found violations in several configs       |
| -                          | Infrastructure | `cqrs_lint.policy_command_load_config`             | loading the policy command config failed                   |
| -                          | Infrastructure | `cqrs_lint.policy_command_render_json`             | rendering violations as JSON failed                        |
| -                          | Infrastructure | `cqrs_lint.policy_check_resolve_path`              | making the policy check path absolute failed               |
| -                          | Infrastructure | `cqrs_lint.policy_check_read_ancestor_config`      | reading an ancestor config failed                          |
| -                          | Rejection      | `cqrs_lint.tool_policy_load_project_policy`        | the tool policy loader cannot read the project policy      |
| -                          | Rejection      | `cqrs_lint.tool_policy_load_parent_configs`        | the tool policy loader cannot read the parent configs      |
| errUnknownPreset           | Rejection      | `cqrs_lint.unknown_preset`                         | an unknown preset name                                     |
| -                          | Rejection      | `cqrs_lint.config_unknown_preset`                  | .cqrs-lint.json names an unknown preset                    |
| -                          | Rejection      | `cqrs_lint.config_policy_violation`                | the project config violates the owner policy               |
| -                          | Rejection      | `cqrs_lint.config_read_failed`                     | reading the project config file failed                     |
| -                          | Rejection      | `cqrs_lint.config_parse_failed`                    | parsing the project config file failed                     |
| -                          | Rejection      | `cqrs_lint.config_invalid_scorecard_waivers`       | the config holds an invalid scorecard waiver               |
| -                          | Rejection      | `cqrs_lint.config_invalid_module_pins`             | the config holds an invalid scorecard module pin           |
| -                          | Rejection      | `cqrs_lint.config_dir_resolve_failed`              | making the rules config directory absolute failed          |
| ErrScorecardWaiver         | Rejection      | `cqrs_lint.waiver_invalid`                         | a scorecard waiver or module pin is invalid                |
| -                          | Rejection      | `cqrs_lint.waiver_empty_key`                       | a scorecard waiver key is empty                            |
| -                          | Rejection      | `cqrs_lint.waiver_duplicate_key`                   | a scorecard waiver key is declared twice                   |
| -                          | Rejection      | `cqrs_lint.waiver_unknown_module_key`              | a scorecard waiver key names an unscored module            |
| -                          | Rejection      | `cqrs_lint.waiver_no_reason`                       | a scorecard waiver carries no reason                       |
| -                          | Rejection      | `cqrs_lint.scorecard_pin_unknown_module_key`       | a module pin names an unscored module                      |
| -                          | Rejection      | `cqrs_lint.scorecard_pin_false_unsupported`        | a module pin is set to false, which is unsupported         |
| -                          | Rejection      | `cqrs_lint.scorecard_policy_violation`             | the scorecard settings violate the owner policy            |
| -                          | Orchestration  | `cqrs_lint.scorecard_policy_violations`            | the scorecard policy check found several violations        |
| errScorecardBelowThreshold | Rejection      | `cqrs_lint.scorecard_command_below_threshold`      | the scorecard coverage is below the threshold              |
| -                          | Infrastructure | `cqrs_lint.scorecard_command_load_packages`        | the scorecard command cannot load the packages             |
| -                          | Rejection      | `cqrs_lint.scorecard_command_preset`               | the scorecard preset cannot be resolved                    |
| -                          | Rejection      | `cqrs_lint.scorecard_command_test_imports`         | the test imports cannot be collected                       |
| -                          | Rejection      | `cqrs_lint.scorecard_command_module_pins`          | the module pins in the config are invalid                  |
| -                          | Rejection      | `cqrs_lint.scorecard_command_module_pins_apply`    | the module pins cannot be applied                          |
| -                          | Rejection      | `cqrs_lint.scorecard_command_waivers`              | the scorecard waivers cannot be resolved                   |
| -                          | Rejection      | `cqrs_lint.scorecard_command_compute`              | the scorecard cannot be computed                           |
| -                          | Rejection      | `cqrs_lint.scorecard_command_render`               | the scorecard cannot be rendered                           |
| -                          | Rejection      | `cqrs_lint.scorecard_command_below_threshold_gate` | the threshold gate refuses a scorecard below the threshold |

## Default Classification

Errors that are not constructed via the taxonomy constructors (plain `errors.New`,
`fmt.Errorf` without `%w` into a family error) are classified as **Transient**
by default. This is a fail-open design: unknown infrastructure errors get
retried. However, it means **business-rule errors returned as plain errors will
be retried** — always use `errorfamily.NewRejection` for non-retryable errors.

## Design Principles

1. **Sentinel errors** in `errors.go` files — every module's errors are centralized
2. **Contextual wrapping** — `fmt.Errorf("operation %s: %w", name, err)` preserves classification
3. **No panics** — all errors are returned as values
4. **Consumer decides** — the library classifies, the consumer chooses the response strategy
5. **Codes are namespaced** — `module.subdomain.specific_error` format for uniqueness
