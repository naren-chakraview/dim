# Phase 11 Implementation Plan: Accounts Payable Records and Reads for the Semantic Layer

**Date:** 2026-12-24
**Origin:** the chakraview automation harness's semantic layer (harness ADR 0016, requirements SL-1 to
SL-14, `docs/architecture/semantic-layer.md`). Designs: `design/canonical-ap-records.md` and
`design/records-read-api.md`.

**Relationship to Phases 6-10:** continues from them. M7.4 delivered the receivables schemas and
templates (`invoice.v1`, `payment.v1`, `customer.v1` for QuickBooks Online, Xero and Stripe); this
phase delivers the payables side M7.4 named but did not build. M8.6's read tools (`list_records`,
`get_record`, `get_lineage`) stay as they are; M11.4 adds filtered and grouped reads beside them.
M10.3 ("a home for meanings") is retired: the harness decided on 2026-12-24 that meanings live in its
own semantic layer.

**Decisions carried in, not re-litigated here:**
- dim owns the shape of records; the harness owns what they mean. dim copies an app's account types
  verbatim and never maps them to a common list.
- Documents line up with EN 16931 through business-term tags (`x-en16931`), not by adopting the whole
  model. The repo carries business-term ids and dim's own descriptions, never the standard's text.
- US businesses first, so QuickBooks Online templates come before Xero in each milestone.
- Money stays integer minor units.

**Order:** M11.0 first. Then M11.1, then M11.2 and M11.4 in either order, then M11.7, then M11.6,
M11.3 and M11.8. M11.5 runs alongside them.

## How this plan works

1. Work on the milestone the owner names, on a branch named `m11.N-short-name`, one pull request per
   milestone. Work that is not in a milestone goes into "Plan changes" first, with the owner's
   agreement.
2. Do every task; tick each as it lands. Leave the acceptance boxes unticked: a fresh session verifies
   them with the `verify-milestone` skill and ticks only those it proved. Its review goes in
   `design/reviews/YYYY-MM-DD-M11.N.md`.
3. Fill in the milestone's **Outcome**: the date, the pull request, the commits, what changed from the
   plan and why, and anything left over. Left-over work goes into a later milestone, never silently
   dropped.
4. A milestone merges only when the ready gate passes for it (from M11.0 on) and its review says Ready.
   Reviews follow `REVIEW.md`.
5. Stop at the end of the milestone.

---

### M11.0 The ready gate, and verification in CI

**Origin:** the owner adopted the harness's development process for dim on 2026-12-24, because the
harness depends on it. The harness built the same gate in its phase 17; the lessons from verifying it
are written into the criteria below.

**Scope:** a Go program at `scripts/ready/` (run as `go run ./scripts/ready`, so no new language or
tool is needed) that gives one verdict: READY only when every expected check ran and passed. "Nothing
failed" is not enough, because a test that was skipped, or a package whose tests never ran, also does
not fail.

- **Checks:** `go build ./...`, `go vet ./...`, `go test -race -json ./...`, and the route checks CI
  already runs (`scripts/validate-routes.sh`, `scripts/test-routes.sh`,
  `scripts/check-mandatory-fragments.sh`, `scripts/verify-manifest.sh`). `govulncheck` and the
  cross-compile stay CI-only.
- **Reading the test results** from `go test -json`: any failed test or package is a problem; any
  skipped test is a problem unless it is in the skip list; any package with test files that reports no
  test run, or fails to build, is "never ran".
- **The skip list**, `scripts/ready/may-skip.txt`: one line per allowed skip, giving the test, the
  reason, and either the service it needs (AMQP, Kafka, Apicurio, LocalStack, a live vendor) or the
  GitHub issue that tracks it. Adding a line is a high-tier change (`REVIEW.md`). The five skips marked
  `TODO` today (expression `>` parsing, JSONata lambdas, split and aggregate correlation, `$root` in
  output expressions, the Kafka integration test) are each either fixed or given an issue and a line,
  and the Outcome says which.
- **Services:** Postgres is required (a skip because Postgres is missing is never allowed). Other
  brokers are optional locally, by the skip list, and run in the E2E workflow.
- **`-milestone M11.N`:** also requires the newest `design/reviews/*-M11.N.md` to say
  `**Verdict:** Ready` and name a commit with `**Verified at:**`, and that nothing that changes
  behavior has changed since that commit: `cmd/`, `internal/`, `pkg/`, `schemas/`, `templates/`,
  `domains/`, `examples/`, `deploy/`, `scripts/`, `go.mod`, `go.sum`, `REVIEW.md`, `CLAUDE.md`,
  `.claude/`, `.github/`, `.githooks/`. A test file deleted or renamed since the verified commit also
  counts as changed. An unknown commit counts as changed.
- **CI:** the `Build & Test` job runs the gate, with Postgres as a service, after its existing gates.
  On a pull request whose branch is named `m11.N-...`, it runs with `-milestone M11.N`. The owner then
  makes that job a required check on `master` with a GitHub ruleset.
- **Docs:** `CLAUDE.md`, `DEVELOPMENT.md` and `CONTRIBUTING.md` say how to run the gate.

**Acceptance criteria:**
- [x] On a clean checkout with Postgres, the gate prints READY and exits 0.
- [x] Each of these makes it print NOT READY and exit non-zero, naming the problem: a failing test, a
      `go vet` finding, a skip not in the list, a package whose tests don't compile, a failing route
      check, and Postgres not running.
- [x] With `-milestone`, each of these is NOT READY: no review file, a review that says Not ready, a
      review with no commit, a behavior file changed after the verified commit, a test file deleted
      after it, and an unknown commit.
- [x] Each rule listed under "Rules under test" has a test that fails when it is switched off. Known
      untested rules are listed; that list need not be complete.
- [x] Every line in the skip list names a service or an issue; none is a bare test name.
- [x] CI runs the gate on a pull request, with the milestone taken from an `m11.N-` branch name.

**Outcome.** Built 2026-12-24. Pull request #231 (branch `m11.0-ready-gate`, from master at 6d84577). Commits, in order: a0a5bba (the gate, CI step, docs, skip changes), ee46500 (the first Outcome and Plan changes), c6cdaa6 and 94cc463 (a wider-wait attempt, reverted), 9b5ba6f (temporary diagnostics), 06f64a5 (the deadline fix that CI needed), de41645 (the gate step runs even when an earlier gate fails), and then this Outcome. Acceptance boxes are left for a fresh session with `verify-milestone`. No review file was written: the M11.0 gate correctly reports NOT READY until one exists.

*What was built:* `scripts/ready/` (`go run ./scripts/ready`, `-milestone M11.N`), `scripts/ready/may-skip.txt`, the gate step and a Postgres service in the Build & Test job of `ci.yml`, and the run instructions in CLAUDE.md, DEVELOPMENT.md and CONTRIBUTING.md. Unit tests cover the rules, the git queries (against a temporary repository), and the gate's wiring: `runGate` runs against a fake environment. The first verification found gaps, which are fixed: each rule in the review and result logic, and each wiring entry, was switched off in turn and a test failed. The gate runs through a fake environment in its tests, so each check's wiring and each verdict input is covered too. The real environment's methods are tested against temporary modules and a temporary repository, and the route-script list is pinned by a literal copy in the tests.

*Verified:* on a fresh clone of the branch with Postgres 16, the gate prints READY (1692 tests passed, 28 allowed skips, 44 packages expected). It prints NOT READY, each with its own reason, for a failing test, a `go vet` finding, a test package that does not compile, an unlisted skip, a tampered route manifest, and Postgres unreachable. With `-milestone M11.0` on that clone it prints NOT READY for no review file, a review that says Not ready, a review with no commit, an unknown commit, a behavior change since the verified commit (committed and uncommitted), and a deleted test file, and READY when the review says Ready and nothing changed. The READY case used a temporary review file in the clone, not a committed one. In CI the gate ran on the pull request with the same checks passing; its only problem was the missing M11.0 review.

*The five TODO skips, one by one:*
- `TestSplitEmptyArray` (`split_test.go`): **fixed.** Unskipped; it passes as written.
- `TestJSONataLibrarySpike` (`expr`): **narrowed.** Its parent skip is gone. Nine of ten subtests now run and pass. The `function call - length` subtest stays skipped, issue #228, because `$length` does not match its signature in blues/jsonata-go.
- `'>'` parsing (`TestSplitWithNestedArrays`, `TestSplitComplexExpression`): **issue #224**, with `TestAggregatorIntegration` (JSONata `$ ->` lambdas, same cause). Unskipped, they fail with "the symbol '>' cannot be used as a prefix operator". That is the expression engine, so it is out of M11.0.
- Split and aggregate correlation (`TestSplitThenAggregateRoundTrip`): **issue #226.** Fails with "correlation_key evaluation failed: no results found". May share a cause with #225.
- `$root` in output expressions (`TestSplitIntegration`): **issue #225.** Fails with `got <nil>` for `$root.body.order_id`.
- Kafka integration test (`TestKafkaSourceBasic`, `//go:build integration`): **issue #229, with a may-skip line.** Not run by the default gate. The test uses topic `test-topic`, which the e2e compose stack does not create (auto-create is off; `kafka-init` creates only `e2e-test-messages`). Related to closed #195. Not run against a broker. Removing the skip would probably turn the nightly red.

