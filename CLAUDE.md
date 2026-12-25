# Working in this repository

dim is the integration middleware under the chakraview automation harness: one dim per customer,
moving records between their apps and the harness in canonical shapes. Read the current plan before
any change: `design/phase-11-implementation-plan.md`.

- Work only on the milestone the owner names. Anything else goes into the plan first, as a dated
  entry under "Plan changes", and only with the owner's agreement.
- One branch and pull request per milestone, named `m11.N-short-name` (so CI knows the milestone).
  Tick tasks as they land, run every acceptance check, and fill in the milestone's Outcome.
- The session that builds a milestone doesn't verify it. Leave the acceptance boxes unticked and stop;
  a fresh session runs the `verify-milestone` skill, and the ready gate passes for that milestone
  before the merge (`go run ./scripts/ready -milestone M11.N`, once M11.0 has built it).
- Reviews follow `REVIEW.md` (what blocks, the risk tiers, what to always check). Each review is its
  own file in `design/reviews/`.
- Stop at the end of the milestone and report. Don't start the next one on your own.
- A choice that is hard to reverse or changes the design gets an ADR in `docs/decisions/`.
- dim holds the shape of records, never their business meaning: that is the harness's semantic layer.
- `go build ./...`, `go vet ./...` and `go test -race ./...` pass before a pull request.
- The ready gate passes before a pull request: `DIM_TEST_DATABASE_URL=<postgres url> go run ./scripts/ready`
  (Postgres must be running; a skip must be listed in `scripts/ready/may-skip.txt`). See `DEVELOPMENT.md`.
