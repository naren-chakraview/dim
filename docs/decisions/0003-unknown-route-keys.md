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

These are not decided here. Each one needs a decision before the hard refusal can be switched on.

1. **Inline sink definitions in routes.** Seven list-style files and two fragments write `sinks:` as a
   list of objects (`name`, `type`, `config`). Should a route be able to define its sink inline, or should
   those documents be rewritten to name sinks defined at the top level?
2. **`lineage:` blocks.** `examples/order-processing/order-processing.yaml` gives two routes a `lineage:`
   block with OpenLineage settings (`openlineage`, `on_export_failure`). The loader reads no route key that
   configures OpenLineage, although `internal/lineage` has an emitter. Should a route configure OpenLineage,
   or should the block be removed?
3. **List-style `routes:` blocks.** Seven example files use a list of routes with `name:`, `sources:`,
   `version:` and inline sinks. The loader refuses them at its typed parse, so their keys never reach the
   key check, and their warnings do not fire. They should be rewritten in the mapping form, or the format
   should be supported.
4. **Records with fan-out.** A route with `records:` that names sinks other than `output` keeps no
   records for those sinks. Should each named sink keep records, or should records follow only `output`?
5. **`error_path` is required by the schema, but optional in code.** A route without `error_path` fails
   schema validation (the struct marshals the missing value as `null`). This is outside this decision, and
   it stops about ten examples from validating. It must be settled before the sweep can be clean.
6. **Hard refusal.** The schema does not refuse unknown route keys yet. Once questions 1 to 5 are settled
   and the sweep is clean, the switch is a one-line schema change (`additionalProperties: false` on the
   route definition), and the key check is then a refusal.

## Sweep result at acceptance

- **Unknown route keys, mapping-style examples:** none, apart from the two pending `lineage:` blocks
  and the two inline-sink fragments, which are listed as open questions. `TestExamplesIntroduceNoUnknownRouteKeys`
  pins this.
- **List-style examples:** seven files, not checked (open question 3).
- **Other validation failures:** most examples fail validation for reasons outside this decision (open
  question 5, duplicate keys, a `sources:` null, the `$params` fragments). Their exit codes are the same as
  before this change. `examples/cluster/routes-cluster.yaml` validates once an `error_path` is added,
  and `sinks: - output` loads (checked on a temporary copy; the file in the repository is unchanged).

## Tests that pin this decision

Config (`internal/config`):
- `TestUnknownRouteKeyWarnsAndStillLoads`, `TestUnknownRouteKeyIsLoggedFromAFile`, `TestKnownRouteKeysDoNotWarn`
- `TestRouteSinksAreRead`, `TestRouteNamingUndefinedSinkFailsAtLoad`, `TestEmptySinksListIsRefused`,
  `TestDuplicateSinkIsRefused`, `TestSinksLeftOutOfVersionWhenUnset`
- `TestInlineSinkDefinitionsAreSetAsideWithAWarning`
- `TestExamplesIntroduceNoUnknownRouteKeys` (the sweep, with the pending questions as an allowlist)

Factory (`internal/factory`):
- `TestRouteWithSinksDeliversToEachNamedSink`, `TestRouteWithoutSinksDeliversToOutput`,
  `TestSingleRouteWithSinksDeliversToEachNamedSink`, `TestAddRouteRefusesASinkThatIsNotRunning`

Daemon (`internal/daemon`):
- `TestTakeoverRefusesAChangeOfSinks`

Management (`internal/management`, live database):
- `TestValidateRouteReturnsTheUnknownKeyWarning`, `TestRouteWithoutWarningsCarriesAnEmptyList`
- `TestRESTRouteWriteReturnsTheWarningInItsBody`, `TestMCPRouteWriteReturnsTheWarning`

