# 0001: Split the probe and debug listeners; debug is loopback-only

- **Status:** Accepted
- **Date:** 2026-12-03
- **Decided by:** the repository owner (gundu), after the options below were presented
- **Milestone:** Phase 8, follow-up to M8.4 (operability hooks)

## Context

`dimd` listened on `:8081` (every interface) with two groups of endpoints on that one port:

- `/debug/routes` and `/debug/route-pairs` (the Tier 1 viewer). These return route names,
  in-flight counts, totals, latency percentiles, and recent messages carrying correlation IDs and
  timestamps. Message bodies are not included. No login is required.
- `/health`, `/ready`, `/version` (added in M8.4). Orchestrators use these as probes.

M8.4 put probes and debug on the same listener, so probes could not be exposed without also
exposing the debug data. The studio, the README, the deployment guide and the order-processing
examples all point at `localhost:8081/debug/routes`.

## Decision

1. **Two listeners, separately configured.**
   - Probe listener, `DIM_OPS_ADDR`, default `:8081` (all interfaces). Serves `/health`, `/ready`,
     `/version` only.
   - Debug listener, `DIM_VIEWER_ADDR`, default `127.0.0.1:8082` (loopback). Serves `/debug/*`
     only.
2. **The debug listener is loopback-only by default.** Reading it from another host or from outside
   a container requires an explicit `DIM_VIEWER_ADDR` (for example `:8082`). When the address is not
   loopback, `dimd` logs a warning at startup.
3. Both listeners bind before startup returns. A port already in use is a startup error. (The
   viewer previously bound in a goroutine after a 100 ms sleep and ignored bind errors.)

## Options considered

| Option | What it does | Why not chosen |
|---|---|---|
| Status quo | One listener on all interfaces | Exposes route names, traffic and correlation IDs to anyone who can reach the host |
| Loopback by default, one listener | Debug and probes on `127.0.0.1:8081` | Probes from an orchestrator or another host fail by default |
| Debug off by default | No viewer unless opted in | Breaks the studio default and every documented curl; loses probes too while they share the listener |
| **Split, debug on loopback (chosen)** | Probes on `:8081`, debug on `127.0.0.1:8082` | Chosen |

## Consequences

- **Probes:** unchanged address (`:8081`). Existing probe configuration keeps working.
- **Debug URLs:** moved from `localhost:8081` to `localhost:8082`. Updated in the studio default,
  README, deployment guide, and both order-processing guides.
- **Containers:** the debug endpoints are not reachable from the host through a published port
  unless the operator opts in (`DIM_VIEWER_ADDR=:8082` plus `-p 8082:8082`). The deployment guide
  says so.
- **Upgrade:** anyone who set `DIM_VIEWER_ADDR` before this change got probes and debug together on
  that address. After it, that address serves debug only, and probes move to `DIM_OPS_ADDR`
  (default `:8081`). Anyone who used `/debug/routes` on `:8081` must use `:8082`.
- **Not decided here:** authentication on the debug endpoints. Loopback-only is the current
  control. If debug must be exposed later, it should sit behind authentication first.

## Pending decision: exposing debug endpoints beyond loopback

**Status: open.** Nothing in this record allows the debug endpoints to be reached from another host
without a further decision. Until that decision is recorded here, the operator opt-in
(`DIM_VIEWER_ADDR=:8082`) is for local or trusted-network testing only, and the deployment guide
should not recommend it for production.

Questions the decision must answer before exposure:

1. **Authentication.** The debug endpoints have no login today. Which mechanism (for example the
   bearer token the management API already uses, or a separate credential) gates them?
2. **Data.** Route names, traffic figures and correlation IDs are the exposed data. Should any of it
   be removed or reduced before it leaves loopback?
3. **Network.** Which interfaces and which clients may reach the port, and how is that enforced
   (bind address, firewall, or network policy)?
4. **Owner and review.** Who signs off on exposure, and does it need a new decision record of its
   own?

Until these are answered, debug stays loopback-only and the startup warning stays in place.

## Reversal

Revert the change to `internal/daemon/daemon.go` (`listenerAddrs` and `Serve`) and the two new
listener functions (`ops.Listen`, `viewer.StartServer`). One listener again means the debug and probe
routes share a mux, as they did before. Revert the defaults in the docs in the same change.

## Tests that pin this decision

- `internal/daemon/listen_addrs_test.go`: defaults (`:8081`, `127.0.0.1:8082`), independent
  overrides, and the exposure check.
- `internal/ops/listen_test.go`: the probe listener serves probes and returns 404 for `/debug/routes`.
- `internal/observability/viewer/listen_split_test.go`: the debug listener serves `/debug/routes` and
  returns 404 for `/health` and `/ready`.
