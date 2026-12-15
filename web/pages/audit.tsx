import { useEffect, useRef, useState } from "react"
import {
  AuditEntry,
  ScanResult,
  eventsUrl,
  getAudit,
  riskLabel,
  scanRealm,
} from "../lib/api"

export default function AuditPage() {
  const [pkgPath, setPkgPath] = useState("")
  const [source, setSource] = useState("")
  const [result, setResult] = useState<ScanResult | null>(null)
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)
  const [entries, setEntries] = useState<AuditEntry[]>([])
  const [streaming, setStreaming] = useState(false)
  const sourceRef = useRef<EventSource | null>(null)

  useEffect(() => {
    getAudit()
      .then((res) => setEntries(res.entries))
      .catch(() => setEntries([]))

    const es = new EventSource(eventsUrl)
    sourceRef.current = es
    es.onopen = () => setStreaming(true)
    es.onerror = () => setStreaming(false)
    es.addEventListener("audit", (event) => {
      try {
        const entry = JSON.parse((event as MessageEvent).data) as AuditEntry
        setEntries((prev) => [entry, ...prev].slice(0, 25))
      } catch {
        // Ignore malformed events; the next poll will refresh state.
      }
    })

    return () => {
      es.close()
      sourceRef.current = null
    }
  }, [])

  const handleScan = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!pkgPath.trim()) return
    setLoading(true)
    setError("")
    try {
      const res = await scanRealm({
        pkgPath: pkgPath.trim(),
        source: source.trim() || undefined,
        chainId: 1,
      })
      setResult(res)
    } catch (err) {
      setResult(null)
      setError(err instanceof Error ? err.message : "Scan failed")
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-bg text-fg p-8">
      <a href="/" className="text-muted text-sm hover:text-accent">
        &larr; Dashboard
      </a>
      <h1 className="text-2xl font-bold mt-2 mb-1">Realm Source Auditor</h1>
      <p className="text-muted mb-6">
        Static AST analysis of a gno.land/r/... realm, plus a live audit feed.
      </p>

      <div className="bg-card border border-border p-6 rounded mb-6">
        <form onSubmit={handleScan} className="space-y-4">
          <div>
            <label className="text-muted text-sm">Realm path</label>
            <input
              type="text"
              value={pkgPath}
              onChange={(e) => setPkgPath(e.target.value)}
              placeholder="gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate"
              className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
              required
            />
          </div>
          <div>
            <label className="text-muted text-sm">
              Realm source (optional; omit for a path-only fail-closed scan)
            </label>
            <textarea
              value={source}
              onChange={(e) => setSource(e.target.value)}
              rows={6}
              placeholder={'package demo\n\nimport "std"\n\nfunc Ping() { std.Emit("Ping") }'}
              className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
            />
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full bg-accent text-bg font-medium py-2 rounded hover:opacity-90 disabled:opacity-50 transition-opacity">
            {loading ? "Scanning..." : "Scan Realm"}
          </button>
        </form>
      </div>

      {error && (
        <div className="bg-card border border-error rounded p-4 text-error mb-6">
          {error}
        </div>
      )}

      {result && (
        <div className="bg-card border border-border p-6 rounded mb-6">
          <div className="flex items-baseline gap-3 mb-4">
            <span className="text-2xl font-bold">
              {result.risk_level} risk
            </span>
            <span className="text-muted">
              score {result.risk_score} &middot; status {result.status}
            </span>
          </div>

          <dl className="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm mb-4">
            <div>
              <dt className="text-muted">Realm</dt>
              <dd className="font-mono">{result.is_realm ? "yes" : "no"}</dd>
            </div>
            <div>
              <dt className="text-muted">Verified source</dt>
              <dd className="font-mono">{result.is_verified ? "yes" : "no"}</dd>
            </div>
            <div>
              <dt className="text-muted">Network</dt>
              <dd className="font-mono">{result.network}</dd>
            </div>
            <div className="md:col-span-3">
              <dt className="text-muted">Evidence hash</dt>
              <dd className="font-mono break-all">{result.evidence_hash || "—"}</dd>
            </div>
            {result.functions.length > 0 && (
              <div className="md:col-span-3">
                <dt className="text-muted">Exported functions</dt>
                <dd className="font-mono">{result.functions.join(", ")}</dd>
              </div>
            )}
            {result.imports.length > 0 && (
              <div className="md:col-span-3">
                <dt className="text-muted">Imports</dt>
                <dd className="font-mono break-all">
                  {result.imports.join(", ")}
                </dd>
              </div>
            )}
          </dl>

          {Object.keys(result.checks).length > 0 && (
            <div className="mb-4">
              <p className="text-muted text-sm mb-1">Checks</p>
              <ul className="grid grid-cols-1 md:grid-cols-2 gap-1 text-sm font-mono">
                {Object.entries(result.checks).map(([check, value]) => (
                  <li key={check}>
                    <span className={value ? "text-accent" : "text-muted"}>
                      {value ? "pass" : "fail"}
                    </span>{" "}
                    {check}
                  </li>
                ))}
              </ul>
            </div>
          )}

          <div>
            <p className="text-muted text-sm mb-1">Warnings</p>
            {result.warnings.length === 0 ? (
              <p className="text-sm">None</p>
            ) : (
              <ul className="list-disc list-inside text-sm space-y-1">
                {result.warnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}

      <div className="bg-card border border-border p-6 rounded">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-medium">Live audit feed</h2>
          <span className="text-xs font-mono text-muted">
            {streaming ? "SSE connected" : "SSE disconnected"}
          </span>
        </div>
        {entries.length === 0 ? (
          <p className="text-muted text-sm">
            No audit entries yet. Run a pre-flight or a scan.
          </p>
        ) : (
          <ul className="space-y-2 text-sm font-mono">
            {entries.map((entry) => (
              <li
                key={entry.id}
                className="border-b border-border pb-2 last:border-b-0">
                <span
                  className={
                    entry.verdict === "BLOCKED"
                      ? "text-error"
                      : entry.verdict === "CLEARED"
                        ? "text-accent"
                        : "text-yellow-400"
                  }>
                  {entry.verdict}
                </span>{" "}
                <span className="text-muted">#{entry.id}</span>{" "}
                <span className="text-muted">{entry.type}</span>{" "}
                {entry.subject}{" "}
                <span className="text-muted">
                  score {entry.risk_score} ({riskLabel(entry.risk_score)})
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
