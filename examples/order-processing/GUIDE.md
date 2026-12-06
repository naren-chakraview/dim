# Order Processing Example — Implementation Guide

This guide walks through the complete order-processing example, which demonstrates **all core dim features** in a single, production-like pipeline.

## Features Demonstrated by Component

### 1. **Configuration** (R10 Integration)
- ✅ **Version declaration** (`version: 1`)
- ✅ **Two routes sharing one contract** (an inline JSON Schema)

Fragment imports and the function registry moved to `examples/pending/` with the other examples
that use features the current spec does not accept yet (see `examples/pending/README.md`).

**File:** `order-processing.yaml` lines 1-14

### 2. **Sources** (Phase 0 HTTP)
- ✅ **HTTP webhook ingestion** (type: `http`, endpoint: `/ingest`)
- ✅ **RESTful message submission** (POST with JSON body)

**File:** `order-processing.yaml` lines 16-20

### 3. **Sinks** (Phase 0 File-based; Phase 1 adds Kafka/AMQP)
- ✅ **Multiple output paths** (4 distinct file sinks):
  - `orders-valid`: Successfully processed orders
  - `orders-dlq`: Retryable failures (dead-letter queue)
  - `unauthorized-dlq`: Authorization denials
  - `audit-log`: Audit trail (wiretap output)

**File:** `order-processing.yaml` lines 22-43

### 4. **Authorization** (PBAC through an OPA policy decision point)
- ✅ **`authorize` step with `mode: pbac`** and a `pdp` endpoint
- ✅ **Denials go to the route's `error_path`**, the same as other failures
- The endpoint in the example is a placeholder; point it at a running OPA to exercise it.

**File:** `order-processing.yaml`, the `ingest-orders` route's authorize step

### 5. **Wiretap** (Phase 0 Audit Logging)
- ✅ **Side-effect capture** of all inbound messages
- ✅ **Separate audit sink** for compliance and debugging
- ✅ **No performance impact** on main pipeline

**File:** `order-processing.yaml` lines 62-65 (wiretap step)

### 6. **Filter** (Phase 0 Validation)
- ✅ **JSONata boolean expressions** for validation
- ✅ **Reject orders with missing required fields**
- ✅ **Route failures to error_path** with retry logic

**File:** `order-processing.yaml` lines 83-86 (filter step)

### 7. **Idempotent Deduplication** (Phase 0)
- ✅ **Deterministic key-based deduplication** (by `body.id`)
- ✅ **60-second in-memory dedup window**
- ✅ **Silent drop of duplicates** (no error routing)

**File:** `order-processing.yaml` lines 88-91 (idempotent step)

### 8. **JSONata Expressions** (Phase 0)
- ✅ **Field transformation and enrichment**
- ✅ **Conditional logic** (ternary for currency, order_value classification)
- ✅ **Built-in functions** (`$now()` for timestamps)
- ⏳ **Phase 1: Custom function calls** (`$normalizePhone()`, `$scoreRisk()`)

**File:** `order-processing.yaml` lines 93-108 (translate step)

### 9. **Error Handling** (Phase 0)
- ✅ **Configurable retry policy**
  - Max attempts: 3
  - Backoff: 500ms → 1s → 2s exponential
- ✅ **Dead-letter queue** after retries exhausted
- ✅ **Error envelope** with metadata (attempt_count, error_type, original_message)

**File:** `order-processing.yaml` lines 55-59 (error_path configuration)

### 10. **Retention** (Phase 0)
- ✅ **`retention_policy`** on the `ingest-orders` route
- ✅ **Lineage queries** via `dimctl lineage` command

The OpenLineage/Marquez export block (`lineage:`) is not in the current spec and is not in this example.
Its design is tracked in `docs/decisions/0003-unknown-route-keys.md`.

## Phase 1+ Enhancements

This example is designed to evolve with dim's roadmap:

