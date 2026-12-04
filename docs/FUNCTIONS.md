# Function registry

The function registry stores signed functions in the instance database (M9.1). A function is a
manifest plus a module. Its module is stored by content hash, and only admitted bundles are stored.

## Trust

`DIM_FUNCTION_TRUST` is required whenever `DIM_DATABASE_URL` is set. It lists the Ed25519 public
keys whose signatures admit a module, as comma-separated `ed25519:<base64 key>` entries, or
`file:<path>` for a file with one entry per line (`#` comments allowed). `none` names an empty list.
Unset refuses to start.

## Admission

Every module enters through `dimctl function store`, which admits the bundle and then stores it.
Admission refuses, and stores nothing, when:

- the module is over 5 MiB;
- the manifest fails the schema in `schemas/function.schema.json`, or a rule the schema can't express
  (for example, a pure function that requires tools);
- an input or output names a schema that is not a canonical schema (`schemas/canonical`);
- the signer is not in the trust list;
- the signature does not cover this module and manifest, including an unsigned bundle.

Every module is signed, local or shared, with the instance's authoring key (decision Q2).

## Commands

```
dimctl function keygen --out signer.key        # prints the trust entry; keep signer.key secret
dimctl function sign --key signer.key --manifest manifest.json --module module.wasm --out bundle.json
dimctl function store --bundle bundle.json     # needs DIM_DATABASE_URL and DIM_FUNCTION_TRUST
dimctl function search --input invoice.v1 --text total
```

`search` lists the latest version of each function. An `--input` of `invoice.v1` also finds functions
over `invoice.v1[]`.

## Pins

A route pins a function to one exact module, written `name@sha256:<hash>`. A newer version does not
move a pin. Only an explicit upgrade does. The store records the pin and the upgrade; the route
document does not reference functions until M9.2 adds execution.

## Not in M9.1

- Running a function (M9.2). Usage counters exist but nothing increments them yet.
- Automatic patch upgrades (decision Q1: M9.2).
- The central catalog transport (decision Q3: signed bundles from a file for now).
- Prompt text: the manifest holds `origin.prompt_sha256` only. The harness keeps the text (decision Q5).
