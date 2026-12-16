#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> go build"
go build ./...

echo "==> go test -race"
go test -race ./...

if command -v gno >/dev/null 2>&1; then
  echo "==> gno test (veritytypes)"
  (cd realm/p/veritytypes && gno test ./...)
  echo "==> gno test (veritygate)"
  (cd realm/r/veritygate && gno test ./...)
else
  echo "==> gno toolchain not found; skipping realm tests"
fi

echo "==> dashboard build"
npm --prefix web run build

echo "==> all checks passed"