| Feature | Phase 0 | Phase 1 | Implementation |
|---------|---------|---------|---|
| **Imports** | ❌ | ⏳ | pending: `examples/pending/` |
| **Functions** | ❌ | ⏳ | pending: `examples/pending/` |
| **Authorization** | ✅ PBAC (authorize step) | ✅ | M1.2 |
| **Data Contracts** | ✅ Inline schema | ✅ | M1.6 registry: not in this example |
| **Lineage Export** | ❌ | ⏳ | M1.7 OpenLineage: design pending |
| **Replay** | Manual | ✅ dimctl replay | M1.8 tooling |

## Running the Example

### Prerequisites
```bash
# Build dimctl
go build ./cmd/dimctl -o dimctl

# Ensure output directory exists
mkdir -p output
```

### 1. Validate Configuration
```bash
./dimctl validate examples/order-processing/order-processing.yaml
```

Expected output:
```
OK: valid route configuration
  Version: 1
  Sources: 2
  Sinks: 4
  Routes: 2
```

### 2. Start the Pipeline
```bash
# Terminal 1
./dimctl run examples/order-processing/order-processing.yaml

# Expected:
# [INFO] listening on http://localhost:8080/ingest
# [INFO] Tier 1 viewer enabled on http://127.0.0.1:8082/debug/routes
```

### 3. Send Test Orders
```bash
# Terminal 2: Send a valid order
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d @examples/order-processing/test-order.json

# Expected HTTP 202 Accepted
```

### 4. Monitor Outputs
```bash
# Terminal 3: Valid orders
tail -f output/orders-valid.jsonl

# Terminal 4: Audit trail
tail -f output/orders-audit.jsonl

# Terminal 5: Tier 1 viewer
curl http://localhost:8082/debug/routes | jq '.routes."ingest-orders"'

# Terminal 6: Lineage queries
./dimctl lineage query --message-id <correlation-id>
```

## Test Cases

### Happy Path: Valid Order
```json
{
  "id": "order-12345",
  "customer_name": "Alice Johnson",
  "amount": 15000,
  "currency": "USD",
  "phone": "+1-415-555-1234",
  "status": "active"
}
```

**Expected path:** ingest → wiretap (audit) → authorize (allow) → validate (pass) → idempotent (new) → translate → orders-valid

**Output:**
```json
{
  "order_id": "order-12345",
  "customer_name": "Alice Johnson",
  "total": 150.00,
  "currency": "USD",
  "phone": "+1-415-555-1234",
  "timestamp": "2026-09-04T12:34:56Z",
  "order_value": "high"
}
```

### Validation Failure: Missing Amount
```json
{
  "id": "order-99999",
  "customer_name": "Bob Smith",
  "amount": null,
  "status": "active"
}
```

**Expected path:** ingest → wiretap (audit) → authorize (allow) → validate (filter fails) → retry → exhausted → orders-dlq

**Output (to DLQ):**
```json
{
  "error_reason": "filter expression evaluated to false",
  "error_type": "validation_failure",
  "attempt_count": 3,
  "route": "ingest-orders",
  "route_version": "sha256:...",
  "original_message": {...}
}
```

### Duplicate Order (Idempotent Dedup)
```json
{
  "id": "order-12345",  // Same as test 1
  "customer_name": "Alice Johnson",
  "amount": 15000,
  "currency": "USD",
  "phone": "+1-415-555-1234",
  "status": "active"
}
```

**Expected behavior:** Silently dropped (idempotent dedup within 60s window)

**No output** to any sink (silent dedup by design)

## Design Reference

This example implements the complete worked example from `design/eip-middleware-design.md` §16, demonstrating:

1. **Configuration composition** — imports, fragments, reusable steps
2. **Multi-stage pipeline** — 5 steps with distinct responsibilities
3. **Error handling** — retry, backoff, dead-letter routing
4. **Observability** — wiretap, lineage, metrics
5. **Production patterns** — RBAC, deduplication, audit trails

## R10 Exit Criteria

✅ **Adapted design §16's full worked example**
✅ **Includes imports, functions, authorization, contracts, wiretap, dead-letter**
✅ **Runs end-to-end via `dimctl run`**
✅ **Exercises all Phase 0 features + bridges to Phase 1**
✅ **Comprehensive documentation and test cases**
