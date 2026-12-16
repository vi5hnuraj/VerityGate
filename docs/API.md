# API Reference

All endpoints are served by `cmd/veritygate` (default `localhost:8080`).

## GET /v1/health

Returns service status and configured networks.

## GET /v1/chain

Queries the Gno.land node `status` method for live chain status. Pass
`chainId=2` to query the staging network. Fails closed with HTTP 502 and
`status: "unknown"` when the node is unreachable.

## POST /v1/preflight

Body: `{ "pkgPath", "funcName", "args", "sendUgnot", "caller", "chainId", "ageSeconds" }`

Runs the three-stage pipeline and returns verdict, risk score, evidence hash,
gas estimate, coverage, and confidence.

## POST /v1/scan

Body: `{ "pkgPath", "address", "source", "chainId" }`

Runs static analysis and returns findings, risk score, and evidence hash.

## GET /v1/verdict?subject=<path>

Returns the latest recorded verdict for a subject (fail-closed to UNKNOWN).

## GET /v1/stats

Returns aggregate counters.

## GET /v1/audit

Returns recorded audit entries.

## GET /v1/events

Server-Sent Events stream of audit updates.
