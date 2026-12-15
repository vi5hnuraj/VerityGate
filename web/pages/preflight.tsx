import { useState } from "react"
import {
  preflight,
  PreflightResponse,
  VERITYGATE_REALM,
} from "../lib/api"

interface Preset {
  name: string
  pkgPath: string
  funcName: string
  args: string
  sendUgnot: string
  caller: string
}

const PRESETS: Preset[] = [
  {
    name: "Cleared realm call",
    pkgPath: VERITYGATE_REALM,
    funcName: "Enforce",
    args: "{}",
    sendUgnot: "1000",
    caller: "g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc",
  },
  {
    name: "Blocked spend-cap drain",
    pkgPath: "gno.land/r/demo/vault",
    funcName: "Drain",
    args: "{}",
    sendUgnot: "50000000",
    caller: "g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc",
  },
]

export default function PreflightPage() {
  const [pkgPath, setPkgPath] = useState(PRESETS[0].pkgPath)
  const [funcName, setFuncName] = useState(PRESETS[0].funcName)
  const [args, setArgs] = useState(PRESETS[0].args)
  const [sendUgnot, setSendUgnot] = useState(PRESETS[0].sendUgnot)
  const [caller, setCaller] = useState(PRESETS[0].caller)
  const [result, setResult] = useState<PreflightResponse | null>(null)
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)

  const applyPreset = (preset: Preset) => {
    setPkgPath(preset.pkgPath)
    setFuncName(preset.funcName)
    setArgs(preset.args)
    setSendUgnot(preset.sendUgnot)
    setCaller(preset.caller)
    setResult(null)
    setError("")
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError("")
    setResult(null)
    try {
      const res = await preflight({
        pkgPath,
        funcName,
        args,
        sendUgnot: Number(sendUgnot) || 0,
        caller,
        chainId: 1,
      })
      setResult(res)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Pre-flight failed")
    } finally {
      setLoading(false)
    }
  }

  const verdictColor = (verdict: string) =>
    verdict === "CLEARED"
      ? "text-accent"
      : verdict === "CAUTION"
        ? "text-yellow-400"
        : "text-error"

  return (
    <div className="min-h-screen bg-bg text-fg p-8">
      <a href="/" className="text-muted text-sm hover:text-accent">
        &larr; Dashboard
      </a>
      <h1 className="text-2xl font-bold mt-2 mb-1">Pre-Flight Guard Simulator</h1>
      <p className="text-muted mb-6">
        Stage 1 verdict freshness &rarr; Stage 2 evidence commitment &rarr;
        Stage 3 vm/qeval dry-run
      </p>

      <div className="flex flex-wrap gap-2 mb-4">
        {PRESETS.map((preset) => (
          <button
            key={preset.name}
            type="button"
            onClick={() => applyPreset(preset)}
            className="text-sm border border-border rounded px-3 py-1 text-muted hover:text-accent hover:border-accent transition-colors">
            {preset.name}
          </button>
        ))}
      </div>

      <div className="bg-card border border-border p-6 rounded mb-6">
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="text-muted text-sm">Package Path</label>
            <input
              type="text"
              value={pkgPath}
              onChange={(e) => setPkgPath(e.target.value)}
              placeholder={VERITYGATE_REALM}
              className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
              required
            />
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="text-muted text-sm">Function Name</label>
              <input
                type="text"
                value={funcName}
                onChange={(e) => setFuncName(e.target.value)}
                placeholder="Enforce"
                className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
                required
              />
            </div>
            <div>
              <label className="text-muted text-sm">Send Ugnot</label>
              <input
                type="number"
                min="0"
                value={sendUgnot}
                onChange={(e) => setSendUgnot(e.target.value)}
                className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
                required
              />
            </div>
          </div>
          <div>
            <label className="text-muted text-sm">Arguments</label>
            <input
              type="text"
              value={args}
              onChange={(e) => setArgs(e.target.value)}
              placeholder='{"to": "g1..."}'
              className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
            />
          </div>
          <div>
            <label className="text-muted text-sm">Caller</label>
            <input
              type="text"
              value={caller}
              onChange={(e) => setCaller(e.target.value)}
              placeholder="g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc"
              className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
              required
            />
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full bg-accent text-bg font-medium py-2 rounded hover:opacity-90 disabled:opacity-50 transition-opacity">
            {loading ? "Running..." : "Run Pre-Flight"}
          </button>
        </form>
      </div>

      {error && (
        <div className="bg-card border border-error rounded p-4 text-error">
          {error}
        </div>
      )}

      {result && (
        <div className="bg-card border border-border p-6 rounded">
          <div className="flex items-baseline gap-3 mb-2">
            <span className={`text-2xl font-bold ${verdictColor(result.verdict)}`}>
              {result.verdict}
            </span>
            <span className="text-muted">
              {result.classification} risk &middot; score {result.risk_score}
            </span>
          </div>
          <p className="text-fg mb-4">{result.reason}</p>

          <dl className="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
            <div>
              <dt className="text-muted">Status</dt>
              <dd className="font-mono">{result.status}</dd>
            </div>
            <div>
              <dt className="text-muted">Confidence</dt>
              <dd className="font-mono">{result.confidence}%</dd>
            </div>
            <div>
              <dt className="text-muted">Gas estimate</dt>
              <dd className="font-mono">{result.gas_estimate}</dd>
            </div>
            <div className="md:col-span-3">
              <dt className="text-muted">Evidence hash</dt>
              <dd className="font-mono break-all">{result.evidence_hash}</dd>
            </div>
          </dl>

          {result.coverage && Object.keys(result.coverage).length > 0 && (
            <div className="mt-4 text-sm">
              <p className="text-muted mb-1">Coverage</p>
              <ul className="space-y-1">
                {Object.entries(result.coverage).map(([stage, status]) => (
                  <li key={stage} className="font-mono">
                    <span className="text-muted">{stage}:</span> {status}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
