# M3.1 Cluster Demo: Multi-Instance Deduplication

This directory contains a working example of the **M3.1 Distributed Clustering** feature, demonstrating how two `dimd` instances can coordinate via a shared PostgreSQL backend to prevent duplicate message processing.

## What This Demonstrates

The cluster demo shows:
- ✅ **Multi-instance coordination** — Two dimd instances working together
- ✅ **Deduplication across instances** — Same message only processed once
- ✅ **Shared PostgreSQL backend** — Unified dedup and lineage storage
- ✅ **No single point of failure** — Active-active clustering (no leader)
- ✅ **Unified lineage** — All instances write to same audit trail

## Quick Start

### 1. Start the cluster
```bash
docker-compose -f docker-compose.cluster.yml up -d
```

### 2. Wait for instances to be ready
```bash
docker logs dim-instance-1 | grep "listening"
```

### 3. Run the test
```bash
bash test-cluster-dedup.sh
```

Expected output: `✓ SUCCESS: Order was processed ONLY ONCE`

> **Known failure:** the dedup test currently reports the order processed twice. The route steps are not
> given the cluster dedup store, so instances do not deduplicate each other. Tracked in
> [#209](https://github.com/naren-chakraview/dim/issues/209).

### 4. Check OpenLineage export
```bash
bash test-cluster-openlineage.sh
```

Each instance exports its own run events to Marquez under its own namespace (`instance-1`, `instance-2`).
The script sends one order to each instance and waits for a `process-orders` run in each namespace.
Marquez's API is on host port 5001 (set `MARQUEZ_URL` to change it). The cluster compose file does not run the Marquez UI.

The orders are sent with `X-Route: process-orders`. Without that header, OpenLineage does not export the run
([#210](https://github.com/naren-chakraview/dim/issues/210)).

## How It Works

**Message arrives at Instance 1** → Checks PostgreSQL dedup table → Not found → Process and store

**Same message arrives at Instance 2** → Checks PostgreSQL dedup table → Found → Skip (already processed)

Result: Message processed exactly once, coordinated across instances.

## Test Files

- `docker-compose.cluster.yml` — Orchestrates 2 instances + PostgreSQL
- `routes-cluster.yaml` — Route config with idempotent dedup step
- `init-cluster-db.sql` — PostgreSQL schema for dedup + lineage
- `test-cluster-dedup.sh` — Automated test showing dedup working (currently failing, see #209)
- `marquez.yml` — Marquez config, pointed at the cluster's `marquez-db` service
- `test-cluster-openlineage.sh` — Checks that each instance exports its own OpenLineage runs

## Cleanup

```bash
docker-compose -f docker-compose.cluster.yml down -v
```

## Debugging

View PostgreSQL dedup table:
```bash
psql -h localhost -U dim -d dim_cluster
# SELECT * FROM dedup_store;
```

View instance logs:
```bash
docker logs dim-instance-1  # First instance
docker logs dim-instance-2  # Second instance
```
