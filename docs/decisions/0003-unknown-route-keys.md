# 0003: What to do with unknown route keys

- **Status:** Pending
- **Date recorded:** 2026-12-03
- **Owner of the decision:** the repository owner (gundu)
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

Six further example files use list-style `routes:` blocks. They were not checked by this scan, so
the count is a lower bound.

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

## Recommendation

D. It removes the silent failure now, keeps the examples honest, and makes the eventual refusal a
one-line schema change with no surprises.

## Decision needed

Which of A to D to take, and whether the `sinks` key should be supported by the engine (per-route
sink selection) or removed from the example. The second question is a product decision, not a
loader decision: it changes what a route can do.
