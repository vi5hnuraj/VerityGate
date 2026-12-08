Mainnet deployment link: [https://gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate](https://gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate)
Mainnet realm or package path: gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate

# VerityGate

**Fail-closed security scanner and firewall for Gno.land realms.**

VerityGate gives Gno.land users and realm authors a single place to answer one
question before a transaction touches state: *is this realm call safe to run?*
It combines static AST analysis of Gno source, a deterministic 0-100 risk
score, a three-stage pre-flight simulator, and an on-chain verdict registry
that other realms can import as a one-line guard.

## Overview

Gno.land realms are public state machines. A single privileged call can drain
a vault, mint supply, or change ownership, and a caller usually has no fast
way to know whether the target realm has been reviewed or whether a verdict is
stale. VerityGate closes that gap with three properties:

- **Deterministic analysis** — Gno source is parsed into an AST and scored by
  a transparent, weighted risk model. No opaque model output, no external
  oracle.
- **Fail-closed enforcement** — an unknown subject, an expired verdict, or a
  high-risk verdict is never treated as safe. `Enforce` panics on denial so a
  privileged action cannot continue by accident.
- **On-chain verdicts** — verdicts, evidence hashes, and an append-only audit
  trail live in the `veritygate` realm on Gno.land mainnet, where any realm
  can read them.

What ships in this repository:

| Component | Path | Purpose |
| --- | --- | --- |
| Pure types package | `realm/p/veritytypes` | Verdicts, reasons, evidence hash type, TTL freshness policy |
| Stateful realm | `realm/r/veritygate` | Verdict registry, guard (`Enforce`/`CheckSubject`), audit log, `Render` |
| Go API | `cmd/veritygate`, `internal/` | REST + SSE server, AST scanner, risk engine, simulator, Gno RPC client |
| Dashboard | `web/` | Next.js + TypeScript UI for the three workflows |

## Architecture

VerityGate has three layers, each usable on its own.

### GnoVM Realms

The on-chain layer is split into a pure package and a stateful realm.

- **`gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes`** defines
  `Verdict` (`CLEARED`, `CAUTION`, `BLOCKED`), `Reason` codes, `EvidenceHash`
  (32 bytes), `AuditEntry`, and the freshness policy `IsFresh(observedBlock,
  currentBlock, maxAge)`.
- **`gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate`** stores
  the verdict registry and audit log. It exposes:
  - `RecordVerdict(subject, verdict, evidenceHash, observedBlock)` — recorder-only write path
  - `PublishVerdict(subject, verdict, evidenceHashHex, observedBlock)` — convenience publisher
  - `CheckSubject(subject, maxAge) (bool, uint8)` — read-only guard query returning `(allowed, reason)`
  - `Enforce(subject, maxAge) bool` — panics via `RequireAllowed` unless cleared
  - `GuardedSend(subject, amount, maxAge) bool` — guard for value transfers
  - `GetVerdict(subject)`, `TotalRecords()`, `GetAuditEntry(index)`, `AuditCount()`, `Render(path)`

`Enforce` is the integration point for other realms:

```go
package myrealm

import (
	"std"

	veritygate "gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate"
)

func Withdraw(maxAge uint64) {
	subject := std.Address("g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc")
	veritygate.Enforce(subject, maxAge) // panics unless cleared
	std.Emit("Withdraw", "subject", string(subject))
}
```

### Go API

`cmd/veritygate` serves a small JSON API on `:8080` (override with `PORT`).

- **`internal/scanner`** parses Gno source with `go/parser` and extracts realm
  signals: exported functions, imports, caller authorization (`std.PrevRealm` /
  `std.Caller`), coin sends, event emission, unsafe imports, and hygiene.
- **`internal/risk`** turns those signals into a 0-100 score with weighted
  categories (structural, authorization, events, hygiene), hard floors, and a
  confidence value. Thresholds: `BlockMin = 71`, `HighRiskMin = 50`,
  `CautionMin = 31`.
- **`internal/simulator`** runs the three-stage pre-flight pipeline: on-chain
  verdict freshness, canonical SHA-256 evidence binding, and a dry-run call
  expression check.
- **`internal/rpc`** is a minimal Gno.land JSON-RPC client (`status`,
  `abci_query`, `vm/qeval`, `vm/qrender`) with address validation and
  canonical evidence hashing.
- **`internal/api`** exposes HTTP handlers, an append-only in-memory audit log,
  server-sent events for live updates, and a `GET /v1/chain` endpoint that
  reports live mainnet node status.

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/v1/health` | Service status, version, configured networks |
| `GET` | `/v1/chain?chainId=1` | Live node status via Gno JSON-RPC; fails closed on error |
| `POST` | `/v1/preflight` | Run the three-stage pre-flight pipeline for a realm call |
| `POST` | `/v1/scan` | Static AST scan of a realm path and/or source |
| `GET` | `/v1/verdict?subject=...` | Latest recorded verdict for a subject |
| `GET` | `/v1/stats` | Aggregate counters |
| `GET` | `/v1/audit` | Recorded audit entries |
| `GET` | `/v1/events` | Server-sent events stream of new audit entries |

### Next.js Dashboard

`web/` is a Next.js + TypeScript + Tailwind dashboard with a dark UI. It calls
the Go API directly through a typed client (`web/lib/api.ts`) and exposes the
three workflows as pages: `/preflight`, `/audit`, and `/integrate`. The home
page shows live mainnet node status and API counters.

## Three Workflows

### 1. Pre-Flight Guard Simulator (`/preflight`)

Enter a `pkgPath`, `funcName`, optional `args`, `sendUgnot`, and `caller` (or
pick a preset) and the page calls `POST /v1/preflight`. The result shows:

- the verdict badge (`CLEARED`, `CAUTION`, `BLOCKED`, or `UNKNOWN`) and status
- the deterministic risk score and classification
- the human-readable reason, gas estimate, and confidence
- the SHA-256 evidence hash and per-stage coverage map

The pipeline blocks expired evidence (TTL), spend-cap violations and unsafe
drain patterns, and fails closed to `UNKNOWN` for unrecognized paths or
subjects with no recorded verdict.

### 2. Realm Source Auditor (`/audit`)

Enter any `gno.land/r/...` path and paste the realm source (or leave it empty
for a path-only fail-closed scan). `POST /v1/scan` returns:

- `is_realm`, `is_verified`, `network`, and the canonical evidence hash
- exported functions and imports
- per-check results (caller auth, coin send, event emit, unsafe import)
- warnings, the 0-100 risk score, and risk level

The same page loads recent entries from `GET /v1/audit` and subscribes to
`GET /v1/events` over SSE, so new pre-flights and scans appear live.

### 3. 1-Line Cross-Realm Integration Builder (`/integrate`)

Enter the subject address you want to protect and the page generates
copy-paste Gno code that imports the live mainnet VerityGate realm and calls
`veritygate.Enforce(subject, maxAge)` before a privileged state change.
Unknown subjects fail closed, so a guarded realm cannot proceed until a fresh
`CLEARED` verdict exists on chain.

## Quick Start

### Prerequisites

- Go 1.23+
- Node.js 20+ and npm
- (optional) `gno` toolchain for realm tests

### Go Backend

```bash
go build ./...
go test ./...

# Run the API on :8080
go run ./cmd/veritygate

# Smoke checks
curl -s localhost:8080/v1/health
curl -s -X POST localhost:8080/v1/preflight \
  -d '{"pkgPath":"gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate","funcName":"Enforce","args":"{}","sendUgnot":1000,"caller":"g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc"}'
curl -s "localhost:8080/v1/chain"
```

### Next.js Dashboard

```bash
cd web
npm install
npm run dev        # http://localhost:3000
# or: npm run build && npm start
```

Set `NEXT_PUBLIC_API_BASE` if the API is not on `http://localhost:8080`.

### Tests and Scripts

```bash
./scripts/test.sh            # Go build/tests, realm tests when gno is installed, dashboard build
./scripts/deploy_mainnet.sh  # publish veritytypes then veritygate to gnoland-1
```

## Deployed Contracts

- **Mainnet (`gnoland-1`, chain ID `1`)**
  - Pure types package: `gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes`
  - Stateful realm: `gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate`
  - Realm page: https://gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate

## Project Structure

```text
.
├── cmd/veritygate/          # API server entrypoint
├── internal/
│   ├── api/                 # HTTP handlers, SSE, audit log
│   ├── config/              # network definitions
│   ├── risk/                # deterministic 0-100 risk engine
│   ├── rpc/                 # Gno JSON-RPC client, evidence hashing
│   ├── scanner/             # Gno AST static analysis
│   ├── simulator/           # three-stage pre-flight pipeline
│   └── version/             # build version
├── realm/
│   ├── p/veritytypes/       # pure types package (Gno)
│   └── r/veritygate/        # stateful registry + guard realm (Gno)
├── web/                     # Next.js dashboard
├── scripts/                 # test + deploy scripts
└── docs/                    # architecture, API, deployment, testing, FAQ
```

## License

MIT — see [LICENSE](LICENSE).

Copyright (c) 2026 Vishnuraj D
