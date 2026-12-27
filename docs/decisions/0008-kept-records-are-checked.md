# 0008: Records kept under a canonical name are checked against it

- **Status:** Accepted
- **Date recorded:** 2026-12-27
- **Date accepted:** 2026-12-27
- **Decided by:** the repository owner (gundu), as milestone M11.7
- **Related:** issue #242; `design/records-read-api.md`; `internal/factory/records_check.go`;
  [0005](0005-lineage-retention-and-write-failures.md), whose point 2 this narrows for the management API

## Context

`aggregate_records` and `query_records` read kept records as what their canonical name says they are, such
as `bill.v1`. Nothing made that true. A route's `contracts` list checks nothing by itself, a contract that
is not strict lets a bad record through, and a route could put any schema under the name. A bill with no
`status` was then left out of every total that filters on status, with no sign of it.

## Decision

1. **A route that keeps records under a canonical name must check them against that contract, strictly.**
   The name is the ID of the route's first contract. The route needs all of these, and is refused otherwise:
   - the contract has `strict: true`, and its ID appears once in `contracts`;
   - its schema is the one dim ships for that name. Titles, descriptions and `x-` keys may differ;
   - a `contract` step names it;
   - no step after the last such step can change the record. `filter`, `route`, `wiretap`, `idempotent`,
     `contract` and `authorize` (`rbac` and `abac`) may follow. Any other step may not, `authorize` with
     `pbac` included, because the policy decision point can redact fields.
2. **The refusal is the same wherever the route comes from:** `dimd validate`, `dimctl validate` and
   the studio, startup, a reload, the management API and the database. A schema in a registry can only be compared once it is
   fetched, so validating a file leaves that part to startup.
3. **A record missing a field its contract requires fails every request that reads records of that name**,
   whichever fields the request asks for. A null counts as missing where the contract does not allow null.
4. **The management API refuses `retention_policy`, `retention_policy_expr` and `subject_id_expr` on an
   instance that keeps no lineage, and a `retention_policy` the instance does not configure.** A file keeps
   the behaviour of decision 0005: the route runs, with a warning. So does a
   route already in the database. The warning is logged when a version of the route starts: at startup, on a
   reload and at run time.

Routes that keep records under another name, or under none, are not affected.

## What happens to existing routes

- **In a file:** `dimd` refuses to start and names the route and the reason. Check before upgrading, with the
  new version: `dimd validate <file>`.
- **On a reload:** the change is refused and logged. The route goes on running as it was.
- **In the database, written through the management API before the upgrade:** the route is not started, and
  the log says why, once. It keeps nothing and delivers nothing until a correct version is written.
- Routes with `contracts` or lineage settings get a new version hash, because the hash now covers them. A file
  route is recorded as one new version at the next start; its definition is the same.

## What happens to records already kept

They are not changed, checked or deleted. They stay until their retention ends. If one that is the latest
version of its record is missing a required field, `aggregate_records` and `query_records` refuse every
request for that canonical name, and name the record, its route and the field. It stops when:

- a newer version of that record is kept, which happens when it changes in the app; or
- the record's retention ends; or
- an operator deletes the row from `records`.

Reading the same version again does not replace it: dim keeps the first copy of each version.

## Consequences

- Upgrading can stop a route that ran before. That is the point: its records could not be trusted.
- One bad old record can block the totals of its kind. A total that silently misses it was judged worse.
- A route cannot narrow a canonical schema under the same name. It needs a name of its own.
