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

## Full verification or re-check

If the milestone's newest review says Ready, list what changed since its `**Verified at:**` commit, and
use the table under "After a Ready verdict" in `REVIEW.md` to choose. For a re-check, follow "Steps for a
re-check" below. Otherwise follow "Steps".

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

## Steps for a re-check

1. List every changed file: `git diff --name-status <verified commit> HEAD`. Sort them into tests,
   documents, and code, schemas or templates. For each of the last group, say whether it is the
   milestone's own or came from master, and whether the milestone uses it. For Go code,
   `go list -deps -test <the milestone's packages>` lists the packages it uses; for `go.mod`, look at which
   modules changed. If the milestone uses it or owns it, stop here and do the full verification.
2. Read the diff of what changed, and only that. For a document, check that what it now claims is true.
   For a merge of master, check that no file of the milestone was changed in resolving conflicts.
3. Confirm that no test was loosened, as `REVIEW.md` defines it: read the diff of every changed test,
   `testdata` file and `scripts/ready/may-skip.txt`.
4. Run the ready gate (`go run ./scripts/ready`) at the commit you checked.
5. If all of that holds, update the milestone's newest review file: set `**Verified at:**` to the commit
   you checked, and add a section `## Re-check, YYYY-MM-DD, at <commit>` with what changed, why a
   re-check was enough, what you found about the tests, and the gate's result. Leave the earlier
   sections as they are. Then run the gate with `-milestone M11.N`.
6. If anything fails, leave `**Verified at:**` alone, set the verdict to Not ready and write the issue as
   in the full steps.
7. Stop and report.
