# Lineage and purge-log export

Lineage keeps one metadata row per message delivered to a sink: where the message came from, and a keyed hash
of its subject. It holds no body and no headers. Purge evidence is kept beside it, and can be exported to S3
before it expires.

Both are off unless the instance sets `DIM_LINEAGE_PATH`. The design and decisions are in
`design/WIRE_SPLIT_AGGREGATE_PURGELOG.md`.

## Settings

| Variable | Meaning | Default |
| --- | --- | --- |
| `DIM_LINEAGE_PATH` | Path of the lineage store (a local SQLite file, one per instance). Unset: lineage is off. | unset |
| `DIM_LINEAGE_DOMAIN` | Secret domain the subject-hash key is read from. Required with `DIM_LINEAGE_PATH`. | unset |
| `DIM_LINEAGE_KEY_SECRET` | Name of the secret holding the subject-hash key. Required with `DIM_LINEAGE_PATH`. | unset |
| `DIM_LINEAGE_RETENTION_DAYS` | How long a metadata row is kept under the `default` policy. | 30 |
| `DIM_LINEAGE_RETENTION_POLICIES` | Named windows for routes, as `name=days` pairs, for example `pci=365,short-term=7`. A route selects one with `retention_policy` or `retention_policy_expr`. | unset |
| `DIM_PURGE_LOG_S3_BUCKET` | Bucket that purge evidence is exported to. Setting it turns the export on. Requires `DIM_LINEAGE_PATH`. | unset |
| `DIM_PURGE_LOG_DOMAIN` | Secret domain the export credentials are read from. Required with the bucket. | unset |
| `DIM_PURGE_LOG_S3_SECRET` | Name of the secret holding the export credentials. Required with the bucket. | unset |
| `DIM_PURGE_LOG_S3_REGION` | Region of the bucket. | us-east-1 |
| `DIM_PURGE_LOG_S3_ENDPOINT` | S3-compatible endpoint for the export, such as LocalStack (`http://localhost:4566`). Unset means AWS. | unset |
| `DIM_PURGE_LOG_S3_PREFIX` | Key prefix for exported batches. | purge-log/ |
| `DIM_PURGE_LOG_RETENTION_DAYS` | How long purge evidence is kept before it is deleted. | 365 |

The daemon refuses to start, naming the setting, when a required setting is missing or a value is not valid.

## Secrets

The subject-hash key is a secret whose value is the key itself. The export credentials are a secret whose value
is JSON:

```json
{"access_key_id": "AKIA...", "secret_access_key": "..."}
```

Both are read through the secret provider in their domain, as the management API reads its token. The
credentials are never written to a file or a log.

## What is stored

- **Lineage row:** correlation ID, route, route version, contract version, retention policy, the subject's
  keyed hash (empty when the route has no `subject_id_expr`, or it yields nothing), ingest time and expiry.
- **Keyed hash:** HMAC-SHA256 of the subject ID under the key secret. The same subject always gives the same
  hash, so a purge by subject can find its rows. Without the key the hash cannot be reversed by trying candidate
  subject IDs. Rotating the key breaks that lookup, so rotation is a separate decision.
- **Purge evidence:** the purge event, with the subject ID as it was recorded.

A message delivered to several sinks gives one row: the store keeps the first write for a correlation ID.

## Export

When the bucket is set, the reaper looks for purge evidence that expires within the next seven days. Each such
event is written once, as one JSON line, in a batch of up to 1000 records or after five minutes,
to `<prefix><route>-<date>-<n>.jsonl`. The subject in an exported record is its keyed hash, not the subject ID.

An event is recorded as exported only after its batch uploads. A failed batch is retried on the next tick, and a
restart does not export an event that was already recorded. The export is at-least-once: if the daemon stops
after an upload succeeds but before the record is written, that batch can be exported again. The receiving side
should tolerate duplicates, keyed by `id`.

## Known limits

- **One store per instance.** Purge evidence is not shared between instances (decision A, to be revisited with
  clustered mode).
- **Manual purges use the same key.** `dimctl lineage purge --subject` matches and records the keyed hash, so it
  needs `DIM_LINEAGE_DOMAIN` and `DIM_LINEAGE_KEY_SECRET`. Purge events written before this change are hashed when
  the daemon starts.
- **A lineage write failure is logged, not retried.** The message is delivered, and its row is missing. The log
  line reads "record not kept", the same message used for records.
- **A route's policy name that is not configured keeps its rows for the `default` window**, and the daemon logs a
  warning once for that name. A typo therefore keeps rows for 30 days, not for the window the name was meant to
  give. A route whose `retention_policy_expr` does not give a string keeps nothing, and its record write is logged
  as not kept.
- **The management API refuses what a file is only warned about:** a `retention_policy` that is not configured, and
  any lineage key on an instance with no `DIM_LINEAGE_PATH`.

## Testing against LocalStack

The compose stack in `deploy/docker-compose.e2e.yml` runs LocalStack with S3 and Secrets Manager. Set
`DIM_LIVE_LOCALSTACK=http://localhost:4566` to run the live tests:

```bash
DIM_LIVE_LOCALSTACK=http://localhost:4566 go test ./internal/lineage ./internal/daemon -run LocalStack -v
```

They create their own buckets and secrets under unique names. Without the variable they are skipped.