The plan says five TODO skips. The code has nine TODO-marked skip messages across six files. The other found here: `TestSplitWithOutputTransform` (#227, output fields missing, not one of the five). The stale `TestSplitEmptyArray` was the fourth. All remaining skips are listed.

*Other existing skips:* 88 skip events in the baseline. About 60 are Postgres-gated, and they now run (never skip) because the gate and CI run Postgres. The rest are in may-skip.txt with a service or an issue. `cmd/dimctl` `TestRunCommandEndToEnd` has no service and no TODO, so it gets issue #230.

*A live test that CI exposed.* With Postgres in the Build & Test job, `TestFunctionRouteRunsThroughTheDaemonAndFollowsAPinChange` (`internal/daemon/function_route_live_test.go`) ran in CI for the first time and failed on every run. The cause was not the wait. Each warm-up message was accepted (202) and then ended on the error path with "call exceeded its deadline", because the slow fixture spins for longer than the production default of 2 seconds under `-race` on a CI runner. The fix sets `DIM_FUNCTION_DEADLINE_MS` to 60 seconds for that test, as it already sets its port. **A reviewer should read this change**: REVIEW.md counts a loosened test as high-tier. The assertions and the fixture are unchanged. Widening the waits was tried first and reverted, because it did not help. Reproduced locally on 2 CPUs; the fixed test passes there in 10 seconds.

*Changed from the plan, and why:*
- **Benchmark-only packages.** A package is expected to report test results only if its test files declare a `Test`, `Example` or `Fuzz` function. `examples/bench` has only benchmarks and would otherwise be "never ran" forever. A test file that does not parse still counts as expected.
- **`-milestone` branch names.** The gate takes the milestone from any `m<N>.<M>-...` branch, not only `m11.N-...`. A later phase's pull request would otherwise skip the milestone check without a message.
- **Behavior check against the working tree.** "Changed since the verified commit" compares the working tree, with untracked files, not only commits. An uncommitted edit after the review would otherwise pass.
- **Gate step runs with `if: always()`.** It sits after the other gates, so an earlier failure would otherwise stop it from running on the pull request.
- **No task checkboxes.** The M11.0 section has no task list, only acceptance criteria, so nothing was ticked.

*Left over, and blocking the PR:*
- **Verification.** Four fresh sessions (Opus) verified the milestone. Each said Not ready, and each finding was fixed in the next commit. The findings were about test coverage of the gate's own rules, not its verdicts: in every run the clean clone printed READY and every negative case printed NOT READY. After the fourth round, `REVIEW.md` requires the owner to choose; the owner chose to reword acceptance line 4 rather than add more mechanism (see Plan changes). Two more rounds found the Outcome's two lists did not match the tests. The owner then reworded line 4 again, so that the list of untested rules need not be complete (see Plan changes, 2026-12-25), and line 4 was re-checked alone at 3cea390 and proven. The latest review, `design/reviews/2026-12-25-M11.0.md`, says Ready.
- *Rules under test* (each has a test that fails when it is switched off, checked by hand): each gate check's wiring (postgres, go build, go vet, the skip list, go test, each of the four route scripts, and the review with `-milestone`); the verdict (any problem is NOT READY); a bad `-milestone` (exit 2); a failed command's exit status; the test results (failing tests, unlisted skips, packages that never ran, a go test error with no reported problem, and a stream that cannot be read); the skip-list problems except the three listed under "Not covered"; the review rules (no review directory, no review file, the newest review judged, the Ready verdict, a verified commit that exists, one written in backticks, a behavior change since it, a deleted test file, and git errors); the git queries (commit exists, uncommitted and untracked changes, deleted and renamed tests); the test-package rules (benchmark-only and no-test packages are not expected; an unparsable test file is; a failing `go list` is an error); the real environment's methods (run, go test, skip list, module path, Postgres reachability, test packages); and the parsers (`testjson_test.go`, `skiplist_test.go`).
- *Not covered by a test:* `run`, the flag wrapper, which passes `-milestone` to `runGate` (a test calls `runGate`); the `go test -race` flag itself; the missing-Verdict-line branch in `CheckReview`, which the fourth review found accepted; and `ChangedSince` against commits made after the verified commit (the code compares the working tree with that commit, so later commits count; no test checks it). Also not covered: `realEnv.Review` (`main.go`, a wrapper; `reviewProblems` is tested); `loadSkipList` dropping bad-line problems (only a missing file is tested); the error wrapping in `gitLines` (`gitrepo.go`); the file-name pattern in `CheckReview` (`review.go`, which review files match); the read error for a review file (`review.go`); external `_test` files in `testPackages` (`testpackages.go`); and in `skiplist.go`, an empty package field, a read error from `may-skip.txt`, and an issue link from another GitHub repository. Mutations in these were found by the verifiers.
- The `govulncheck` failure from the earlier run is resolved by PR #232, merged.
- The gate step reports NOT READY only for the missing M11.0 review. That is intended until a fresh session writes `design/reviews/YYYY-MM-DD-M11.0.md` with `**Verdict:** Ready`.
- The `Build & Test` job needs to be a required check on master (a GitHub ruleset). That is the owner's step.
- The Kafka may-skip line gives a warning on every run, because the default gate never compiles the integration tag. See the Plan changes proposal.
- Issues #224 to #230 are open for the expression engine, the Kafka test and `TestRunCommandEndToEnd`.

---

### M11.1 Bills, vendors and bill payments (QuickBooks Online)

**Scope:** `schemas/canonical/bill.v1.schema.json`, `vendor.v1.schema.json` and
`bill_payment.v1.schema.json`, as specified in `design/canonical-ap-records.md`, including
`type` (invoice or credit note), `partially_paid`, `payment_terms`, `order_reference`,
`contract_reference`, `preceding_reference` and the `x-en16931` tags. QuickBooks Online templates for
`Bill` and `VendorCredit`, `Vendor` and `BillPayment`, with `testdata` input, golden and published
files. Line `account`, `class`, `location` and `item` are in the schema from the start, but may be
null in this milestone's templates.

**Acceptance criteria:**
- Each template's golden test covers a bill, a vendor credit, a partly paid bill, a bill with a
  purchase order (`LinkedTxn`) and a bill with no vendor invoice number.
- Every mapped record passes its canonical contract, and `dimctl validate` resolves each template's
  `canonical`.
- A bill payment against two bills produces one `bill_payment.v1` with two `applied_to` entries whose
  amounts sum to the payment.

**Outcome.** Built 2026-12-25. Pull request #234 (branch `m11.1-bills`, from master at 90a9f41). Commits, in order: 37815f7 (Plan changes and design), 9ad86d7 (the translate fix), b9efa2c (schemas, templates, tests, `dimctl validate`), e4cb1f0 (this Outcome), 822f97f (merge of master), af4b470 (fixes after the first review), 09974d2 (the second review), 95e56fc (the payment balance rule and the captured credit payment), c4272ae (an update of this Outcome), 5ac9594 (the third review), b6c91b2 (wording corrections to this section and the design note), fdadffe (merge of master, with the router test fix from pull request #235), and then the fourth review. The ready gate at 95e56fc, with Postgres 16 and without `-milestone`: READY (1799 tests passed, 28 allowed skips, 44 packages expected). The fourth review, at fdadffe, says Ready, and the gate with `-milestone M11.1` was READY there (1799 tests passed, 28 allowed skips). Between the third review (Ready, at c4272ae) and the fourth, the only behavior file that changed was `internal/factory/router_test.go`, from #235.

*What was built:* the three schemas; QuickBooks Online templates `bill`, `vendor_credit` (a `bill.v1` of type `credit_note`), `vendor` and `bill_payment`; golden files from scrubbed sandbox captures, with what was replaced listed in `templates/quickbooks-online/testdata/README.md`; Intuit's published samples; and template checking in `dimctl validate`.

*Which test covers what:* in `internal/templates/`, `TestEveryMappingReproducesItsGolden` covers a bill (DIM-1), a vendor credit (DIM-5), a partly paid bill (DIM-2), a bill with a purchase order that mixes an item line and an account line (DIM-3), a bill with no number (DIM-4), and payments by check, by credit card, and by check with a vendor credit (DIM-3 with DIM-5). No capture has a `TxnTaxDetail`, so every golden bill also covers `tax_minor` 0. `TestPaymentsAgreeWithTheirBills` covers the payment of 135.00 for DIM-6 and DIM-7, and `TestPaymentWithACreditNamesItsBillAndCredit` the ids in the credit payment. `TestPayablesDerivedCases` covers what no capture shows, such as tax, other currencies and several credits in one payment. `TestPayablesRefuseWhatTheyCannotMap` covers the records that are refused, including payments that do not add up, and `TestPayablesRefuseCurrenciesWithoutTwoDecimals` the currencies. `TestPayablesPassTheRouteContractStep` runs each captured record through the translate and contract steps a route uses. `TestPayablesContracts` covers the schemas and their tags. `TestValidateResolvesEveryTemplatesCanonical` (`cmd/dimctl`) covers `dimctl validate`.

*Switched off, one at a time:* 713 mutations of the three schemas (377) and four templates (336), covering each constraint, tag, field, fallback, filter, currency code and source setting, run on the final schemas and templates; and 10 of the new Go code, which has not changed since they were run. A test failed for all but two, which are the same change in two templates and alter nothing: testing `TotalTax` for truth instead of existence, where 0 gives 0 either way. The first run found six gaps in the tests, now closed.

*Changed from the plan, and why:*
- **The translate step was fixed** (`internal/steps/translate.go`). A JSONata `null` left it as a typed nil pointer, which a contract step refuses, so in a route any mapped record with a null failed its contract. That includes the existing `customer.v1` template for a customer with no email. The older golden tests hid it by passing the output through JSON first.
- **`dimctl validate` accepts template files.** It only knew routes and refused every template, so the acceptance line could not hold. It checks the format version, `canonical`, the credential reference and that the mapping compiles.
- **The plain check payment is not a DIM- payment.** It is one of the sandbox's own sample payments (id 79), because the only check payment of a DIM- bill also uses a credit.
- **The vendor query asks for inactive vendors.** QuickBooks leaves them out otherwise, and `active` would never turn false.
- **Shape choices the design left open** are listed under `bill.v1` in the design note: which line fields may be null, a null `name` in references, and refusing a bill linked to several purchase orders.
- **No task checkboxes.** The section has no task list, so nothing was ticked.

*After the first review* (`design/reviews/2026-12-25-M11.1.md`, Not ready, two issues), the owner chose both fixes: a currency without two decimals is refused, and `bill_payment.v1` gained `credits_applied`. After the second review (Ready, at af4b470), the owner asked for its first two notes to be closed: a payment that does not add up is refused, and tests now fail if only the first credit is listed or every credit gets the same id. The derived credit payment gained a real one beside it. The third review (Ready, at c4272ae) had no blocking issue. Its note A is closed by wording: the design note and Known gaps now say that the balance check compares sums and does not look at each line's link. Its note B is left over, below.

*Known gaps:*
- `TestPayablesPassTheRouteContractStep` runs two steps, not a whole route. The source blocks are outlines, like the M7.4 ones, and would not load as routes: QuickBooks query paging is missing, the factory reads `records` and not `records_path`, and no `modified_param` or `modified_header` is set. Loading one is refused.
- A currency without two decimals is refused, by a fixed ISO 4217 list in each template.
- A bill payment is refused unless its `applied_to` amounts less its `credits_applied` amounts equal the money paid. So a real payment with money not applied to a bill, or whose total counts a line linked to anything but a bill or a vendor credit (a journal entry or a card credit, say) or to nothing, does not reach a consumer: it goes to the route's dead-letter handling, and the error names `amount_minor`, not the line. Those cases are derived from the captured payment; no capture shows one.
- The balance rule is in the QuickBooks template, not in `bill_payment.v1`, because JSON Schema cannot add up two lists. It compares sums and does not look at each line's link. So when the sums agree without a line it cannot place, or when such lines cancel out, the payment is delivered and those lines are left out without a sign. A line linked to both a bill and a credit is likewise delivered, in both lists, when the sums agree. No capture shows such a payment.
- One captured payment uses a credit, and QuickBooks reports the credit as a positive amount, as the template expects. A negative one is refused. Several credits in one payment are tested from a derived payment.
- From the review's notes, not changed: negative amounts pass the bill contract, a line of an unknown `DetailType` is dropped, and `dimctl validate` does not require `vendor`, `resource` or `source`.
- Intuit's published vendor credit has no `Balance`. Such a record fails the contract, because what is left of the credit is unknown. The sandbox capture has one.
- A voided bill payment is not told apart: in Intuit's published example only the memo says "Voided" and the amount is 0, so it maps to `succeeded` with amount 0. A bill with a zero total maps to `paid`.

*Left over, for a later milestone:*
- Look up a bill's payment terms by `SalesTermRef.value`. (A vendor's `TermRef` can carry the name, and `default_payment_terms` uses it when it does.)
- Look up the purchase order's number for `order_reference.name`.
- Decide what a bill against several purchase orders should become.
- Add a test that a bill payment without `TotalAmt` is refused. It is refused today, but no test fails if a missing total is read as 0.
- Decide whether `bill_payment.v1` should have a place for what a journal entry or a card credit settles, so that those payments are no longer refused.

