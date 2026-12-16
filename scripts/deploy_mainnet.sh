#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GNO_RPC="${GNO_RPC:-https://rpc.gno.land:443}"
CHAIN_ID="${CHAIN_ID:-gnoland-1}"
DEPLOYER="${DEPLOYER:-g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc}"
KEY="${KEY:-veritygate_wallet}"

echo "==> Deploying VerityGate to gnoland-1 (${GNO_RPC})"

echo "==> Step 1: publish the pure types package"
gnokey maketx addpkg \
  -pkgpath "gno.land/p/${DEPLOYER}/veritytypes" \
  -pkgdir "${ROOT}/realm/p/veritytypes" \
  -gas-fee 10000ugnot -gas-wanted 10000000 \
  -chainid "${CHAIN_ID}" -remote "${GNO_RPC}" \
  "${KEY}"

echo "==> Step 2: publish the stateful veritygate realm"
gnokey maketx addpkg \
  -pkgpath "gno.land/r/${DEPLOYER}/veritygate" \
  -pkgdir "${ROOT}/realm/r/veritygate" \
  -gas-fee 10000ugnot -gas-wanted 10000000 \
  -chainid "${CHAIN_ID}" -remote "${GNO_RPC}" \
  "${KEY}"

echo "==> Done"
echo "Realm: https://gno.land/r/${DEPLOYER}/veritygate"
