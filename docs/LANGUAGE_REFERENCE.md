# dim — Language Reference

Complete reference for the dim configuration language.

---

## Configuration Structure

Every dim route file follows this structure:

```yaml
version: 1                    # Config format version

imports:                      # Optional: load fragments from other files
  - fragments.yaml

fragments:                    # Optional: reusable configuration blocks
  kafka-config:
    type: kafka
    # ...

functions:                    # Optional: register custom functions
  myFunction: { type: plugin, runtime: go, ref: plugins/my_function }

sources:                      # Required: message inputs
  <name>:
    type: http|file|kafka|amqp|s3|sftp|database|csv|database-cdc
    # type-specific config

sinks:                        # Required: message outputs
  <name>:
    type: file|http|kafka|amqp|s3|sftp|database|csv
    # type-specific config

routes:                       # Required: pipelines
  <name>:
    from: <source-name>
    auth: <auth-spec>
    error_path: <error-config>
    steps: [<step>, ...]
    sinks: [<sink-name>, ...]
    lineage: <lineage-config>  # Optional
```

---

## Top-Level Fields

### `version: integer`
Config format version. Currently `1`.

```yaml
version: 1
```

### `imports: [string]`
Load reusable fragments from other YAML files (relative to current file).

```yaml
imports:
  - ./fragments.yaml
  - ./adapters/kafka.yaml
  - ../shared/retention-policies.yaml
```

### `fragments: {string: object}`
Define reusable configuration blocks (used with YAML anchors & aliases).

```yaml
fragments:
  standard-retry:
    max_attempts: 3
    backoff_ms: 1000
  
  pii-sink:
    type: file
    path: ./output/pii.jsonl
```

Use in routes:
```yaml
routes:
  my-route:
    error_path:
      retry:
        <<: $fragments.standard-retry  # Merge fragment
    sinks:
      - $fragments.pii-sink            # Reference fragment
```

### `functions: {string: function-def}`
Register custom functions for use in expressions.

```yaml
functions:
  normalizePhone:
    type: plugin
    runtime: go
    ref: plugins/normalize_phone
  
  scoreRisk:
    type: wasm
    ref: plugins/risk_score.wasm
```

Use in expressions:
```yaml
- translate:
    expr: "{ phone: $normalizePhone(body.phone), risk: $scoreRisk(body) }"
```

---

## Sources

### HTTP Source

```yaml
sources:
  api:
    type: http
    port: 8080                    # default: 8080
    path: /message                # default: /message
    health_check_path: /health    # default: /health
```

Receives POST requests with JSON body.

### File Source

```yaml
sources:
  raw-data:
    type: file
    directory: ./input/           # Required: poll this directory
    pattern: "*.json"             # default: *
    poll_interval_seconds: 5      # default: 5
    deduplicate: true             # default: true (use LastModified)
```

Polls directory for new files, reads each as a message.

### Kafka Source

```yaml
sources:
  events:
    type: kafka
    brokers:                      # Required
      - kafka-1.example.com:9092
      - kafka-2.example.com:9092
    topic: my-topic               # Required
    group: my-consumer-group      # Required
    from_beginning: false         # default: false
    security:
      protocol: sasl_ssl          # optional: none, ssl, sasl_ssl
      sasl_mechanism: PLAIN       # optional: PLAIN, SCRAM-SHA-256
      sasl_username: $SECRET:KAFKA_USER
      sasl_password: $SECRET:KAFKA_PASS
```

### AMQP Source

```yaml
sources:
  queue-events:
    type: amqp
    url: amqp://guest:guest@localhost:5672/   # Required
    queue: my-queue               # Required
    auto_ack: true                # default: true (auto-acknowledge)
```

### S3 Source

```yaml
sources:
  s3-data:
    type: s3
    region: us-east-1             # Required
    bucket: my-bucket             # Required
    prefix: data/                 # optional: key prefix filter
    poll_interval_seconds: 60     # default: 60
    delete_after_read: false      # default: false
```

### SFTP Source

```yaml
sources:
  sftp-upload:
    type: sftp
    host: sftp.example.com        # Required
    port: 22                      # default: 22
    username: $SECRET:SFTP_USER
    password: $SECRET:SFTP_PASS
    # OR use key authentication:
    private_key_path: ~/.ssh/id_rsa
    directory: /uploads/          # default: /
    pattern: "*.csv"              # default: *
    poll_interval_seconds: 10     # default: 10
```

