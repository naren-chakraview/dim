# 0003: What to do with unknown route keys

- **Status:** Accepted
- **Date recorded:** 2026-12-03
- **Date accepted:** 2026-12-05
- **Decided by:** the repository owner (gundu)
- **Related:** decision 0001 (listener split); the observability schema fix (PR #118, merged)

## Context

The route loader does not refuse keys it does not recognise inside a route. Two gaps combine:

1. **The loader drops unknown keys.** `LoadRouteConfigBytes` validates the typed `RouteSpec`
   struct, re-marshalled to JSON. Any key the struct has no field for is discarded before the
   schema sees it. A typo such as `retires:` in place of `retry:` loads with no error, and the retry
   policy silently does not apply.
2. **The schema does not refuse them either.** The `route` definition in
   `schemas/route.schema.json` has no `additionalProperties: false`. Even if the loader validated the
   raw document, unknown route keys would pass.

The observability block was fixed separately (PR #118): it is now checked against the raw document
and refuses unknown keys. Route keys have not been changed.

## What the repository's examples contain

A scan of `examples/**/*.yaml` (25 route blocks written as a mapping) found route-level keys that
the `RouteSpec` struct does not read. They load today and the keys do nothing:

| Key | Route blocks | Example | What it appears to intend |
|---|---|---|---|
| `sinks` | 3 | `examples/cluster/routes-cluster.yaml` (`process-orders`: `sinks: [output]`) | Per-route sink selection. The engine always writes a route's output to the sink named `output`. |
| `desc` | 4 | `examples/aggregator-example.yaml` (`aggregate-by-window`) | A human description. |
| `description` | 2 | `examples/fragments/route-aggressive-retry.yaml` (`payments-aggressive`) | A human description. |
| `lineage` | 2 | `examples/order-processing/order-processing.yaml` (`ingest-orders`) | Lineage settings. The loader ignores this block; `retention_policy` is read at route level, so the nested `lineage` block has no effect. |
| `version` | 2 | `examples/fragments/route-aggressive-retry.yaml` | A route version, which the loader computes itself from the route. |

Seven further example files use list-style `routes:` blocks. They were not checked by this scan, so
the count is a lower bound. (The count of six in the first scan was wrong; it is seven.)

The `sinks` case matters most. An author writing `sinks: [output]` expects per-route sink selection,
which the engine does not provide. Dropping the key hides that gap from the author.

## Options

**A. Keep silent drop.** No change. Cost: a typo in a route key has no effect and no error. The
`sinks` example misleads its reader.

**B. Warn on unknown route keys.** The loader logs a `[WARN]` naming the route and each unknown key,
and `dimd validate` prints the same warnings. Nothing is refused, so no current config breaks. Cost:
warnings are easy to ignore; the five keys above keep producing warnings until they are removed or
the engine supports them.

**C. Refuse unknown route keys.** Add `additionalProperties: false` to the route definition and
validate the raw route map, so an unknown key fails the load. Cost: every example with one of these
keys fails until it is fixed (13 key occurrences in 4 mapping-style example files, plus any in the 6 list-style files), and any production config with a
typo fails at startup. This is the behaviour the schema's own comment suggests the project wants.

**D. Warn now, refuse later.** Do B first, fix the examples in the same PR, then switch to C once no
repository example or known config has an unknown key. This gives the failure mode of C without
breaking anyone unannounced.

## Decision

Both questions are decided.

1. **Option D: warn now, refuse later.** The loader logs a `[WARN]` for each route key it does not
   read, naming the route and the key, and the route still loads. `dimctl validate` prints the same
   warnings, and the management API returns them in the route write's response. The schema does not
   refuse unknown route keys yet (`additionalProperties` is not set). The refusal switch is a separate,
   later change, made once the example sweep is clean.

   Owner's answer: "Option D is good".

2. **`sinks` is a real route key, optional and nullable.** A route that omits it delivers to the sink
   named `output`, as before. A route that sets it delivers its output to exactly the sinks it names,
   each of which must be defined under `sinks:`.

   Owner's answer: "yes, per route sink selection should exist. It can be null/nil".

The owner's answers settle the two questions. The rules below follow from them; they were decided in
the implementation, and each is listed so it can be changed:

- A name not defined under `sinks:` fails at file load, naming the route and the sink. Through the
  management API, the check happens when the route starts, as for an `error_path` target, because an
  API document cannot define sinks.
- `sinks: []` is refused. An empty list would deliver nowhere, and it is not read as "output".
- A sink named twice in one route is refused.
- A route's sinks cannot change while it runs. The change needs a restart, as an `error_path` change does.
- A sink's records (the `records:` block) are kept for the `output` sink only. A route that names other
  sinks keeps no records for them (see the open questions).
- A route whose `sinks:` holds inline sink definitions, not names, is not refused. The key is set aside
  with a `[WARN]`, and the route delivers to `output`, as it did before `sinks` was read.

## Owner's answers to the open questions (second round)

1. **Inline sink definitions.** "sinks can be nil and behavior defaults to what is happening now; open a
   new tracking item to make sure this decision can be revisited." Sinks may be unset, and behaviour
   defaults to today's (the route delivers to `output`). Inline definitions are set aside with a warning.
   Revisit: tracking issue #143.
2. **Route OpenLineage.** "they should" (a route should configure OpenLineage). The design is in
   `design/route-openlineage-design.md` (PR #144, design only). Nothing is implemented yet.
3. **List-style `routes:` files.** Not yet answered (see below).
4. **Records with fan-out.** "named sinks should keep records." The record keeper is attached to every
   sink a route delivers to. The record store keeps one record per route, schema and record ID, so a
   message delivered to two sinks is still one record.
5. **`error_path`.** "error_path should not be optional." A route without `error_path` is refused at
   load, with a message that names the route. The examples that lacked one were given one: `cluster`
   and `claim-check` got an `errors` sink, `splitter` and `order-processing` use the sink they already
   had for errors, and the two fragments target `errors`, which the importing file defines.

## Consequences

- Route keys the loader does not read produce a warning, so a typo such as `retires:` is no longer
  silent. Nothing that loaded before stops loading because of a warning.
- The examples were corrected: the route-level `desc`, `description` and `version` keys were removed
  from five files, since they had no effect. The two `lineage:` blocks in `order-processing.yaml` are
  not removed (see the open questions).
- A route that names `sinks:` now delivers to those sinks. Before this change, the key was ignored and
  the route delivered to `output`. A config that relied on that silent behaviour changes. The
  `cluster` example's `sinks: [output]` already matches the default, so its behaviour is unchanged.
- The route version hash includes `sinks` only when it is set. A route without `sinks` keeps the version
  it had, so lineage does not change for existing routes.
- The management API's route write response gains a `warnings` list, always present.

## Open questions

Each one below needs a decision before the hard refusal can be switched on.

1. **Inline sink definitions.** Decided for now (see the owner's answers). Revisit: #143.
2. **`lineage:` blocks.** Decided that routes should configure OpenLineage. Design: PR #144. The two
   `lineage:` blocks in `order-processing.yaml` stay until it is implemented.
3. **List-style `routes:` blocks.** Owner: "rewrite them". Three of the seven are rewritten in the mapping
   form: `M2_5_OBLIGATIONS_EXAMPLE.yaml`, `M2_7_STATIC_CONFORMANCE_EXAMPLE.yaml` and `sftp-ingestion.yaml`.
   They now validate (the first two with warnings, below). Four are not rewritten, because a faithful
   rewrite needs a decision the file itself does not make:
   - `database-source-example.yaml`: routes have a source and no steps. A route needs at least one step.
   - `database-sink-example.yaml`: routes have no source and no steps. A route cannot be written
     without choosing a source and steps.
   - `database-cdc-trigger-example.yaml`: routes have no steps.
   - `database-cdc-kafka-example.yaml`: uses the source type `database-cdc`, which the schema and the
     code do not have.
   Decisions needed: what each of these routes should do (a source and steps), or whether the file
   should describe connection settings only and drop its routes; and whether `database-cdc` should be
   a source type, or be mapped to an existing one.

   What the rewrite changed, so it can be reviewed: route lists became maps keyed by name; the route's
   `name`, `version` and `description` were dropped; inline sinks became top-level sinks; `sinks: []`
   was dropped (absent means output); each route's error path is set (a file sink named `errors` was
   added where a route had none). Comments inside the rewritten files were dropped with the rewrite,
   except the notes that were moved to the end of each file. The sftp route's `error_handling: pass`
   on its parse-json step has no equivalent in the step form, so a parse failure now goes to the error
   path; the file says so.

   The rewritten files surfaced two unread route keys, now on the known-pending list: `pbac:` in
   `M2_5` (and `auth: pbac`, which is not a schema value), and `contract:` in `M2_7`.
4. **Hard refusal.** Not yet. It waits for questions 2 and 3, and for the sweep to be clean.

## Sweep result at acceptance

- **Unknown route keys, mapping-style examples:** none, apart from the two pending `lineage:` blocks
  and the two inline-sink fragments, which are listed as open questions. `TestExamplesIntroduceNoUnknownRouteKeys`
  pins this.
- **List-style examples:** seven files, not checked (open question 3).
- **Routes missing `error_path`:** none now (decision 5). Examples that lacked one were given one.
- **Other validation failures:** most examples fail validation for reasons outside this decision (duplicate keys, a `sources:` null, the `$params` fragments). Their exit codes are the same as
  before this change. `examples/cluster/routes-cluster.yaml` validates once an `error_path` is added,
  and `sinks: - output` loads (checked on a temporary copy; the file in the repository is unchanged).

## Tests that pin this decision

Config (`internal/config`):
- `TestUnknownRouteKeyWarnsAndStillLoads`, `TestUnknownRouteKeyIsLoggedFromAFile`, `TestKnownRouteKeysDoNotWarn`
- `TestRouteSinksAreRead`, `TestRouteNamingUndefinedSinkFailsAtLoad`, `TestEmptySinksListIsRefused`,
  `TestDuplicateSinkIsRefused`, `TestSinksLeftOutOfVersionWhenUnset`
- `TestInlineSinkDefinitionsAreSetAsideWithAWarning`
- `TestRouteWithoutErrorPathIsRefused`
- `TestExamplesIntroduceNoUnknownRouteKeys` (the sweep, with the pending questions as an allowlist)

Factory (`internal/factory`):
- `TestRouteWithSinksDeliversToEachNamedSink`, `TestRouteWithoutSinksDeliversToOutput`,
  `TestSingleRouteWithSinksDeliversToEachNamedSink`, `TestAddRouteRefusesASinkThatIsNotRunning`, `TestRouteWithSinksKeepsRecords`

Daemon (`internal/daemon`):
- `TestTakeoverRefusesAChangeOfSinks`

Management (`internal/management`, live database):
- `TestValidateRouteReturnsTheUnknownKeyWarning`, `TestRouteWithoutWarningsCarriesAnEmptyList`
- `TestRESTRouteWriteReturnsTheWarningInItsBody`, `TestMCPRouteWriteReturnsTheWarning`

