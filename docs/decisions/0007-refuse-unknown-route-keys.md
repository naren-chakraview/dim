# 0007: Refuse unknown route keys at load

- **Status:** Accepted
- **Date recorded:** 2026-12-06
- **Date accepted:** 2026-12-06
- **Decided by:** the repository owner (gundu)
- **Related:** decision 0003 (warn now, refuse later: this is the "refuse later" step); decision 0006 (inline sinks)

## Context

Decision 0003 chose to warn about route keys the loader does not read, and to switch to refusing them
once the examples were clean. The examples are clean: the examples check finds no unknown route key.

## Decision

A route key the loader does not read is refused at load. The error names the route and the key, for example
`route "stock-update": unknown key "desc"; check the spelling or remove it`. The management API refuses the
route write with the same error. The `warnings` list in its response stays, and is empty.

The refusal is made in the loader, not in `schemas/route.schema.json`. The loader takes its list of keys from
the route struct, so the list cannot drift from what is read. The schema's route definition lists only six of
the keys the loader reads, so setting `additionalProperties: false` there would refuse valid routes.

## Consequences

- A route with a typo such as `retires:` no longer loads. Before, it loaded and the typo had no effect.
- Any config outside the repository that has an unknown route key stops loading until the key is removed.
- The schema still does not describe every route key. Closing it is a separate change, which needs the schema
  to list every key the loader reads.
