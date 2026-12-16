# Deployment

## Network

| Network | Chain ID | RPC |
|---------|----------|-----|
| Mainnet | gnoland-1 | https://rpc.gno.land/ |

## Order

1. Publish the pure types package first (`realm/p/veritytypes`).
2. Publish the stateful realm (`realm/r/veritygate`).
3. Consumer realms may then import the guard.

## Script

```bash
./scripts/deploy_mainnet.sh
```

Mainnet package paths are permanent, so verify the path before deploying.