### Database Source

```yaml
sources:
  db-events:
    type: database
    connection: postgresql://user:pass@localhost/mydb  # Required
    
    # Option 1: Polling query
    query: |
      SELECT id, event_type, payload
      FROM events
      WHERE created_at > $last_watermark
      ORDER BY created_at ASC
    watermark_column: created_at  # Track progress with this column
    poll_interval_seconds: 5
    
    # Option 2: Log-based CDC (Kafka)
    # kafka_brokers: [kafka:9092]
    # cdc_topic: mysql.events
    # cdc_format: debezium    # or: maxwell
    
    # Option 3: Trigger-based CDC (with watermark)
    # trigger_table: events_changelog
    # watermark_column: id
    # poll_interval_seconds: 1
```

---

### CSV Source

```yaml
sources:
  users-in:
    type: csv
    path: ./input/users.csv        # Required: file path
    config:
      schedule: 10s                # default: 5s; how often to look for new rows
```

Reads a CSV file. The first row is the header. Each data row becomes one message whose body is an
object keyed by the header names, with the cells as strings. A row with a different number of cells
than the header is held (and logged) until it is complete. Rows added to the file later are read on
the next poll.

The read position is kept in memory: a restart reads the file again from the top.

### Change Data Capture Source

Reads changes from a database. The `config.mode` picks the source:

- `log-based`: a Kafka topic of Debezium or Maxwell events.
- `trigger-based`: a changelog table that database triggers write, polled by `changed_at`.

```yaml
sources:
  users-cdc:
    type: database-cdc
    config:
      mode: log-based
      brokers: [kafka:9092]
      topic: debezium.public.users
      consumer_group: dim-users-cdc
      cdc_format: debezium         # debezium (default) or maxwell
      start_offset: latest         # latest (default) or earliest
  users-changelog:
    type: database-cdc
    config:
      mode: trigger-based
      driver: postgres
      dsn: ${SECRET:USERS_DB_DSN}
      changelog_table: dim_cdc_changelog
      watermark_column: changed_at
      watermark_type: timestamp
      initial_watermark: "2026-01-01T00:00:00Z"
      schedule: 30s
```

Each message's body has `table`, `operation` and the row images `before` and `after` (objects).
A Debezium or Maxwell event is read in its flat form: a topic that wraps the event in a
`schema`/`payload` envelope is not read. The position is kept in memory; a restart reads from the
start offset again (`earliest`), or from `initial_watermark`.

Each change is one message. Steps see the change under `body`, for example `body.after`.

## Sinks

### File Sink

```yaml
sinks:
  output:
    type: file
    path: ./output/messages.jsonl  # Required: file path
```

Writes each message as one JSON line (JSONL). For CSV, use the `csv` sink.

### CSV Sink

```yaml
sinks:
  orders-out:
    type: csv
    path: ./output/orders.csv      # Required: file path (created if missing)
```

Writes one CSV row per message. The columns are the keys of the first message's body, in sorted
order, and the first row is the header. If the file already has a header, that header is used.

A message whose body is not an object, or whose fields are not exactly the columns, is refused and
goes to its route's error path. It is never written with blanks or with columns dropped. Nested
objects and arrays are written as JSON text; null is an empty cell.

### HTTP Sink

```yaml
sinks:
  webhook:
    type: http
    url: https://api.example.com/events  # Required
    method: POST                   # default: POST
    headers:
      Authorization: "Bearer $SECRET:API_TOKEN"
      X-Custom-Header: "value"
    timeout_seconds: 30            # default: 30
    retry_on_status: [408, 429, 500, 502, 503]  # default: [500, 502, 503]
```

### Kafka Sink

```yaml
sinks:
  events:
    type: kafka
    brokers:
      - kafka-1.example.com:9092
      - kafka-2.example.com:9092
    topic: processed-events        # Required
    key_expr: "$.customer_id"      # optional: JSONata expr for partition key
    compression: snappy            # optional: none, gzip, snappy, lz4
    acks: all                       # optional: 0, 1, all (default: 1)
    security:
      protocol: sasl_ssl
      sasl_mechanism: PLAIN
      sasl_username: $SECRET:KAFKA_USER
      sasl_password: $SECRET:KAFKA_PASS
```

