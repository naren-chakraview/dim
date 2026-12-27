# 0009: A route's version covers every setting, and a write takes effect or is refused

- **Status:** Accepted
- **Date recorded:** 2026-12-27
- **Date accepted:** 2026-12-27
- **Decided by:** the repository owner (gundu), as issue #244
- **Related:** issue #244; `internal/config/version.go`; `internal/config/settings.go`; `docs/management-api.md`;
  [0003](0003-unknown-route-keys.md), whose "a route without `sinks` keeps the version it had" this ends

## Context

A route is stored again, and a running route is changed, only when its version hash changes. The hash was
worked out from a hand-written list of fields. The list left out function, split, aggregate, claim check and
claim resolve steps, the `authorize` decision point, `domain` and `openlineage`. A write to the management API
that changed only one of those was answered with success and dropped.

Other writes were stored and answered with success, but did not run as written: a new `from` was logged as
applied while the route went on reading its old source; changed `sinks` and `error_path` were refused later,
in the log only; `openlineage` did nothing unless a route of the file exported too; a misspelled key below the
top level of a route was dropped, as was `desc` on a step.

## Decision

1. **The hash covers the JSON that the database keeps for the route**, so what is stored is what is covered. A
   setting added to `RouteSpec` is covered without further work. Two things are left out: the hash itself, and
   each contract's `contract_version`, which dim works out.
2. **The hash has a format number.** No version from an earlier dim can equal a new one. Without it, a route
   stored under an old hash would look unchanged when a write takes a setting away that the old hash ignored.
3. **The management API refuses a write that this instance could not run as written**, with the reason:
   - a key at any depth that dim does not read, or a `contract_version` that is not the one dim works out;
   - a source, a sink, an `error_path` target or an `on_export_failure` sink that is not running;
   - a change of `from`, `domain`, `sinks` or `error_path` target on a running route. Disable the route, and
     write it again once it has stopped;
   - with `DIM_ROUTE_POLL_INTERVAL=0`, a route of the file, which the file would replace. Other writes are then
     stored with a warning that says when they run.
4. **A reload refuses a changed `from` or `domain`** on a running route, as it did `sinks` and `error_path`.
5. **Tests hold this for settings added later.** One reads every setting from `RouteSpec` and fails if it is not
   stored or does not change the version. Another fails if `schemas/route.schema.json` has a setting that dim
   drops. A third changes each setting through the API of a running daemon, and fails if a setting has no case.

## What happens to the versions of existing routes

Every route gets a new hash. No definition changes, and no route behaves differently because of it.

- **In a file:** recorded as one new version at the first start with this dim. Kept records, lineage and logs
  name the new version from then on.
- **In the database, written through the management API:** keeps its version, and runs as before, until the next
  write. That write makes one new version, even if the document is the same.
- **Versions already recorded** keep their hash and definition.
- **A change that was dropped before the upgrade was never stored.** dim cannot find it: write it again. To see
  what is stored: `dimctl route export <route>`.
- **Going back to an older dim** makes one more version of each file route.

## Consequences

- A change to a `desc` makes a new version, although it does not change what the route does. The version answers
  "is this what was written", and leaving a setting out needs a reason each time.
- A setting added to `RouteSpec` does not change existing hashes if it is `omitempty`. Without that, every route
  gets one new version again.
- A file with an unknown key below the top level of a route still loads as before. Only the API refuses it.
- A write that arrives while the daemon starts waits until the routes run.