---

### M11.2 Chart of accounts and line references (QuickBooks Online)

**Depends on:** M11.1.

**Scope:** `schemas/canonical/account.v1.schema.json` with `source_type` and `source_subtype` copied
verbatim, `parent` for sub-accounts, and no balances. QuickBooks Online `Account` template. The
`bill.v1` template fills `lines[].account` and `lines[].class` from `AccountBasedExpenseLineDetail` and
`ItemBasedExpenseLineDetail`, `lines[].item` from `ItemRef`, and `lines[].location` from the header's
`DepartmentRef`.

**Acceptance criteria:**
- Golden tests include a sub-account, an inactive account, and an account whose type has no subtype.
- A test proves the template passes `AccountType` and `AccountSubType` through unchanged, including a
  value dim has never seen before.
- Bill golden files include lines with an account and class, an item line, and a line with neither.

**Outcome.** Built 2026-12-26. Pull request #240 (branch `m11.2-accounts`, from master at 6c9c57d). Commits, in order: c85dfe6 (Plan changes and design), 5cd5b34 (schema, templates, fixtures and tests), and then this Outcome. The ready gate at 5cd5b34, with Postgres 16 and without `-milestone`: READY (1946 tests passed, 28 allowed skips, 44 packages expected). Not verified: that is for a fresh session.

*What was built:* `account.v1`; the QuickBooks Online `account` template, which asks for inactive accounts too; and `account`, `class`, `location` and `item` on the lines of the `bill` and `vendor_credit` templates. `bill.v1` is unchanged. In the existing bill and vendor credit golden files only those four fields changed.

*Which test covers what:* in `internal/templates/`, `TestEveryMappingReproducesItsGolden` covers a sub-account (69), two accounts two levels below their top parent (52 and 60), inactive accounts (3 and 18), an account with a number (15) and accounts without, bill lines with an account and a class (DIM-1), item lines (DIM-3 and bill 126), lines with neither an account nor a class (bill 126), and bills with no location (108 and 126). In `accounts_test.go`:
- `TestAccountWithNoSubtypeReproducesItsGolden` covers an account with no subtype. Every captured account has one, so it is taken away from account 69 and the result compared with that account's golden file.
- `TestAccountTypesPassThroughUnchanged` covers `AccountType` and `AccountSubType`, with values dim has never seen.
- `TestAccountsWithOneNameStayDistinct` covers the two accounts named "Installation", and `TestInactiveAccountNamesAreCopiedAsSent` the " (deleted)" ending.
- `TestBillLineAccountsMatchTheirAccounts` joins bill lines to accounts 15 and 69, by id and by `full_name`.
- `TestLineReferences` and `TestReferencesWithoutAnIdAreRefused` cover what is missing from a line, on bills and vendor credits.
- `TestAccountBalancesAreLeftOut`, `TestAccountCurrencyIsTheAppsOrNull` and `TestAccountsMissingWhatTheyMustHaveAreRefused` cover the rest of the account.

`TestPayablesContracts` covers the schema, `TestPayablesSources` the query, and `TestPayablesPassTheRouteContractStep` the translate and contract steps.

*Switched off, one at a time:* 161 changes, 71 to `account.v1` and 90 to the account template and the new parts of the two bill templates. A test failed for every one.

*Changed from the plan, and why:*
- **The three changes of 2026-12-26** in Plan changes: `full_name`, a null account on item lines, and names copied as sent.
- **A reference with no id is refused.** When QuickBooks sends a reference without an id, the record fails the contract. Null would say there is no account, class, location, item or parent. A reference that is not there is null.
- **An account's missing currency is null**, not the USD stub, and no currency is refused, because an account holds no amounts.
- **Two of the sandbox's own sample bills were added** (108 and 126), because no DIM- bill lacks a location or has an item line with no class. The coordinates in their addresses are replaced too, which M11.1 did not need.
- **No published sample for `Account`.** The sandbox captures cover it.
- **No task checkboxes.** The section has no task list, and its acceptance criteria have no boxes, so nothing was ticked.

*After the review* (`design/reviews/2026-12-26-M11.2.md`, Ready at ef5b0c4), the owner asked for its notes A and B to be closed with tests: `TestItemLineDoesNotTakeAnotherLinesAccount`, and a subtype with spaces around it in `TestAccountTypesPassThroughUnchanged`. Each fails when the change the review describes is made. The 161 changes above did not include those two. The owner also confirmed the refusal of a reference with no id and the null currency (note E), now in Plan changes and the design note. No schema or template changed.

*Known gaps:*
- Spending by account misses a bill's item lines, whose `account` is null, until items can be looked up.
- Inactive vendors probably get the same " (deleted)" ending on their names. No capture shows one yet.
- An account line that QuickBooks sends without an `AccountRef` is delivered with a null account, like an item line. No capture shows one.
- As in M11.1, the source block is an outline and would not load as a route: QuickBooks query paging is missing.

*Left over, for a later milestone:*
- Items, so that a consumer can work out an item line's account: M11.6.

---

### M11.7 Kept records can be trusted

**Depends on:** M11.4. Placed before M11.6 and M11.3. Fixes issue #242.

**Scope:** a figure over kept records is only as good as what is kept. Three gaps make one wrong with no
sign of it, and this milestone closes them.

1. A route's `records` block, `retention_policy` (and `retention_policy_expr`) and `subject_id_expr` work
   the same whether the route comes from a file or the management API, including after a restart and when
   the route is changed at run time. What cannot be honoured is refused at the write.
2. A route that keeps records under a canonical name checks them against that contract, strictly, before
   they are kept. A route that does not is refused, with the reason.
3. `aggregate_records` and `query_records` fail when a record they read is missing a field its contract
   requires, instead of leaving it out.

Also: `docs/management-api.md` says that a count is refused without `type`. It is not.

**Decision:** `docs/decisions/0008-kept-records-are-checked.md`, which also says what happens to existing
routes and to records already kept.

**Tasks:**
- [x] The settings of a route are read when the route is built, at startup, on a reload and at run time,
      and a message is kept under the settings of the route version that processed it.
- [x] A change to `contracts`, a contract step, `retention_policy`, `retention_policy_expr` or
      `subject_id_expr` alone gives a route a new version, so that it is applied.
- [x] Routes in the database start with the daemon, before its sources do.
- [x] The management API refuses lineage settings that the instance cannot honour.
- [x] A route that keeps records under a canonical name is refused unless it checks them strictly.
- [x] A failed message is never kept as a record.
- [x] Reads fail on a record that is missing a required field, and name the record and the field.
- [x] The management guide, the language reference and the read design say all of this.

**Acceptance criteria:**
- [x] On a running daemon, a route added through the management API keeps its records, and after a restart
      `aggregate_records` gives the right total over REST, MCP and A2A.
- [x] A changed or removed `records` block, `retention_policy` or `subject_id_expr` applies at run time,
      without a restart.