### AMQP Sink

```yaml
sinks:
  events-queue:
    type: amqp
    url: amqp://guest:guest@localhost:5672/
    exchange: events               # optional: exchange to publish to
    routing_key: process.*         # optional: routing key template
    queue: my-queue                # optional: queue name (auto-create if needed)
    durable: true                  # optional: durable queue
```

### S3 Sink

```yaml
sinks:
  archive:
    type: s3
    region: us-east-1              # Required
    bucket: my-bucket              # Required
    prefix: archive/               # optional: key prefix
    key_expr: "$.timestamp + '-' + $.id"  # optional: JSONata for key
    format: jsonl                  # default: jsonl (also: json, csv)
    storage_class: STANDARD_IA     # optional: S3 storage class
```

### SFTP Sink

```yaml
sinks:
  remote-archive:
    type: sftp
    host: sftp.example.com         # Required
    port: 22
    username: $SECRET:SFTP_USER
    password: $SECRET:SFTP_PASS
    private_key_path: ~/.ssh/id_rsa
    directory: /archive/           # default: /
    filename_expr: "$.date + '-' + $.id"  # JSONata for filename
```

### Database Sink

```yaml
sinks:
  postgres-db:
    type: database
    connection: postgresql://user:pass@localhost/mydb  # Required
    table: events                  # Required
    mode: upsert                   # default: insert (or: upsert)
    id_column: id                  # for upsert: column that identifies row
    on_conflict: update            # for upsert: update or ignore
    mapping:                        # optional: column mappings
      id: $.id
      event_type: $.type
      payload: $string(body)
      timestamp: $now()
```

---

## Routes

### Route Structure

```yaml
routes:
  <route-name>:
    from: <source-name>           # Required
    auth: <auth-spec>             # Required
    error_path:                   # Required
      target: <sink-name>
      retry: <retry-config>
    steps: [<step>, ...]          # Required
    sinks: [<sink-name>, ...]     # Optional: names of sinks under sinks:
```

`sinks` names the sinks the route's output goes to. Each name must be defined under `sinks:`, or the
file fails to load. Omit it and output goes to the sink named `output`, as it always has. An empty
list is refused, and a sink named twice is refused. Changing a running route's sinks needs a restart.

Any other route key is not read. The loader logs a `[WARN]` naming the route and the key, and the
route still loads. See `docs/decisions/0003-unknown-route-keys.md`.

### Authentication

#### No Auth
```yaml
auth: none
```

#### Role-Based Access Control (RBAC)

```yaml
auth:
  mode: rbac
  allowRoles:
    - admin
    - processor
  denyRoles:
    - guest
```

The principal's roles come from JWT claims (decoded from `Authorization: Bearer <token>` header).

#### Attribute-Based Access Control (ABAC)

```yaml
auth:
  mode: abac
  policy: 'principal.department = "payments" AND body.amount < 1000'
```

Expression evaluated with access to:
- `principal.subject` — user ID
- `principal.roles` — array of roles
- `principal.attributes` — custom attributes from JWT
- `body` — message body
- `$now()` — current timestamp

#### Policy Decision Point (PDP)

```yaml
auth:
  mode: pdp
  endpoint: http://opa.example.com/v1/data/policy/allow
  request_template: |
    {
      "principal": principal,
      "action": "process",
      "resource": body,
      "obligations": true
    }
```

---

## Steps

Each step is one key (its type) with a body. A key the step does not know, or a stray key beside the type, is refused when the route loads, and the error names it. `desc` is allowed inside any step body as documentation and has no effect.

### filter

Keep or drop messages based on a condition.

```yaml
- filter:
    expr: "amount > 0 AND status != 'cancelled'"
```

If expression evaluates to `false`, message is dropped (sent to error_path).

### translate

Transform message shape using JSONata.

```yaml
- translate:
    expr: "{
      id: $.message_id,
      value: $.amount * 1.1,
      timestamp: $now(),
      tags: $.labels ? $.labels : []
    }"
```

### route

Content-based routing — send to different sinks based on message content.

