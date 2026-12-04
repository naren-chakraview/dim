# M9.1 — Function registry and metadata: design for review

Status: **decided except Q5 (prompt storage).** Implementation starts once Q5 is decided.

## What exists today

- `internal/expr/functions.go`: an in-memory `Registry` of JSONata custom functions (plugin or
  WASM), keyed by name. It has no persistence, no versions, no hashes, no manifest.
- `internal/expr/wasm_runtime.go`: a Phase 1 stub: one shared wazero runtime, no memory or time limit.
  Replacing it is M9.2, not this milestone.
- `internal/pgstore`: the instance database, migrations 0001–0004. Nothing stores function bodies.
- Signing: none. The only verification code is inbound request auth (JWT, HMAC) and `authz`.
  There is no artifact signing, no key store and no trust list. M9.1 has to add one.
- The JSONata mapping engine does not bind registry functions (see `internal/expr/jsonata_spike.md`).
  A registered function is therefore not callable from a route yet. That is M9.2's job.

## Scope of M9.1

In: the tables, the manifest, content-addressed module storage, signature verification at
storage time, search, pinning by hash, usage counters (schema only), and the lineage field.
Out: running any function (M9.2), the central catalog transport (see [Q3]), and automatic
upgrades (deferred to M9.2, see [Q1]).

## Data model (migration 0005)

```
function_modules   (hash pk, bytes bytea, size, stored_at)          -- content-addressed bodies
functions          (name pk, description, scope, created_at)
function_versions  (name, version semver, manifest jsonb, module_hash fk, manifest_hash,
                    origin jsonb, signed_by, signature, stored_at,
                    primary key (name, version))
function_usage     (name, module_hash, calls, successes, model_calls_avoided, updated_at)
```

- A module is stored once per hash, however many versions point at it.
- `manifest_hash` is the SHA-256 of the canonical manifest JSON (sorted keys). The signature
  covers `manifest_hash` and `module_hash`, so neither can change without breaking it.
- A version row is immutable. Re-publishing the same name and version with different bytes is an
  error, not an overwrite.

## Manifest

Validated against a new `schemas/function.schema.json`, the same way routes are validated. Fields:

| Field | Rule |
|---|---|
| `name`, `description` | required; name is a slug; description is plain language |
| `inputs`, `output` | a schema reference: a canonical schema ID (`schemas/canonical/*.v1`) or a registry ID; checked to exist at storage time |
| `side_effects` | `pure` or `effectful` (required). Effectful functions may only act through `call_tool` (M9.2) |
| `required_tools` | list of tool names; empty for pure functions |
| `risk_class` | `low`, `medium`, `high` |
| `tests` | worked examples: `{input, expected_output}` pairs, run by the test step (see [Q1]) |
| `origin` | `{author | agent, model?, prompt_sha256?, session_id?}` |
| `scope` | `run`, `tenant`, `shared`, `platform` |
| `version` | semver |

`origin.prompt_sha256` stores a hash, not the prompt text. Whether text is also kept is open ([Q5]).

## Storage-time verification

Every module enters through one function, `Store(manifest, module, signature)`, and every step
happens before the row is written:

1. Parse and validate the manifest against the schema.
2. Recompute the module hash and the manifest hash. Mismatch with the declared hashes is refused.
3. The signature must verify against a key in the instance's trust list. No key, bad signature or
   unknown signer → refused. An unsigned module never reaches the table, so it cannot run.
4. Check every `inputs`/`output` schema reference resolves.
5. Insert in one transaction.

Local functions are signed with the instance's own authoring key ([Q2]).

**Trust list.** A new required setting, `DIM_FUNCTION_TRUST`, names Ed25519 public keys (inline or a
file). The daemon refuses to start with function modules enabled and no trust list named ([Q7]).
Key rotation means adding a key, not editing modules.

## Search

`SearchFunctions(input_type, output_type, text, scope)` over the latest version of each name:

- Type match: exact match on the schema reference, plus any function whose input schema is
  an array of that type (`Invoice[]` matches `Invoice`).
