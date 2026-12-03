# Inbound authentication for HTTP sources

Every HTTP source must declare how it authenticates callers, under the source:

```yaml
sources:
  orders:
    type: http
    auth: none              # accept unauthenticated requests (declare it; never implicit)
```

A config that routes from an HTTP source with no `auth:` block fails to load, and the
error names the source and the missing block. A config with routes and no `sources:`
block is refused for the same reason. Route-level `auth:` is a different thing: it
declares *authorization* for a route, not inbound authentication, and it is unchanged.

## Modes

| Mode | Checks | Config |
|------|--------|--------|
| `none` | nothing | `auth: none` |
| `jwt` | `Authorization: Bearer <JWT>`, verified by dim | `mode: jwt`, `secret` (HMAC) or `public_key` (RSA PEM) |
| `static_token` | `Authorization: Bearer <token>`, constant-time compare | `mode: static_token`, `token` |
| `hmac` | a signature over the raw request body | `mode: hmac`, see below |

Shared secrets and tokens must be secret references, for example `${SECRET:stripe-whsec}`.
A literal value in the YAML is refused at load.

## HMAC

| Field | Default | Meaning |
|-------|---------|---------|
| `header` | (required unless a preset) | header carrying the signature |
| `algorithm` | `sha256` | `sha256`, `sha512`, or `sha1` |
| `encoding` | `hex` | `hex` or `base64` |
| `prefix` | none | stripped from the header value, e.g. `sha256=` |
| `signature_format` | `plain` | `stripe` parses `t=…,v1=…` |
| `timestamp_header` | none | header with unix seconds; the signed payload becomes `<ts>.<body>` |
| `tolerance` | `5m` when a timestamp is signed | a request whose timestamp is further than this from now is refused |

The signature is verified over the raw bytes as sent, before the body is parsed. It is
compared in constant time. Verification happens before the age check, so a stale request
that is not correctly signed is simply invalid, and a correctly signed one is a replay.

### Presets

```yaml
auth:
  preset: shopify                # X-Shopify-Hmac-Sha256, base64 HMAC-SHA256 of the body
  secret: ${SECRET:shopify-app-secret}
```

```yaml
auth:
  preset: stripe                 # Stripe-Signature: t=<unix>,v1=<hex>, signed over "<t>.<body>"
  secret: ${SECRET:stripe-whsec}
  tolerance: 5m                  # required for stripe
```

Shopify signs no timestamp, so dim cannot detect a replayed Shopify webhook from its
signature alone. Treat Shopify ingestion as replayable until the vendor adds one.

## Responses

A request that fails verification gets `401 {"error":"unauthorized"}` and never reaches a
route. The reason (`credential missing`, `credential invalid`, `timestamp outside
tolerance`) is written to the daemon log, not to the caller.