```yaml
- route:
    cases:
      - when: 'type = "payment"'
        target: payments-sink
      - when: 'type = "refund"'
        target: refunds-sink
      - when: 'type = "dispute"'
        target: disputes-sink
    default: other-sink
```

### authorize

Enforce authorization and optionally apply obligations (field redaction, etc.).

```yaml
- authorize:
    mode: rbac
    allowRoles: [admin, analyst]
    pdp_endpoint: http://opa.example.com/v1/data/policy/allow  # optional
```

If authorized, messages continue. If denied, sent to error_path.

Obligations from PDP (e.g., `redact_fields`) are applied to messages.

### idempotent

Deduplicate messages based on an ID.

```yaml
- idempotent:
    id_expr: "$.transaction_id"   # JSONata to extract unique ID
    ttl_minutes: 1440             # How long to track (24 hours)
```

Duplicate messages (same ID within TTL) are dropped.

### split

Turn one message into one message per element of an array. Each element continues through the rest of the route, in array order.

```yaml
- split:
    expr: |                        # Required: JSONata producing the array
      [body.line_items.{
        "order_id": $$.body.order_id,
        "sku": sku,
        "line_total": qty * price
      }]
    output_expr: "body.sku"        # Optional: transform each element (its context is the element as body)
    on_non_array: error_path       # error_path (default) or skip
```

- Wrap the expression in `[ ]` when it maps over an array. A path that maps a one-element array gives a single value, which JSONata does not present as an array; the brackets keep it an array.
- Inside a mapping, `$$` is the whole message context (`$$.body`, `$$.headers`, `$$.metadata`).
- An empty array gives zero outputs. A missing field is a non-array: it goes to the error path, or is skipped with `on_non_array: skip`. The step tells the two apart by reading the source path (`body.line_items`), since JSONata reports both as no value. An expression with no plain source path cannot make this distinction; its empty result gives zero outputs.
- Children get IDs `<parent>#<index>` and carry the parent's correlation ID, so each can be traced back to its input.

Example: `examples/splitter-example.yaml`.

### aggregate

Hold messages that share a correlation key until the group completes, then emit one message for the group.

```yaml
- aggregate:
    correlation_key: order_id      # Required: JSONata evaluated against the message body
    completion_strategy: count     # count or time_window
    count: 10                      # count: complete at this many messages
    timeout_ms: 30000              # count: REQUIRED, complete a group that never fills (at least 100)
    output_expr: "{...}"           # Optional: transform the group's output body. Must give an object
    on_null_correlation: error_path
```

```yaml
- aggregate:
    correlation_key: order_id
    completion_strategy: time_window
    window_ms: 5000                # REQUIRED: each group completes this long after its first message
    max_messages: 100              # Optional early completion (default 1000)
```

- A `count` aggregate without `timeout_ms` is refused when the route loads. Every group has a bound (decision D2.2, `docs/decisions/0004-aggregate-count-requires-timeout.md`).
- The group's output body has `messages` (each `{body, headers}`), `correlation_key`, `count`, `first_ingested`, `last_ingested` and `completion_trigger`. A later step reads them with `body.*`.
- The output's correlation ID is `<key>@<unix-nanoseconds>`, and its metadata lists the member correlation IDs.
- **Groups are held in memory.** A restart loses them and does not redeliver their messages (decision D2.1).

Example: `examples/aggregator-example.yaml`.

---

## Error Path

Where to send failed/invalid messages.

```yaml
error_path:
  target: dead-letter-sink      # Required: sink for errors
  retry:                         # Optional: retry config
    max_attempts: 3
    backoff_ms: 1000
```

### Retry Configuration

```yaml
retry:
  max_attempts: 3               # Total attempts (including first)
  backoff_ms: 1000              # Initial backoff, doubled each retry
  max_backoff_ms: 30000         # Cap on backoff
```

Retry sequence: attempt 1 (fails) → wait 1s → attempt 2 (fails) → wait 2s → attempt 3 (fails) → deadletter

---

## OpenLineage

A route can publish its delivered messages as OpenLineage run events to a Marquez server. Export is off unless the route enables it.