- Text match: case-insensitive substring over name and description. Full-text search is not
  needed at this size.
- Covers local and pinned shared functions: both are rows in the same table, filtered by scope
  only when asked.

## Pinning and upgrades

- A route refers to a function as `name@sha256:<module_hash>` (not `name@version`). The hash is in
  the route document, so changing it changes the route version and is recorded by the existing
  route-version machinery. A workflow keeps the exact module it was pinned to.
- Upgrading is an explicit route edit. No runtime resolution of "latest".
- **[Q1] decided:** automatic patch upgrades wait for M9.2, so M9.1 implements explicit upgrades only.

## Usage counters

`function_usage` has the columns the plan names. M9.1 creates the table and a `RecordCall`
method. Nothing calls it until M9.2 runs functions, so the counters read zero until then. Counters
hold numbers only, never records or tenant data.

## Lineage

The plan says lineage records the function hash that produced each record. Today's records
(migration 0004) carry route, route version and contract version, not a function hash.
Proposed: add a nullable `function_hash` column to `records` and to the lineage model, and fill it
in M9.2. M9.1 adds the column and nothing else.

## Tests (M9.1 acceptance)

- Tampered module bytes, or a signature from a key not in the trust list, is refused at `Store`,
  not at call time. Table-driven, with real Ed25519 keys generated in the test.
- Search by input type returns both a local and a pinned shared function.
- A route pinned to a hash keeps the old module after a newer version is stored; only an explicit
  route edit moves it. Checked against the live database.
- Records and the usage counters survive a restart.

All live-database tests use `DIM_TEST_DATABASE_URL`, like the existing pgstore tests.

## Decisions

- **[Q1] Automatic patch upgrades: deferred to M9.2.** M9.1 implements explicit upgrades only.
  The automatic rule ships with the executor and its test runner.
- **[Q2] Local functions are signed too.** Every stored module carries a signature. Local
  functions use the instance's own authoring key. The authoring path therefore needs a signing
  key, and the trust list must include it.
- **[Q3] Catalog transport: signed bundle import from a file in M9.1.** The HTTP catalog client
  waits until the harness defines what the catalog serves.
- **[Q4] "Tenant" scope means** functions the instance's own authors wrote and shared across its
  routes. "Run" means one run's scratch function.
- **[Q6] Module size limit: 5 MiB** per module, stored as bytea in Postgres.
- **[Q7] Trust keys.** Dim issues and holds the keys for the platform's own modules. Customer
  modules use keys the customer supplies. The instance's trust list is a **required**
  configuration parameter: the daemon will not start with shared or local modules enabled and no
  trust list named. An instance with no shared modules names the trust list explicitly as empty.

## Open question

### [Q5] Prompt storage and audit

The prompt is recorded as `origin.prompt_sha256`. Whether the text is also kept is a governance
decision, because prompts can contain record data. The options:

| Option | What dim holds | Audit can do | Risks |
|---|---|---|---|
| A. Hash only | SHA-256 only | Show that a stored function came from a prompt with this hash. Verify a prompt text someone already holds. **Cannot show what the prompt said.** | An audit can't reconstruct intent without a copy of the text elsewhere. |
| B. Hash in dim, text in the harness's prompt store | Hash only; the harness keeps text keyed by the same hash, under its own retention and access rules | Resolve hash to text through the harness, under its access control | Two systems must keep the link; dim has no text if the harness purges it |
| C. Hash and text in dim, encrypted | Hash plus ciphertext; the key is held by governance | Decrypt on authorised request. Deleting the key erases the text (crypto-shredding) | Key management; dim holds sensitive data |
| D. Hash and text in dim, plaintext | Full text in the instance database | Simplest; reads directly | Prompts that quote records put personal data in the database, under retention rules that apply to the whole row |

**Recommendation: B.** It keeps dim from holding prompt text, lets the harness apply retention and
access rules to text it already governs, and still lets an audit go from a stored function to the
prompt that produced it. It needs one thing from the harness: a store that resolves a hash to text.

Decision needed: A, B, C or D.