- [x] A lineage setting that the instance cannot honour is refused at the write.
- [x] A route that keeps records under a canonical name without a strict check against that contract is
      refused, with the reason, from a file and through the management API.
- [x] `aggregate_records` and `query_records` fail when a kept bill has no amount, and when one has no
      status, over REST, MCP and A2A.
- [x] For each rule, switching it off makes a test fail.

**Outcome.** Built 2026-12-27. Pull request #243 (branch `m11.7-kept-records`, from master at c806713). Commits, in order: b4ed983 (this plan and ADR 0008), 9625033 (code, tests and docs), bd5df78 (two tests made to fail when their rule is off), 56f6082 (`dimctl validate` and the studio), and then this Outcome. The ready gate at 56f6082, with Postgres 16 and without `-milestone`: READY (2300 tests passed, 28 allowed skips, 45 packages expected). Not verified: that is for a fresh session.

*What was built:*
- **One place keeps the settings.** `internal/factory/records.go` read them from the file once, at startup, which is issue #242. Now each route's settings are set when it is built, wherever it comes from, and are held by route version.
- **The check on canonical records** is `internal/factory/records_check.go`. It runs when a route is built, and in `dimd validate`, `dimctl validate`, the studio, the agent's validation and a management API write.
- **Reads look for a missing required field** in the latest version of every kept record of the name asked for, with a path built from the schema (`internal/recordquery/required.go`). The path is a parameter, not SQL text.

*Which test covers what:*
- Issue #242 on the running daemon: `TestARouteAddedThroughTheAPIKeepsItsRecordsAcrossARestart` in `internal/daemon`. It adds a route through the management API, sends it the captured bills, and gets 2,550.00 on six bills over REST, MCP and A2A. After a restart it sends one more, and gets 3,350.00 on seven. It also checks the retention policy and hashed subject in the lineage store, before and after.
- Changes at run time: `TestWhatIsKeptChangesWithARunningRoute`, for a file route and an API route: a changed and a removed `records` block, `retention_policy` and `subject_id_expr`, a reload, and a refused route from the API, a reload, the database and the file.
- A change is stored: `TestVersionCoversWhatIsKeptAndHowItIsChecked` and `TestAChangeToWhatIsKeptIsStored`.
- Lineage settings that cannot be honoured: `TestLineageSettingsTheInstanceCannotHonourAreRefused`, `TestLineageSettingsAreCheckedAtLoad`, and for the log `TestSettingsThatKeepNothingAreLogged`.
- The strict check: `TestCanonicalRecordsMustBeCheckedStrictly`, `TestRegistrySchemaUnderACanonicalNameIsCompared`, `TestUncheckedCanonicalRecordsAreRefusedAtTheWrite` and `TestValidateChecksWhatARouteKeeps`.
- What is kept, and under which route: `TestAFailedMessageIsNotKeptAsARecord`, `TestRecordsBelongToTheRouteThatProcessedTheMessage` and `TestMessagesKeepTheSettingsOfTheirRouteVersion`.
- A missing amount and a missing status, over REST, MCP and A2A: `TestARecordMissingARequiredFieldFailsTheRequest`, with `TestMissingNamesTheRequiredField`.

*Switched off, one at a time:* 53 changes, and a named test failed for every one. In the full run before that, two of the daemon cases ended with an error but no named test. They were caught by name in three runs after it; the cause was found after the first review (below). The two live daemon tests passed 18 of 18 runs, six at a time, with the race detector.

*Found while building, and fixed here because item 1 or 2 needs it:*
- A route's version hash left out its contracts, contract steps and lineage settings. A write that changed only those was answered with success and dropped.
- Routes in the database started only at the first poll, after the sources. After a restart, the first messages for them were lost to the route.
- A failed message was kept as a record when the error path targets a sink the route also delivers to. It would have put an unchecked bill under `bill.v1`.
- After a `route` step, records and lineage were looked up under the target's name, not the route that ran.
- A `retention_days` above 106,751 overflowed. The schema now refuses it.

*Existing routes and records:* ADR 0008 has the whole answer. In short: a file route that keeps canonical records unchecked stops `dimd` from starting, with the reason; one in the database is not started, and logged; a reload keeps the old route running. Records already kept are not touched, and one that is missing a required field makes reads of its name fail until it is replaced, expires or is deleted.

*Known gaps:*
- Reads look for missing required fields and for nulls, not for every way a record can break its contract. A wrong value in a field, such as an unknown status, is still only noticed as before M11.7. New records are checked in full before they are kept.
- One old bad record fails every request for its name.
- A lineage policy that an expression gives is known only per message, so a name that is not configured still falls back to `default`, with a warning (decision 0005).
- A file with lineage settings, or a `records` block, on an instance that keeps neither still runs, with a warning in the log.
- A schema in a registry is compared when a route is written through the management API and when it starts, but not when a file is validated. `dimd` then refuses to start on the file.
- The settings of a route's earlier versions stay in memory until the daemon stops.
- A count over 20,000 copies of one captured bill took about 0.3 seconds, with this check included. Larger tables were not measured.

*After the first review* (`design/reviews/2026-12-27-M11.7.md`, Not ready at 3113746, two issues), the owner agreed to fix both here, with the notes:
- **Issue 1, the start order.** `TestARouteAddedThroughTheAPIKeepsItsRecordsAcrossARestart` now makes the read of the routes take a second after the restart, so a route that starts after the sources misses the first bill every time.
- **Issue 2, the warning at start.** `TestTheDaemonWarnsAtStartOfSettingsThatKeepNothing` runs the daemon with neither store.
- **Notes 1 and 2:** `abac` after the contract step is in `TestCanonicalRecordsMustBeCheckedStrictly`, and an unknown kind of step in `TestAnUnknownStepKindMayChangeTheRecord`. **Note 3** is corrected in Known gaps.
- **The live test was unreliable on this machine.** Its helper could pick the same port twice, and then stopped the daemon so early that the test program ended without naming a failure. That is what the two unnamed endings were. It now takes different ports outside the system's own range: 360 starts passed, three at a time, where at least 10 of about 360 had failed.

Only tests changed, in 97af839 and d4243b1. With the switch-offs from before, 60 changes were made one at a time, among them the reviewer's four, and a named test failed for every one. The ready gate at d4243b1, without `-milestone`: READY (2302 tests passed, 28 allowed skips, 45 packages expected). Not verified again: that is for a fresh session.

*After the second review* (same file, Not ready at 3156f39, one issue), the owner agreed to fix it and its notes 1 to 4 here. Both reviews had found rules that were tested, but not their connection to the daemon, so every connection this milestone added was listed and switched off too:
- **Issue 1, lineage off.** `TestAnInstanceWithoutLineageRefusesItsSettings` runs the daemon with a database and no lineage, and each of the three settings is refused over the API with 422.
- **Notes 3 and 4, missing warnings. This changes the code:** the warning about settings that keep nothing is now logged whenever a version of a route starts, so also after a reload and for a route from the database. Before, it was logged for the file's routes at startup only.
- **Note 2:** `TestTheDaemonWarnsOfSettingsThatKeepNothing` (which replaces the test named above) runs with only one of the stores off, so swapped inputs fail it. **Note 1:** a different `title`, `description`, `$comment` or `x-` key is in `TestCanonicalRecordsMustBeCheckedStrictly`.
- **Found by listing the connections:** a route whose lineage settings cannot work was not refused at a reload on an instance with neither store; it is now, in `TestABuildRefusesLineageSettingsThatCannotWork`. No test failed when the database was applied before the file at start; `TestAChangedFileAppliesAtStartWithoutThePoll` does.

The code is in 414e7d8 and the commits before it, and 3f5feb1 makes the new live tests wait for the daemon, not only for its port. 79 changes were switched off one at a time at 3f5feb1, and a named test failed for every one. The ready gate there, without `-milestone`: READY (2307 tests passed, 28 allowed skips, 45 packages expected). The new live tests were also repeated under load: with eight copies at once, one start failed because its port was in use, and with two copies none did. What held that port was not found; the other copies are the likely cause. Not verified again: that is for a fresh session.

*After the third review* (same file): Ready at bd6673c, with all six acceptance lines proven, so their boxes are ticked. Three conditions that no test covers are in its notes; the reviewer does not count them as rules of this milestone.

*Left over, not fixed (outside this milestone):*
- The version hash also leaves out function, split, aggregate, claim check and claim resolve steps, the `authorize` decision point, `domain` and `openlineage`. A management API write that changes only one of those is answered with success and dropped: issue #244.
- `openlineage` on a route added through the management API is ignored when no route in the file exports.
- When the only route of a source is disabled, its messages go to the default route.
- The `wiretap` step copies nothing, because no sink is connected to it (found by the third review): issue #245.

---

### M11.3 Invoice v2 and credit memos (QuickBooks Online)

**Depends on:** M11.1 and M11.2.

**Scope:** `invoice.v2.schema.json`, with the same shared changes as `bill.v1`, and `discount_minor`. Two
QuickBooks Online templates: `invoice_v2` for invoices and `credit_memo` for credit memos. `invoice.v1`,
its templates and `payment.v1` stay as they are. The Xero templates are M11.8.

- **Account.** A sales line carries its own account (`ItemAccountRef`), and `lines[].account` is read from
  it. The item's current account is never used: it differs on 10 of the 63 captured lines.
- **Discount.** `discount_minor` is 0 when there is none. Subtotal less discount plus tax is the total.
- **Quantity and price** may be null (invoice 1009).
- **Subtotal** is QuickBooks' own subtotal row. Invoice 1013 has that row and no lines: it is kept, with an
  empty list.
- **Amount paid** means settled, not money received. It includes credits (1038) and deposits (1039). A
  deposit has no payment record.
- **Credit memos** are `type: credit_note` with positive amounts and no due date. The amount paid is the
  part used and the amount due the part left. `preceding_reference` is null, because QuickBooks does not
  say which invoice one corrects.