```yaml
routes:
  ingest-orders:
    from: orders-api
    error_path:
      target: orders-dlq
    openlineage:
      enabled: true
      marquez_url: http://localhost:5000     # required when enabled: an absolute http or https URL
      on_export_failure: lineage-export-dlq  # optional; a sink defined under sinks:
      batch_size: 100                        # optional; at least 1; default 100
      flush_interval_ms: 5000                # optional; at least 1; default 5000
```

- A delivered message produces a `COMPLETE` event, and a message sent to `error_path` produces a `FAIL` event.
- Events carry route names, dataset names, and schema field names and types. They carry no message body, header, or field value.
- The job namespace is `DIMD_INSTANCE_ID` (`dim` when unset), so two instances of a route can be told apart.
- Deliveries of one message to several sinks are one event, with a run's sinks as outputs. A run that does not reach all its sinks within `flush_interval_ms` is sent with the sinks it reached.
- A message on a route's error path is a `FAIL` event with the error sink as its output.
- `on_export_failure` receives events the export could not send, as messages. Without it, a failed export is logged and dropped. The route keeps delivering either way.
- Unknown keys inside the block are refused. A `lineage:` key is refused too; the block is a top-level route key.

See `design/route-openlineage-design.md` and `design/route-openlineage-requirements.md`.

## Kept records

A route with a `records` block keeps every message it delivers in the instance database, for the days it names.

```yaml
records:
  retention_days: 400        # required; 1 to 106751
contracts:
  - id: bill.v1              # the first contract's ID is the name the records are kept under
    version: 1.0.0
    strict: true
    schema: { ... }          # the shipped schemas/canonical/bill.v1.schema.json
steps:
  - translate: { expr: "..." }
  - contract: { id: bill.v1 }   # after the last step that changes the record
```

- **Under a canonical name** (`schemas/canonical/`), the records must be checked against that contract,
  strictly, before they are kept. A route that does not do so, as above, is refused with the reason. After the
  contract step, only `filter`, `route`, `wiretap`, `idempotent`, `contract`, and `authorize` in `rbac` or
  `abac` mode may follow. See `docs/decisions/0008-kept-records-are-checked.md`.
- **Under another name, or with no contract,** records are kept as delivered. The record totals do not read them.
- A message that failed is not kept, also when `error_path` targets a sink the route delivers to.
- Without `DIM_DATABASE_URL` nothing is kept, and the daemon logs a warning.

## Lineage & Retention

Optional lineage configuration (audit trail and retention policies).

```yaml
# Top-level keys of the route. A lineage: key is refused: its settings are not nested under one (see decision 0007).
retention_policy: pci                  # A named window, below. Or use retention_policy_expr, not both.
# retention_policy_expr: 'body.card_number ? "pci" : "default"'   # The name is chosen per message
subject_id_expr: 'principal.subject'   # Who the message was for. Context: body, headers, principal.subject
```

- **`subject_id_expr`** gives the subject of each lineage row. The daemon stores only a keyed hash of it (see `docs/lineage-and-purge-log.md`).
- **`retention_policy`** names the window a row is kept for. The daemon sets the windows: `default` is `DIM_LINEAGE_RETENTION_DAYS` (30 unless set), and other names come from `DIM_LINEAGE_RETENTION_POLICIES`, for example `pci=365`.
- **`retention_policy_expr`** gives that name for each message. Its context is the same as `subject_id_expr`: `body`, `headers` and `principal.subject`. It must yield a string. A route cannot set both keys.
- A name that is not configured keeps the row for the `default` window, with a warning. The management API refuses such a `retention_policy`, and any of these keys when the instance keeps no lineage. See `docs/lineage-and-purge-log.md`.
- Purge evidence export to S3 is configured for the daemon, not per route. See `docs/lineage-and-purge-log.md`.

---

## Expressions (JSONata)

