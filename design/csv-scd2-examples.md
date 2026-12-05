# CSV file format, CDC source and SCD Type 2 output for the examples

**Status:** proposed; awaiting the owner's answers to the questions at the end.
**Context:** decision 0003, open question 3 ("rewrite them"). Four list-style example files cannot be
rewritten yet: `database-source-example.yaml`, `database-sink-example.yaml`,
`database-cdc-trigger-example.yaml`, `database-cdc-kafka-example.yaml`.

## What the owner asked for

1. The source and sink examples use a simple CSV source and a CSV sink, with pass-through steps.
2. The CDC examples use Debezium, if a Debezium source type exists.
3. The CDC steps emit SCD Type 2 records to a CSV sink.

## What exists today (checked in the code on master)

- **CSV: not supported.** The file sink writes each message as one JSON line (`file_sink.go`: `json.Marshal`
  of the whole message). The schema's source and sink types are `http, file, sftp, s3, kafka, amqp,
  database, rest` and `http, file, s3, kafka, amqp, database`. No format option exists on the file
  adapters.
- **Debezium: no route-level source type.** `internal/adapters/database/cdc_kafka.go` has a log-based
  CDC source that parses Debezium and Maxwell envelopes. The factory does not build it: there is no
  `database-cdc` case in `internal/factory/sources.go`, and the schema does not list it. A route cannot
  use it.
- **SCD Type 2: not supported.** No step type or sink does it.
- **Kafka source: supported.** `kafka` is buildable, with `brokers`, `topic` and `group_id`.

## Proposal

### 1. CSV on the file adapters

- Add `format: csv` (and `format: jsonl`, the default) to the `file` source and sink.
- File sink with `format: csv`: one row per message. The columns are the keys of the body's top-level
  object, in the order given by `columns:` (required for CSV, so the header never changes silently).
  A message whose body is not an object, or that lacks a listed column, is refused to the error path,
  not written with blanks.
- File source with `format: csv`: a header row names the columns; each row becomes a message whose
  body is an object keyed by those columns. Values stay strings; typing is a translate step's job.
- The message envelope (metadata, headers) is not written to CSV. JSONL keeps it.

### 2. Debezium: wire the existing adapter

- Add a `database-cdc` source type that builds `cdc_kafka.go`, with `format: debezium` (or `maxwell`).
  The schema enum and `BuildableSourceTypes` get the new type.
- The envelope is unwrapped by the adapter, so a route's first step sees the row (`after`), the operation
  (`op`) and the change time (`ts_ms`) as body fields.
- Fallback without this change: a `kafka` source plus translate steps can read the Debezium JSON
  envelope (`payload.after`, `payload.op`), so the example works today with no code change.

### 3. SCD Type 2

Three options. Each produces the same columns: `business_key`, the attributes, `valid_from`,
`valid_to` (null for the current row), `is_current`.

- **A. Change rows (no state).** A translate step emits one row per change, with `valid_from` set to the
  change time, `valid_to` null and `is_current` true. Earlier versions are not closed, so this is an
  append-only history, not SCD2 proper. Needs no new code.
- **B. Close rows at read time.** Keep the change rows (as A) and compute `valid_to` and `is_current`
  when the history is read. dim already keeps records per route (`list_records`), so the history is in
  place. The CSV is then a snapshot of the change rows, and the SCD2 view is a query. Needs no new
  step, but the CSV file itself is not SCD2 until someone runs the query.
- **C. Stateful SCD2 step.** A new step keeps the latest version per business key (in the records
  store), closes the previous row (sets its `valid_to`, `is_current` false) and emits both. This is
  real SCD2 in the file, but it is a new step with its own state, retention and restart rules. It is the
  largest of the three.

## Questions for the owner

1. **CSV format.** Add `format: csv` to the file source and sink, as above (proposed), or a separate `csv`
   adapter?
2. **Debezium.** Wire the existing `cdc_kafka.go` as a `database-cdc` source (proposed), or use `kafka` plus
   translate steps in the example for now?
3. **SCD Type 2.** Option A, B or C? Recommended: A now, for the examples, labelled as change history
   (the file says so), with C as a feature after this. B only if the history is read through the records
   API rather than the CSV.
4. **CSV sink columns.** `columns:` required (proposed), or taken from the first message?

## Not decided here

- Retention and restart rules for the state in option C.
- CSV quoting beyond RFC 4180 defaults.