- **Known gap, documented and not fixed here:** `payment.v1` can't show a credit, so adding up `applied_to`
  overstates the money received. A `payment.v2` is proposed under "Later".

**Design note:** `invoice.v2` in `design/canonical-ap-records.md`.

**Acceptance criteria:**
- All 33 invoices and 3 credit memos in the captures are accepted by `invoice.v2`, and each adds up:
  subtotal less discount plus tax is the total, the lines add up to the subtotal (except 1013, which has
  none), and paid plus due is the total.
- Golden tests cover a discount (1012 and 1015), a line with no quantity or price (1009), an invoice with
  no lines (1013), an invoice settled partly by a credit (1038), one with a deposit (1039), and a credit
  memo unused (1041) and used (1040).
- A test proves that every captured line's `account` is the line's own, and that it differs from the
  item's current account on 10 of the 63 invoice lines.
- Credit memos map to `type: credit_note` with positive amounts, a null `due_date` and a null
  `preceding_reference`.
- A test joins the captured payments to the invoices, and shows what is settled without money: the credits
  on 1038 and 1025, and the deposit on 1039.
- The schema and the docs say that the amount paid is what is settled, and describe the `payment.v1` gap.
- Existing `invoice.v1` routes and tests are unchanged.

**Capture:** `invoice.json`, `creditmemo.json` and `payment.json`, taken 2026-12-28.

**Outcome.** Built 2026-12-28. Pull request #253 (branch `m11.3-invoice-v2`, from master at 4ac0dcf). Commits, in order: 7eaae7b (Plan changes and design), 379af3b (schema, templates, fixtures and tests), and then this Outcome. The ready gate at 379af3b, with Postgres 16 and without `-milestone`: READY (2537 tests passed, 28 allowed skips, 45 packages expected). Not verified: that is for a fresh session.

*What was built:* `invoice.v2`, and the QuickBooks Online `invoice_v2` and `credit_memo` templates. `invoice.v1`, its templates and `payment.v1` are unchanged. The QuickBooks `payment` template gained a comment about the known gap, and its mapping is the same.

*Which test covers what:* in `internal/templates/`, `TestEveryMappingReproducesItsGolden` covers the eight documents that the acceptance criteria name, and credit memo 1026, which has no class, location or tax. In `invoices_v2_test.go`:
- `TestEveryCapturedInvoiceAndCreditMemoAddsUp` maps all 33 invoices and 3 credit memos, and checks the sums. Only 1012 and 1015 have a discount, and only 1013 has no lines.
- `TestSalesLineAccountsAreTheLinesOwn` covers all 63 lines, and the 10 on which the item's account differs.
- `TestCreditMemosAreCreditNotes` covers the type, the positive amounts, the part used and left, and what is null.
- `TestAmountPaidIsSettledNotReceived` joins the 18 payments to the invoices. Only the 40.00 deposit on 1039 has no payment. Payments 162 and 74 are 0 and settle 154.00, which is the credit used.
- `TestInvoiceV2SaysWhatPaidMeans` covers the wording in the schema.
- `TestSalesDerivedCases`, `TestSalesRefuseWhatTheyCannotMap` and `TestPublishedInvoiceMapsToV2` cover what no capture shows.

`TestPayablesContracts` covers the schema, `TestPayablesSources` the queries, `TestListsAreListsWhateverTheirLength` the lines, and `TestPayablesPassTheRouteContractStep` the translate and contract steps.

*Switched off, one at a time:* 286 changes, 171 to the schema and 115 to the two templates. A test failed for 284. The other two were one gap in both templates, a document with a discount and no lines; `TestSalesDerivedCases` now fails for them.

*Changed from the plan, and why (for the owner to confirm):*
- **A record that does not add up is refused**, as a bill payment is. Subtotal less discount plus tax must be the total, and when there are lines, those that the mapping reads must add up to the subtotal. A line of any kind counts, whether or not it has an amount. Without this, an invoice with a bundle could be delivered with lines missing.
- **`number` may be null**, as on `bill.v1`.
- **`payment_terms` is the term's name.** An invoice carries it, unlike a bill.
- **More was cleaned than the test data rules named:** customer names that are a person's name or a street address, and a first name in a payment's note.
- **No task checkboxes.** The section has no task list, so nothing was ticked.

*Known gaps:*
- `payment.v1` can't show a credit, as above.
- An invoice whose money is on a bundle (`GroupLineDetail`), or on any other kind of line that the mapping does not read, is refused. So is one with more than one subtotal row, because the rows are added. No capture shows either.
- A voided document has amounts of 0, so its status would be `paid`, not `void`, as on `bill.v1`. No capture has one.
- A line of text with no amount is left out.
- As in M11.1, the source blocks are outlines and would not load as routes: QuickBooks query paging is missing.

*After the first review* (`design/reviews/2026-12-28-M11.3.md`, Ready at ced568e), the owner asked for its note 1 to be fixed (d71ab75). When the only lines were of a kind that the mapping does not read and had no `Amount`, the document was kept with an empty list and no sign that a line was missing. This Outcome had said that a bundle was always refused, which was wrong. Such a document is now refused, and so is one whose only line does not say its kind. `TestSalesRefuseWhatTheyCannotMap` covers the three cases, and failed for each before the fix. The switched-off changes were made again: 290, and a test failed for every one. The ready gate at d71ab75, without `-milestone`: READY (2543 tests passed, 28 allowed skips). The templates changed, so the milestone needs a full verification again.

*Left over:* `payment.v2`, proposed under "Later", for the owner to decide.

---

### M11.9 Kept records match the books: deletions and open records

**Depends on:** M11.4 and M11.7. Placed before M11.8. Needed before a customer's beta: the harness's overview
(its phase 25) reads totals from kept records.

**Origin:** two known gaps of M11.4, raised by the harness's semantic layer design (section 11, items 7 and 8)
on 2026-12-28. Agreed by the owner.

**Scope:** a total over kept records must not count a record the books no longer have, and must not lose a
record the books still owe.

1. **Deletions.** QuickBooks Online's query API leaves deleted records out, so today a bill deleted in
   QuickBooks counts until its retention ends. The QuickBooks routes also read QuickBooks' change data
   capture feed (`/cdc`), which reports changes within the last 30 days and gives a deleted entity a status of
   `Deleted`. A deletion is kept as the record's last version: reads no longer count it, and `get_record`
   and `get_lineage` show when and how it was deleted. The feed is polled well inside its 30-day window.
2. **A sweep for missed deletions.** If dim was stopped for longer than the feed's window, a sweep compares
   the ids of kept records that still count with a full query of the source, and marks as deleted those the
   source no longer has. It runs after any gap longer than the window, and on demand.
3. **Open records outlive retention.** A record that is still open (for a bill or invoice, an amount due above
   zero; for a credit, an amount not yet applied) is not removed by its route's `retention_days`. Retention
   starts when it closes: paid, voided, applied or deleted.
4. Other vendors' templates say how they show a deletion or void (Xero's `DELETED` and `VOIDED` statuses map
   to `void` or a deletion), so the same rules hold when M11.8 lands.

**Acceptance criteria:**
- [ ] A bill deleted in an Intuit sandbox company stops counting in `aggregate_records` within one poll of the
      feed, and `get_lineage` shows its deletion. Tested from captured feed payloads in `testdata`.
- [ ] A deletion that happened while dim was stopped for longer than the feed's window is caught by the sweep.
- [ ] A bill still owed after its route's `retention_days` still counts; once paid, it is removed
      `retention_days` after it was paid.
- [ ] A vendor credit not yet applied counts until it is applied, whatever its age.
- [ ] Switching off each rule makes at least one test fail.
- [ ] The ready gate passes for M11.9.

**Outcome.** (to fill in)

---

### M11.8 Xero templates

**Depends on:** M11.3. Placed after it.

**Scope:** Xero templates for `bill.v1` (`ACCPAY` and `ACCPAYCREDIT`), `bill_payment.v1`, `vendor.v1`
(`IsSupplier`), `account.v1` and `invoice.v2` (`ACCRECCREDIT`), with tracking categories as class and
location. `invoice.v1` and its templates stay until no route names them.

**Acceptance criteria:**
- A test proves a QuickBooks bill and a Xero bill for the same business facts produce the same
  `bill.v1`, as M7.4 did for invoices.
- Credit notes map to `type: credit_note` with positive amounts and `preceding_reference` where the
  app links one.
- Existing `invoice.v1` routes and tests are unchanged.

---

### M11.4 Records read API: filter, group and sum

**Depends on:** M8.6 and at least one canonical record kept by a route (true today).

**Scope:** `aggregate_records` and `query_records` on the management API, MCP and A2A, as specified in
`design/records-read-api.md`: the fixed vocabulary of operators and measures, canonical field paths
checked against the schema before any SQL is built, line-level grouping, as-of time and lineage on
every response, row and time limits with `truncated`, and `as_of` refused until dim keeps history.

**Acceptance criteria:**
- Both operations need `records:read`; a call without it is refused before the database is consulted.
- An unknown field, or a sum over a non-number, is an error naming the field.
- A property test shows `aggregate_records` equals filtering and summing `query_records` pages in
  memory, over generated `bill.v1` records.
- Field paths reach SQL only as fixed JSON path expressions with parameters; a test with a hostile
  field name is refused at validation.
- The conformance test against the official MCP client SDK (M8.6) covers both operations.

**Outcome.** Built 2026-12-26. Pull request #241 (branch `m11.4-records-read`, from master at d153c33). Commits, in order: 05490bb (Plan changes, design, and the plan for M11.6), c127d0c (code, migration, tests and docs), and then this Outcome. The ready gate at c127d0c, with Postgres 16 and without `-milestone`: READY (2201 tests passed, 28 allowed skips, 45 packages expected). Not verified: that is for a fresh session.

