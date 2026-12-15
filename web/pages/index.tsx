import { useEffect, useState } from "react"
import {
  ChainStatus,
  StatsResponse,
  VERITYGATE_REALM,
  getChain,
  getStats,
} from "../lib/api"

export default function Home() {
  const [chain, setChain] = useState<ChainStatus | null>(null)
  const [stats, setStats] = useState<StatsResponse | null>(null)

  useEffect(() => {
    getChain(1)
      .then(setChain)
      .catch(() => setChain({ status: "unknown", chain_id: 1 }))
    getStats()
      .then(setStats)
      .catch(() => setStats(null))
  }, [])

  return (
    <div className="min-h-screen bg-bg text-fg p-8">
      <h1 className="text-3xl font-bold mb-2">VerityGate Dashboard</h1>
      <p className="text-muted mb-2">
        Security scanner and firewall for Gno.land: pre-flight simulation, realm
        source auditing, and cross-realm enforcement.
      </p>
      <p className="text-muted font-mono text-xs mb-8 break-all">
        {VERITYGATE_REALM}
      </p>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-8 text-sm">
        <div className="bg-card border border-border p-4 rounded">
          <p className="text-muted mb-1">Mainnet node</p>
          {chain && chain.status === "ok" ? (
            <p className="font-mono">
              {chain.network} &middot; block {chain.latest_block_height}
            </p>
          ) : (
            <p className="font-mono text-muted">
              {chain ? "unreachable (fail-closed)" : "checking..."}
            </p>
          )}
        </div>
        <div className="bg-card border border-border p-4 rounded">
          <p className="text-muted mb-1">API counters</p>
          {stats ? (
            <p className="font-mono">
              {stats.total_preflights} pre-flights &middot; {stats.total_scans}{" "}
              scans &middot; {stats.blocked_count} blocked
            </p>
          ) : (
            <p className="font-mono text-muted">
              API offline on localhost:8080
            </p>
          )}
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <a
          href="/preflight"
          className="group bg-card border border-border p-6 rounded hover:border-accent transition-colors">
          <h2 className="text-xl font-medium group-hover:text-accent">
            Pre-Flight Simulator
          </h2>
          <p className="text-muted mt-2 text-sm">
            Three-stage pipeline: on-chain verdict &rarr; SHA-256 evidence
            &rarr; vm/qeval dry-run
          </p>
        </a>
        <a
          href="/audit"
          className="group bg-card border border-border p-6 rounded hover:border-accent transition-colors">
          <h2 className="text-xl font-medium group-hover:text-accent">
            Realm Auditor
          </h2>
          <p className="text-muted mt-2 text-sm">
            Static AST analysis of gno.land/r/... realms with a live SSE audit
            feed
          </p>
        </a>
        <a
          href="/integrate"
          className="group bg-card border border-border p-6 rounded hover:border-accent transition-colors">
          <h2 className="text-xl font-medium group-hover:text-accent">
            Integration Builder
          </h2>
          <p className="text-muted mt-2 text-sm">
            Copy-paste Gno code that guards your realm with veritygate.Enforce
          </p>
        </a>
      </div>
    </div>
  )
}