All `expr` fields use [JSONata](https://jsonata.org/).

### Basic Syntax

```jsonata
// Access fields
$.name                          // root.name
$.user.email                    // root.user.email
$.items[0]                      // first item in array

// Arithmetic
$.amount * 1.1
$.total + $.tax

// String operations
$uppercase($.name)
$lowercase($.email)
$substring($.text, 0, 10)
$join($.tags, ", ")

// Conditionals
$.status = "active" ? "yes" : "no"
$.amount > 100 ? "high" : "low"

// Arrays
$.items[*]                      // all items
$.items[$.quantity > 0]         # items where quantity > 0
$.items.($.price * $.qty)       # price * qty for each

// Comparisons
$status = "active"
$.amount > 100
$.tags[*] = "urgent"

// Logical operators
$.status = "active" AND $.amount > 0
$.type = "payment" OR $.type = "refund"
NOT $.cancelled

// Dates
$now()                          # current timestamp
$fromISO8601($.date_string)    # parse ISO 8601
```

### Function Calls

```jsonata
// Built-in functions
$length($.items)
$count($.items)
$sum($.items.price)
$avg($.items.amount)
$min($.items.amount)
$max($.items.amount)

// String functions
$uppercase($.name)
$lowercase($.email)
$contains($.email, "@")
$split($.csv, ",")
$join($.items.name, ", ")
$trim($.text)

// Date functions
$now()                          # ISO 8601 timestamp
$fromISO8601($.date)
$toISO8601($.timestamp)

// Type functions
$type($.value)                  # "string", "number", "array", etc.
$string($.value)                # convert to string
$number($.value)                # convert to number

// Custom functions (if registered)
$normalizePhone($.phone)
$scoreRisk($.customer)
```

### Variables

In expressions, you have access to:

- `$.field` — Message body fields
- `principal.subject` — User ID (from JWT)
- `principal.roles` — User roles array (from JWT)
- `principal.attributes` — Custom JWT claims
- `$now()` — Current timestamp
- `$SECRET:NAME` — Secret values (from environment or secure store)
- `$PARAM:NAME` — Fragment parameters (Phase 2: M2.4)

### Secrets and Parameters

```yaml
steps:
  - translate:
      expr: "{
        secret_key: $SECRET:API_KEY,
        default_param: $PARAM:retry_count
      }"
```

Secrets never appear in logs or traces.

---

## Secrets and Configuration

### Secret References

Use `$SECRET:NAME` in any string field:

```yaml
sources:
  kafka:
    type: kafka
    brokers: [kafka:9092]
    security:
      sasl_username: $SECRET:KAFKA_USER
      sasl_password: $SECRET:KAFKA_PASS
```

Secrets come from environment variables or a secure secrets store.

### Fragment Parameters (Phase 2)

Use `$PARAM:NAME` for configurable parameters:

```yaml
fragments:
  retry-policy:
    max_attempts: $PARAM:max_attempts
    backoff_ms: $PARAM:backoff_ms

routes:
  quick-retry:
    error_path:
      retry:
        <<: $fragments.retry-policy
        # params come from route-level or fragment-level defaults
```

Override at route level or with CLI:

```bash
./dimctl run config.yaml --param max_attempts=5 --param backoff_ms=500
```

---

## Data Types

dim supports these JSON types:

| Type | Example | Use |
|---|---|---|
| string | `"hello"` | Text, names, IDs |
| number | `123`, `45.67` | Amounts, counts |
| boolean | `true`, `false` | Flags, conditions |
| null | `null` | Absence of value |
| array | `[1, 2, 3]`, `["a", "b"]` | Lists, groups |
| object | `{"id": 123}` | Structured data |

### Null Handling

```yaml
# Optional fields
optional_field: null

# Default values in expressions
$.field ? $.field : "default"
```

---

## Comments

Use `#` for comments (YAML standard):

```yaml
sources:
  api:
    type: http
    # This endpoint handles order events
    port: 8080

routes:
  process-orders:
    from: api
    # Require admin role for sensitive operations
    auth:
      mode: rbac
      allowRoles: [admin]
    steps: [...]
```

---

## Validation

Validate a route file before running:

```bash
./dimctl validate my-route.yaml
```

This checks:
- YAML syntax
- Required fields
- Valid field names and types
- Source and sink existence
- Expression syntax (JSONata)
- Schema conformance

---

## See Also

- [docs/GETTING_STARTED.md](GETTING_STARTED.md) — Quick start guide
- [docs/USE_CASES.md](USE_CASES.md) — Real-world examples
- [docs/CLI_REFERENCE.md](CLI_REFERENCE.md) — Command reference
- [JSONata Documentation](https://docs.jsonata.org/)
- [OKF.md](../OKF.md) — Architectural decisions and patterns