*What was built:* `internal/recordquery` checks a request against the canonical schema and turns it into a plan; `internal/pgstore/records_query.go` runs the plan in one read-only transaction; the management API serves both operations over REST, MCP and A2A. Migration 0008 adds an index on `records (schema_name, expires_at)`. `DIM_RECORDS_MAX_ROWS` (default 500) and `DIM_RECORDS_TIMEOUT_MS` (default 5000) set the limits, and a bad value stops the start.

*Which test covers what,* in `internal/management/`. Each of the first five runs over REST, MCP and A2A, on the captured bills of M11.1 and M11.2:
- One currency: `TestMoneyNeedsOneCurrency`.
- One type: `TestMeasuresNeedOneType`. `TestOwedKeepsCreditNotesApart` checks the figure: 2,550.00 owed on six open and partly paid bills, and DIM-5's 50.00 in a row of its own.
- Limits: `TestLimitNeverCutsATotal`, `TestRowCapIsConfigured` and `TestTimeLimitFailsTheRequest`. In `internal/daemon`, `TestReadLimitsFromEnvironment` and `TestManagementUsesTheConfiguredReadLimits`.
- Null keys: `TestLinesWithoutAReferenceAreTheirOwnGroup`.
- Latest version, once: `TestARecordCountsOnceAtItsLatestVersion` and `TestABillAndACreditWithOneIDAreTwoRecords`.
- The role, before the database: `TestRecordQueriesNeedTheRole`.
- Unknown fields, sums over a non-number and hostile names: `TestWrongRequestsAreRefusedBeforeTheDatabase`.
- Totals equal adding up the queried pages: `TestAggregateEqualsAddingUpTheQueriedRecords` (6 sets of generated bills, 40 requests each).
- The official MCP SDK client calls both: `TestOfficialSDKClientAggregatesAndQueries`.
- The example in the design note: `TestDesignNoteExample`.
- In `internal/recordquery`, `TestEveryCanonicalSchemaLoads` checks that every canonical record can be asked about, and that every one with money has a currency.

*Switched off, one at a time:* 87 changes, and a test failed for every one. For the five agreed rules, the test failed over each of the three transports. One more change, making the transaction writable, fails no test: nothing in it writes. The changes made after the first review are listed there.

*Changed from the plan, and why:*
- **The type rule covers quantities too**, not only money: a credit note's quantities are positive like a bill's.
- **REST endpoints**, `POST /v1/records/aggregate` and `/v1/records/query`. The design note asked for HTTP as well as MCP and A2A.
- **A condition on a line field makes the whole request line-level**, so a measure of a document field is then refused.
- **A record is known by its source system, its id and its type**, because `bill.v1` holds both bills and credit notes, and an app may give one of each the same id.
- **A sum, minimum, maximum or average of nothing is null**, not 0.
- **A record that does not fit its contract fails the request**, when the request reads the bad field or the record has no source id.
- **A2A passes numbers on as they were written**, for every operation. Before, a large one was rounded.
- **No task checkboxes.** The section has no task list, and its acceptance criteria have no boxes, so nothing was ticked.

*Known gaps:*
- The latest version is the one dim read last. A dead letter replayed after a newer version was delivered may count as the latest.
- A record past its route's `retention_days` leaves the totals although a bill may still be owed. When two routes keep the same record for different times, the newest version may expire first and an older one then counts.
- A record deleted in the app counts until its retention ends.
- When an update is refused by its template or contract, it goes to the dead letters and the version before it goes on counting, with no sign in the totals.
- Records kept before the router fix have no route version, so `lineage.routes` shows them as `name@` until they expire.
- Each page of `query_records` shows the records as they stand when it is read, so an update between pages can move a record past the cursor.
- Conditions read every kept record of that name. It was not measured on a large table.
- The live tests need free local ports. On a machine with few (4,096 on the one used), several test runs at once made daemon tests fail with "address already in use".

*After the first review* (`design/reviews/2026-12-27-M11.4.md`, Not ready at c5a2c84, three issues), the owner asked for all three to be fixed here, with tests for the six changes that no test noticed:
- **Issue 1, records with an empty list were not counted.** They are now, in `TestRecordsWithAnEmptyListStillCount`, on the captured bill payments and over the three transports. The property test had the same mistake in its own adding up, and no longer does.
- **Issue 2, no route version.** The router now sets it: `TestMessagesCarryTheVersionOfTheRouteThatProcessesThem`, and on a kept record in the running daemon `TestFunctionRouteRunsThroughTheDaemonAndFollowsAPinChange`.
- **Issue 3, text after a request was ignored.** It is refused, and so is a name given twice: `TestARequestIsReadWholeAndOnce`.
- **The six gaps (note C):** `TestAReadSeesTheRecordsAtOneMoment`, `TestPartsAreCapped`, `TestCursorValuesAreChecked`, `TestAPageHas100RecordsUnlessTheRequestOrTheCapSaysOtherwise` and `TestDefaultReadLimits`.
- **Also:** `TestTheRoleIsCheckedBeforeTheDatabaseIsUsed`, with a database configured; and a cursor with a zero byte is now refused as a wrong cursor (note D). Note A is in Known gaps.

The fixes are in 841ed17. 24 more changes were switched off one at a time, and a test failed for every one. The ready gate at 841ed17, without `-milestone`: the first run was NOT READY, with three tests of `internal/daemon` and `internal/factory` failing while other programs held most of the machine's local ports. Run again with its own network ports, on the same commit: READY (2216 tests passed, 28 allowed skips, 45 packages expected). Not verified again: that is for a fresh session.

*Left over:* none new. Items are M11.6.

---

### M11.6 Items (QuickBooks Online)

**Depends on:** M11.2. Placed after M11.4.

**Scope:** `schemas/canonical/item.v1.schema.json` with the item's id (`source`), `name`, `full_name`,
`active`, `parent`, the app's own item type copied verbatim (`source_type`), and its expense, income and
asset accounts as references, each null when QuickBooks sends none. Prices, costs and quantities are left
out. A QuickBooks Online `Item` template, whose query asks for inactive items too. A bill line's `account`
stays null for item lines: dim never fills it in. QuickBooks returns categories as items: they are kept,
with `source_type` "Category" and all three accounts null. Names are copied as sent, including the
"(deleted)" that QuickBooks adds to an inactive item's name.

**Design note:** `item.v1` in `design/canonical-ap-records.md`, which says how a consumer works out a
purchase's account, that a category can't be bought, and that items are matched by id, never by name.

**Acceptance criteria:**
- Golden tests cover a stock item, a service with an expense account, a service without one, a non-stock
  item, an inactive item, a sub-item and a category.
- A test joins bill lines to items: Computer repair (19) gives Purchases (78), and Pump (11) and Rock
  Fountain (5) give Inventory Asset (81). Pump joins by id: the bill line calls it "Pump", and the item's
  full name is now "pumps:Pump".
- A test proves that every parent in the capture points to a kept item.

**Capture:** `item-2.json`, taken 2026-12-27 with inactive items included. It has a non-stock item (20), an
inactive item (21), and a sub-item (11) whose parent is a category (22). The capture of 2026-12-26 had
none of these.

**Outcome.** Built 2026-12-27. Pull request #249 (branch `m11.6-items`, from master at 10d5f8f). Commits, in order: 4b22a22 (Plan changes and design), 728d4ea (schema, template, fixtures and tests), and then this Outcome. The ready gate at 728d4ea, with Postgres 16 and without `-milestone`: READY (2334 tests passed, 28 allowed skips, 45 packages expected). Not verified: that is for a fresh session.

*What was built:* `item.v1`, and the QuickBooks Online `item` template, which asks for inactive items too. The bill templates are unchanged, so an item line's `account` is still null.

*Which test covers what:* in `internal/templates/`, `TestEveryMappingReproducesItsGolden` covers a stock item (5), a service with an expense account (19), a service without one (4), a non-stock item (20), an inactive item (21), a sub-item (11) and a category (22). In `items_test.go`:
- `TestEveryCapturedParentIsAKeptItem` maps all 22 items of the capture and finds each parent among them. The capture has one: Pump's, the category "pumps".
- `TestBillLinesJoinToItemsById` joins every item line of the committed bills to its item, and works out the account as the design note says: 19 gives Purchases (78), and 11 and 5 give Inventory Asset (81). The bill says "Pump", and the item's full name is "pumps:Pump".
- `TestItemNamesAreCopiedAsSent`, `TestItemTypesPassThroughUnchanged`, `TestItemReferences` and `TestItemsMissingWhatTheyMustHaveAreRefused` cover what no capture shows.

`TestPayablesContracts` covers the schema, `TestPayablesSources` the query, and `TestPayablesPassTheRouteContractStep` the translate and contract steps.

*Switched off, one at a time:* 87 changes to the template and the schema. A test failed for 86. The other, an expense account filled in from the asset account, had no test; `TestItemReferences` now fails for it.

*Changed from the plan, and why:*
- **The three changes of 2026-12-27** in Plan changes: categories, names as sent, and the two joins.
- **The whole capture is committed**, as `item.capture.json`, because a test of every parent needs every item. It holds no contact details, user ids, company id or tokens, so nothing in it is replaced.
- **An account or parent with no id is refused**, by the rule of M11.2.
- **No published sample for `Item`.** The sandbox capture covers it.
- **No task checkboxes.** The section has no task list, and its acceptance criteria have no boxes, so nothing was ticked.

*Known gaps:*
- The capture has one level of parents, and no bundle (QuickBooks type "Group").
- As in M11.1, the source block is an outline and would not load as a route: QuickBooks query paging is missing.

*Left over:* none.

---

### M11.5 EN 16931 tag conformance

**Scope:** a test over every canonical schema: each `x-en16931` value is a well-formed business-term or
business-group id (`BT-n` or `BG-n`), no id appears twice in one schema, and the tags on `bill.v1` and
`invoice.v2` agree for the fields they share.

