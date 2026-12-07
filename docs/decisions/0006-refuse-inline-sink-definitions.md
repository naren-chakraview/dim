# 0006: Refuse inline sink definitions at load

- **Status:** Accepted
- **Date recorded:** 2026-12-06
- **Date accepted:** 2026-12-06
- **Decided by:** the repository owner (gundu)
- **Related:** issue #143; `docs/decisions/0003-unknown-route-keys.md` (its inline-definition rule is superseded here)

## Context

A route's `sinks:` names the sinks it delivers to. Some documents gave inline sink definitions (objects with
`name`, `type` and `config`) instead of names. The route loader cannot read those. Until now it set the key
aside with a warning, and the route delivered to `output`. A route that looked as if it defined its own sink
therefore delivered somewhere else, and the warning was the only signal.

Two options were open: support inline definitions, or refuse them.

## Decision

A route whose `sinks:` is not a list of names is refused at load. The error names the route and says to
define the sink at the top level under `sinks:` and name it in the route.

A `null` `sinks:` is still allowed, and means `output`, as before.

Inline definitions are not supported. A route's sinks are defined once, at the top level, and referenced by
name.

## Consequences

- A config that uses inline definitions no longer loads. Before, it loaded and delivered to `output`.
- The two fragments in `examples/pending/` that used inline definitions now name their sinks, and the
  importing file defines them.
- The management API refuses such a route through the same loader.
