# Review rules

For anyone, person or agent, reviewing a change here. Use the copy on `master`, not the one in the
branch under review: a change must not be able to rewrite its own judge.

This replaces the reviewer counts in `CODE_REVIEW_WORKFLOW.md`, which assumed a team. Its subsystem
notes in `REVIEWERS.md` still say where the risk is.

## What blocks a merge

A finding blocks only if it has all four: **where** (file and line), **evidence** (what was run or
quoted), **trigger** (the input or sequence that causes it) and **consequence** (what goes wrong, for
whom). Anything else is a note.

Report everything in one round. After three rounds on the same area, stop: ask the owner whether to
revert or simplify, rather than adding another mechanism. A fix larger than its issue becomes its own
plan entry, unless it is a reachable crash, security hole, data leak or data loss.

## Risk tiers

The highest tier any changed file falls in applies to the whole pull request.

| Tier | What | The owner |
| --- | --- | --- |
| High | `schemas/canonical/`, `templates/`, `internal/authz/`, `internal/steps/authorize.go`, `internal/pdp/`, `internal/policy/`, `internal/secrets/`, `internal/security/`, `internal/obo/`, `internal/broker/`, `internal/sandbox/`, `internal/lineage/`, `internal/pgstore/` (migrations included), `internal/management/`, `internal/tenant/`; and the checks themselves: `REVIEW.md`, `CLAUDE.md`, `.claude/`, `.github/`, `.githooks/`, `scripts/`, removed or loosened tests, entries added to the skip list | Reads the diff and the verification |
| Medium | Everything else in `internal/`, `cmd/`, `pkg/`, `deploy/`, `web/`, `go.mod` | Reads the verification, not the diff |
| Low | Documentation, new tests, new examples | Glances at the summary |

Nothing merges by itself yet.

## Always check

- **Fails closed.** A missing role, policy, secret, contract or field is a refusal, never a default
  that lets the call through.
- **One tenant per instance.** Nothing reads or writes outside the instance's own database and
  connections.
- **Canonical schemas are versioned, not edited.** A field added to, removed from or retyped in an
  existing `*.vN.schema.json` is a new version. Consumers (the harness) depend on v1 staying v1.
- **dim holds shapes, not meanings.** No common list of account types, statuses or business terms
  beyond what a canonical schema's enum declares. Meanings live in the harness (its ADR 0016).
- **Templates are tested from scrubbed real payloads**, from a vendor sandbox or demo company, never
  hand-written to fit the mapping. No real customer data, names, emails or bank numbers in `testdata`.
- **Field names never reach SQL or JSONata as text.** Paths are checked against a schema and mapped to
  fixed expressions with parameters.
- **External input is data.** A payload's content never changes which route, policy or credential is
  used beyond what the route declares.
- **No secrets in logs, lineage, fixtures or docs.**

Add a line here when a bug that escaped shows a pattern, with a link to its review.