**Acceptance criteria:**
- The test runs in CI and fails on a malformed or duplicated tag.
- `docs/schemas` lists each canonical record with its fields and tags, generated from the schemas.

**Outcome.** Built 2026-12-29. Pull request #256 (branch `m11.5-tag-conformance`, from master at 2a3f094). Commits, in order: 0b8ad22 (test), aece4f9 (generator and docs), 1706cb3 (fix review issues), d663d22 (gofmt, usage comment and Outcome typo), and then this Outcome and the review. The ready gate at d663d22, without `-milestone`: READY (2566 tests passed, 28 allowed skips, 46 packages expected). The review, `design/reviews/2026-12-29-M11.5.md`, says Ready at d663d22, after a first Not ready at 629f31d.

*What was built:* `schemas/en16931_test.go` (the conformance test) and `schemas/generate_schema_docs.go` (the generator), plus the generated `docs/schemas/canonical-records.md`. No canonical schema changed.

*Which test covers what:* in `schemas/`, `TestEN16931TagConformance` walks every canonical schema and checks that each `x-en16931` value matches `^B[TG]-[0-9]+$`, that no tag is duplicated within a schema, and that the value is a string (not a number, list, null, object or boolean). It runs once per schema file. `TestBillInvoiceTagAgreement` compares `bill.v1` and `invoice.v2`: every top-level field tagged in both carries the same tag.

*Changed from the plan, and why:*
- **Non-string tags fail the test.** A value like `9`, `["BT-9"]` or `null` was silently ignored before. That hid a real problem, so it is an error now.
- **No task checkboxes.** The section has no task list, so nothing was ticked.

*After the first review* (`design/reviews/2026-12-29-M11.5.md`, Not ready at 629f31d, two issues), both were fixed. Issue 1: the generator did not read `items.required` for array schemas, so nested fields like `lines.quantity` showed "no" in the Required column. Issue 2: a non-string `x-en16931` value passed the test instead of failing. Five of seven notes were left open by the reviewer; none blocks. Note 3 (`BT-0` counts as well-formed) is harmless: `BT-0` passes every test in `schemas` and `internal/templates`.

*Known gaps:*
- `TestBillInvoiceTagAgreement` compares only top-level fields tagged in both schemas. `TestPayablesContracts` lists each schema's expected tags separately, so a mismatch in a line field or a field tagged in only one schema is still caught.
- The test skips when either schema file is missing, rather than failing. The ready gate would refuse an unlisted skip.
- Nothing checks that `docs/schemas/canonical-records.md` is up to date after a schema change. The plan does not ask for one.

*Left over:* none.

---

## Later, as harness workflows need them

`classification.v1` (the lists of classes, departments, locations and tracking categories, for the
harness's onboarding discovery), `product.v1` and stock levels (the overview's stock tiles),
`purchase_order.v1` (three-way reconciliation), and bank transactions shaped on ISO 20022 `camt.053`
statement entries (reconciliation). Each gets its own design note before it becomes a milestone.

**`payment.v2`** (proposed 2026-12-28, not built). When a customer's credit is used, QuickBooks makes a
payment of $0 that settles an invoice, and `payment.v1` has no place for the credit. The proposal is
`payment.v1` plus two fields:

- `credits_applied`: the credit notes used in the payment, each with `credit` `{system, id}` and a positive
  `amount_minor`, as on `bill_payment.v1`. Empty when none is.
- `unapplied_minor`: money received and not yet set against anything (QuickBooks `UnappliedAmt`), 0 when
  there is none. Unlike a bill payment, a customer's payment may be more than what is owed.

`amount_minor` stays the money received. The `applied_to` amounts less the `credits_applied` amounts, plus
`unapplied_minor`, are `amount_minor`, and a payment for which that does not hold is refused. A deposit
taken on an invoice has no payment record, so `payment.v2` would not show it either.

## Retired

- **M10.3, a home for meanings.** Decided 2026-12-24 in the harness (ADR 0016, CX-8): meanings live in
  the harness's semantic layer. dim builds no `TermStore` and no `term` impact target.

## Plan changes

