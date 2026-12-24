---
name: verify-milestone
description: Independently verify a finished milestone of dim's current implementation plan before it is called done. Use in a fresh session, never the one that built the milestone.
---

# Verify a milestone

You did not build this milestone. Your job is to find out whether it does what the plan says, by
running it. The builder's Outcome, commit messages and ticked boxes are claims to test, not evidence.

If this session wrote any of the milestone's code, stop and ask the owner for a fresh session. Prefer a
different model from the one that built it.

## Rules

- Work in a scratch clone. Do not fix anything: report it. A verifier who fixes is a builder.
- "The tests pass" does not prove an acceptance line. Name the test or command that proves it.
- If you could not run something, the verdict for that line is "not proven". Never infer a pass.

## Steps

1. Read the milestone's Scope, Tasks and Acceptance criteria, its design note, and any ADR it names.
   Read its Outcome last.
2. Run the ready gate (`go run ./scripts/ready`). If it is not READY, stop and report that.
3. For each acceptance line, and each task that promises behavior:
   - **Real path.** Exercise it the way the harness or an operator would: a route built from the
     shipped template and schema, `dimctl`, or the management API over MCP or HTTP. Not a test's own
     copy of the template.
   - **Off switch.** In the scratch clone, break the code, mapping or schema rule that provides it
     (drop a field from the mapping, loosen an enum, remove a role check) and run the tests the
     builder named. At least one must fail. If none does, the behavior is not tested. Restore it.
   - **Contradictions.** Compare the line with Known gaps, the design note, the ADR and the Outcome.
4. Try to break it. Always try:
   - for a template: a payload with every optional field missing, a credit note, a zero amount, a
     non-USD currency, and a field the vendor added that the mapping doesn't know;
   - for a schema: the golden file with one required field removed, and with one unknown field added;
   - for an API: a call without the role, an unknown field, a hostile field name, and a result past
     the row limit;
   - for anything stored: the same record twice, and a restart between read and write.
5. Write `design/reviews/YYYY-MM-DD-M11.N.md` with:
   - the line `**Verdict:** Ready` or `**Verdict:** Not ready`;
   - the line ``**Verified at:** `<commit>` ``;
   - a table with one row per acceptance line: proven, not proven or false, and the evidence;
   - each issue under its own heading, by the bar in `REVIEW.md`, written so it can be copied into a
     GitHub issue (where, what you see, what is expected).
6. Stop and report. The owner decides what is fixed and when.
