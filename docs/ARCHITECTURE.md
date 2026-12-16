# VerityGate Architecture

VerityGate is a security scanner and firewall for Gno.land. It is composed of
three cooperating layers.

## 1. GnoVM Realms

- `realm/p/veritytypes` — a pure package holding verdict/status constants and
  helper functions. No state, no imports beyond `std`.
- `realm/r/veritygate` — a stateful realm that stores published verdicts, an
  audit trail, and exposes `Enforce(...)` for cross-realm guard checks.

## 2. Go API

- `internal/scanner` — static analysis of realm source and metadata.
- `internal/risk` — deterministic 0–100 weighted risk scoring over plain
  realm signals (structural, authorization, events, hygiene).
- `internal/rpc` — minimal Gno.land JSON-RPC client (`status`, `abci_query`,
  `vm/qeval`, `vm/qrender`) plus canonical evidence hashing.
- `internal/simulator` — three-stage pre-flight pipeline (verdict freshness,
  evidence hash, dry-run).
- `internal/api` — REST + SSE server exposing the pipeline.
- `cmd/veritygate` — CLI entrypoint wiring everything together.

## 3. Next.js Dashboard

- `web/pages/preflight.tsx` — Pre-Flight Guard Simulator.
- `web/pages/audit.tsx` — Realm Source Auditor with live SSE feed.
- `web/pages/integrate.tsx` — one-line cross-realm integration builder.

## Data flow

```
caller ──▶ preflight API ──▶ simulator ──▶ risk engine
                                   │
                                   ▼
                          verdict registry (Gno)
                                   │
                                   ▼
                          audit trail + SSE feed
```