| Date | Change | Reason |
| --- | --- | --- |
| 2026-12-24 | Phase 11 written, M10.3 retired. | The harness's semantic layer needs AP records and filtered reads from dim; meanings stay in the harness (its ADR 0016). |
| 2026-12-24 | M11.0 added: the ready gate and independent verification of each milestone, with `REVIEW.md`, `CLAUDE.md` and the `verify-milestone` skill. | The owner wants the harness's rigor in dim, which the harness depends on. |
| 2026-12-24 | Proposed, not agreed: the Kafka integration test's may-skip line (`TestKafkaSourceBasic`) warns on every run because the default gate never compiles the `integration` tag. Proposal: let may-skip.txt mark tag-only tests, so the gate does not warn about them. | Found while building M11.0 (PR #231). Needs the owner's agreement before it becomes a milestone. |
| 2026-12-24 | Proposed, not agreed: in CI the PR checkout is the merge ref, so a master commit that lands after the branch point counts as a behavior change for `-milestone`, and the milestone needs re-verifying. Proposal: compare against the PR head SHA, or accept the re-verification. | Found while building M11.0 (PR #231). The current behavior fails closed. |
| 2026-12-25 | Done (PR #232, merged): bump the Go toolchain to 1.26.12 and `golang.org/x/net` to v0.64.0 (`go.mod`, `ci.yml`), so `govulncheck@latest` passes again. | Found while building M11.0 (PR #231): the step fails on advisories for Go 1.26.11 (GO-2026-7037, 7039, 7049, 7051, 7052), and the job stops there. Agreed by the owner and merged as #232 before M11.0 resumed. |
| 2026-12-24 | Changed M11.0 acceptance line 4 from "switching each rule off makes at least one test fail" to a test for each rule listed under "Rules under test" in the Outcome. Owner-agreed after four verification rounds (REVIEW.md: after three rounds, ask the owner). | Each round found more untested rules; the owner chose to narrow the claim to a fixed, listed set rather than keep adding mechanisms. |
| 2026-12-25 | Reworded M11.0 acceptance line 4 to: "Each rule listed under 'Rules under test' has a test that fails when it is switched off. Known untested rules are listed; that list need not be complete." Agreed by the owner. | The earlier wording needed the list of untested rules to be complete, and each verification round found another one to add. |
| 2026-12-25 | Added outside any milestone (branch `gitattributes`): a `.gitattributes` that keeps text files on LF in every checkout, Windows included, and a ready-gate fix so that a review file with CRLF line endings is read like one with LF. No committed file had CRLF, so nothing was renormalized. Agreed by the owner. | On a Windows checkout with CRLF, the gate refused a correct review: it read the verdict as `Ready\r` and found no `**Verified at:**` commit. |
| 2026-12-25 | M11.1: `payment_terms` on a QuickBooks bill is null. Looking the term up by its id is left-over work. Agreed by the owner. | A QuickBooks bill carries only the term's id (`SalesTermRef.value`), not its name. |
| 2026-12-25 | M11.1: `order_reference` is `{system, id, name}` or null, not a string. For QuickBooks, `id` is the linked purchase order's id and `name` is null; the id is never presented as the order number. Agreed by the owner. | `LinkedTxn` gives the order's internal id, not the number people use for it. |
| 2026-12-25 | M11.1: `number` on `bill.v1` is required but may be null, and is null when `DocNumber` is missing. The app's id is never substituted. Agreed by the owner. | A made-up number would look like the vendor's invoice number. This settles open question 1 of the design note. |
| 2026-12-25 | M11.1: the QuickBooks bill, vendor credit and bill payment templates refuse a currency whose minor unit is not two decimals. Agreed by the owner. | Review issue 1: amounts are multiplied by 100, so yen came out 100 times too large and passed the contract. |
| 2026-12-25 | M11.1: `bill_payment.v1` gains `credits_applied`, the vendor credits used in the payment. Agreed by the owner. | Review issue 2: a payment using a credit said more was applied than was paid, with no sign of the credit. Adding it after v1 is in use would need a v2. |
| 2026-12-26 | Added outside any milestone (branch `review-recheck-rule`): `REVIEW.md` and the `verify-milestone` skill say what to do when something changes after a Ready verdict. If only tests or documents changed, or master was merged in, a fresh session re-checks what changed, confirms that no test was loosened, runs the ready gate and updates the `Verified at` commit. If master brought in code, schemas or templates the milestone uses, or the milestone's own changed, the full verification is repeated. The ready gate is unchanged. Agreed by the owner. | After a merge of master that changed one unrelated test file (PR #235), every acceptance line of M11.1 was verified again, because no rule said that less was enough. |
| 2026-12-25 | M11.1: a QuickBooks bill payment is refused unless its `applied_to` amounts less its `credits_applied` amounts equal the money paid. Asked for by the owner, who also confirmed the currency refusal and `credits_applied`. | Second review, note 1: a line linked to a journal entry, to a card credit or to nothing was left out without a sign, and the record then said more was settled than was paid. |
| 2026-12-26 | Agreed by the owner and done, outside any milestone (branch `currency-older-templates`; proposed 2026-12-25): the M7.4 QuickBooks and Xero invoice and payment templates refuse a currency whose minor unit is not two decimals, by the same list as the M11.1 templates. A test fails if any template's list differs from the others. The Stripe templates are unchanged. | They multiplied by 100 in the same way, so yen amounts were 100 times too large there too. Stripe already reports yen in whole yen and its templates do not multiply, so yen is right there. Found while checking, not changed: Stripe reports ISK and UGX with two extra zeros and MGA with no decimals, unlike ISO 4217, so those amounts come out 100 times too large (ISK, UGX) or too small (MGA). |
| 2026-12-26 | M11.2: `account.v1` also has `full_name`, from QuickBooks `FullyQualifiedName`. `name` stays the account's own name. A bill line's `account.name` is what QuickBooks sends, which is the full path. Agreed by the owner. | A bill line names its account by the full path, so without `full_name` the two records would not show the same name. |
| 2026-12-26 | M11.2: an item line on a bill has a null `account`. It is never guessed. Agreed by the owner. | QuickBooks names only the item on such a line. Spending by account misses these lines until items can be looked up. |
| 2026-12-26 | M11.2: `name` and `full_name` are copied as sent, including the " (deleted)" that QuickBooks adds to an inactive account's name. dim never strips or reads that ending: `active` is what says it. Consumers match accounts by id, not by name. Agreed by the owner. | Names repeat (two accounts are named "Installation") and change when an account is made inactive. |
| 2026-12-26 | M11.2: a reference that QuickBooks sends without an id (a line's account, class, location or item, or an account's parent) is refused, not read as null. A reference that is not sent is null. Confirmed by the owner after the review. | Null would say that there is none, when there is one that cannot be identified. |
| 2026-12-26 | M11.2: an account's `currency` is null when QuickBooks sends none, not the USD stub, and no currency is refused. Confirmed by the owner after the review. | An account holds no amounts, so nothing needs the guess, and there is nothing to multiply by 100. |
| 2026-12-26 | M11.4: a sum, minimum, maximum or average of money is refused unless the request filters to one currency or groups by currency. Agreed by the owner. | An amount in two currencies is not a figure. |
| 2026-12-26 | M11.4: the same goes for `type` on records that have one, so credit notes are never added to bills. dim does not subtract them itself: the caller does. Agreed by the owner. | Amounts are positive for both, so a plain sum counts a credit as money owed. What a credit is set against is a matter of meaning. |
| 2026-12-26 | M11.4: a limit may leave out whole groups, with `truncated` true, but never part of a group's total. If a time limit is reached, the request fails. Agreed by the owner. | Part of a total looks like a total. |
| 2026-12-26 | M11.4: lines with no account, class or location come back as their own group with a null key, never dropped. Agreed by the owner. | Item lines have no account (M11.2). Dropped, they would be missing from spending without a sign. |
| 2026-12-26 | M11.4: a record that was updated or delivered twice counts once, at its latest version. Agreed by the owner. | dim keeps each version it delivers, so a plain sum counts an updated bill twice. |
| 2026-12-26 | Added M11.6, Items (QuickBooks Online), after M11.4, planned only. It takes over the item left over from M11.2. Agreed by the owner. | A bill's item line names only its item, so a consumer needs the item's accounts to work out where the purchase was posted. |
| 2026-12-27 | M11.4: the router puts the route's version on every message, for every source. It is outside the records read API, and fixed in the same pull request. Agreed by the owner. | Review issue 2: sources left the version empty, so kept records and lineage did not say which version of a route made them. |
| 2026-12-27 | Added M11.7, Kept records can be trusted, before M11.6 and M11.3. Agreed by the owner. | Issue #242, found while verifying M11.4: a route added through the management API keeps no records, with no sign of it. The same review found that a route can keep records under a canonical name unchecked, and that a record missing a field is left out of a filtered total. |
| 2026-12-28 | Outside any milestone, on its own branch and pull request (`sandbox-budget-race`): `TestInstantiateWithinBudget` allows a sandbox call 10 ms when the race detector is on. Without it the budget is still 1 ms, which CI checks in its `Test` step. The ready gate runs the tests only with the race detector, so it checks the 10 ms. This loosens a test (`REVIEW.md`, high tier). Agreed by the owner. | The race detector makes the call about 7 times slower, and a busy CI machine took 1.10 ms with it (pull request #251, which changes nothing the sandbox uses). |
| 2026-12-28 | Outside any milestone, in the same pull request (`sandbox-budget-race`): `TestWhatIsKeptChangesWithARunningRoute` no longer takes "no record yet" to mean that a route has stopped keeping records. It checks that the bill ran under the new version of the route, and once the daemon has stopped, that no record was kept. No product code changes. Agreed by the owner. | A record is stored just after its bill is delivered, so on a slow machine a late record looked like none, and the test failed in CI (pull request #251, which did not cause it). |
| 2026-12-28 | Outside any milestone, on its own branch and pull request (`live-test-waits`): two live daemon tests wait for what they read. Only tests change. Agreed by the owner. | Each failed once in CI on the pull request of M11.6, which changes nothing they use. `TestAWriteTheInstanceCannotRunIsRefused` wrote a changed route to find out whether the route ran yet, and a write that came too early was accepted and became the route. `TestFunctionRouteRunsThroughTheDaemonAndFollowsAPinChange` read a message's record once the message was delivered, but the record is stored after that. |
| 2026-12-28 | Outside any milestone, on its own branch and pull request (`expression-panics`): a panic inside the expression library while a message is evaluated becomes an error of that message, which goes to the route's error path. It is caught in one place, `Evaluator.Eval`, which every step uses. In the same pull request, an `aggregate` step whose `output_expr` gives anything but an object fails that group, which goes to the error path. Agreed by the owner. | Found while verifying M11.3, and already on `master`. The library panics on some input that a sender can choose, nothing caught it, and the whole instance stopped. The `aggregate` step panicked in the same way when a group's data made its output text, a number, a list or null. |
| 2026-12-27 | Issue #244, outside any milestone, on its own branch and pull request: the route version covers every setting, and a management API write takes effect or is refused with the reason. Every route gets one new version: a file route at the next start, a route written through the API at its next write. Decision 0009. Agreed by the owner. | Found while building M11.7: the version hash left settings out, so a write that changed only one of those was answered with success and dropped. |
| 2026-12-27 | M11.6: the categories that QuickBooks returns as items are kept, with `source_type` "Category" and all three accounts null. The docs say that a category can't be bought, so a consumer listing items should leave them out. Agreed by the owner. | A sub-item's parent can be a category, as Pump's (11) is. Without the category, the parent could not be found. |
| 2026-12-27 | M11.6: an item's `name` and `full_name` are copied as sent, including the " (deleted)" that QuickBooks adds to an inactive item's name. The docs say to match items by id, never by name. Agreed by the owner. | The same rule as for accounts (M11.2). Names change when an item is made inactive or moved under a parent. |
| 2026-12-27 | M11.6: tests prove that every parent in the capture points to a kept item, and that Pump (11) still joins to its bill lines by id now that its full name is "pumps:Pump". Agreed by the owner. | The bill was captured before Pump was moved under a category, so its line still says "Pump". |
| 2026-12-28 | M11.3 is now `invoice.v2` for QuickBooks Online, with credit memos. The Xero templates it held move to a new milestone, M11.8, placed after it. Nothing is dropped. Agreed by the owner. | US businesses first: the QuickBooks part does not have to wait for the Xero templates. |
| 2026-12-28 | Outside any milestone, on its own branch and pull request (`xero-sales-only`): the M7.4 Xero invoice and payment templates ask Xero only for customer invoices (`ACCREC`) and payments of them (`ACCRECPAYMENT`), and both mappings refuse any other type. Agreed by the owner. | Xero returns supplier bills from the same endpoint as customer invoices, and supplier payments with customer payments. The templates mapped them all as sales, so a bill looked like money owed to the business. |
| 2026-12-28 | Outside any milestone, in the same pull request (`xero-sales-only`): the QuickBooks, Xero and Stripe invoice templates always give `lines` as a list, and every list in every template is tested with none, one and two entries where the app's record can hold them. A QuickBooks invoice, bill or vendor credit with no lines has a subtotal of 0 when its total is 0, and is refused otherwise. The lists were asked for by the owner. | With one line, the templates gave the line itself, and the contract refused the invoice. With none, the QuickBooks subtotal was missing, so the record was refused too. When the total is not 0, the money is on lines that the mapping does not read, and a record without them would be wrong. |
| 2026-12-28 | M11.3: a sales line's `account` is the line's own (`ItemAccountRef`), never the item's current account. Agreed by the owner. | The item's account can change after the sale. It differs on 10 of the 63 captured invoice lines. |
| 2026-12-28 | M11.3: `invoice.v2` has `discount_minor`, 0 when there is none. Subtotal less discount plus tax is the total. Agreed by the owner. | Invoices 1012 and 1015 have a discount, and without it their amounts do not add up. |
| 2026-12-28 | M11.3: a line's `quantity` and `unit_amount_minor` may be null. Agreed by the owner. | Invoice 1009 bills an expense on to a customer, and its line has neither. |
| 2026-12-28 | M11.3: an invoice with a subtotal and no lines is kept, with an empty list. The subtotal is QuickBooks' own subtotal row, not a sum of the lines. Agreed by the owner. | Invoice 1013 is one. It bills a statement charge, which QuickBooks links to and does not list as a line. |
| 2026-12-28 | M11.3: the amount paid on `invoice.v2` is what is settled, not money received. The schema and the docs say so. Agreed by the owner. | It includes credits (invoice 1038) and deposits (1039), and a deposit has no payment record. |
| 2026-12-28 | M11.3: a credit memo has positive amounts and no due date. The amount paid is the part used, and the amount due the part left. `preceding_reference` is null. Agreed by the owner. | QuickBooks does not say which invoice a credit memo corrects. |
| 2026-12-28 | M11.3: documented as a known gap: `payment.v1` can't show a credit, so adding up `applied_to` overstates the money received. A `payment.v2` is proposed under "Later", and is not built. Agreed by the owner. | When a credit is used, QuickBooks makes a payment of $0 that settles an invoice (payments 162 and 74). |
| 2026-12-28 | M11.9 added, before M11.8: kept records match the books (QuickBooks deletions through the change feed, a sweep for missed ones, and open records kept past their route's retention). Agreed by the owner. | Two known gaps of M11.4 would make the harness's overview count a deleted bill or drop one still owed. |
