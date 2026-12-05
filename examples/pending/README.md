# Pending examples

These files show features the current route spec does not accept yet, so they do not validate.
Their content is unchanged from when they were written. They are kept, not deleted, so the examples
can be brought back when the feature lands.

| File | Needs |
| --- | --- |
| `aggregator-example.yaml` | the `aggregate` step (the engine has it; the config schema and factory do not). The file also declares `routes:` twice. |
| `splitter-example.yaml` | the `split` step (same as above). |
| `M2_6_PURGE_LOG_EXPORT_EXAMPLE.yaml` | a top-level `purge_log` section, and purge-log auto-export to S3. The route schema has no such key. |
| `retry-policy-parameterized.yaml` | `$params` and `$ref` fragment references, and a retry step. Not in the spec. |
| `route-aggressive-retry.yaml`, `route-conservative-retry.yaml` | the `$import`/`$params`/`$ref` mechanism above, `auth: required`, and inline sink definitions. |
| `order-processing-common-steps.yaml` | top-level `functions:` and `fragments:` sections. The root schema accepts neither. |

Move a file back to `examples/` once it validates with `dimctl validate`.
