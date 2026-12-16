import { useState } from "react"
import { VERITYGATE_REALM } from "../lib/api"

const DEFAULT_SUBJECT = "g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc"

function buildSnippet(subject: string): string {
  return `package myrealm

import (
	"std"

	veritygate "${VERITYGATE_REALM}"
)

// Withdraw guards a privileged action behind VerityGate's fail-closed Enforce.
func Withdraw(maxAge uint64) {
	subject := std.Address("${subject}")
	veritygate.Enforce(subject, maxAge) // panics unless the subject is cleared
	std.Emit("Withdraw", "subject", string(subject))
}
`
}

export default function IntegratePage() {
  const [subject, setSubject] = useState(DEFAULT_SUBJECT)
  const [copied, setCopied] = useState(false)

  const snippet = buildSnippet(subject.trim() || DEFAULT_SUBJECT)

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(snippet)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      setCopied(false)
    }
  }

  return (
    <div className="min-h-screen bg-bg text-fg p-8">
      <a href="/" className="text-muted text-sm hover:text-accent">
        &larr; Dashboard
      </a>
      <h1 className="text-2xl font-bold mt-2 mb-1">
        1-Line Cross-Realm Integration Builder
      </h1>
      <p className="text-muted mb-6">
        Generate the guard call for your own Gno realm. The imported path is
        the live mainnet VerityGate realm.
      </p>

      <div className="bg-card border border-border p-6 rounded mb-6">
        <label className="text-muted text-sm">Subject address to protect</label>
        <input
          type="text"
          value={subject}
          onChange={(e) => setSubject(e.target.value)}
          placeholder={DEFAULT_SUBJECT}
          className="w-full bg-bg border border-border rounded p-2 mt-1 font-mono text-sm"
        />
      </div>

      <div>
        <div className="flex items-center justify-between mb-3">
          <h2 className="text-lg font-medium">Generated Gno code</h2>
          <button
            type="button"
            onClick={copy}
            className="text-sm border border-border rounded px-3 py-1 text-muted hover:text-accent hover:border-accent transition-colors">
            {copied ? "Copied" : "Copy"}
          </button>
        </div>
        <pre className="bg-card border border-border p-4 rounded overflow-auto">
          <code className="font-mono text-sm">{snippet}</code>
        </pre>
        <p className="mt-3 text-sm text-muted">
          Deploy your realm after the VerityGate registry is live, then call{" "}
          <span className="font-mono">Enforce</span> before any privileged
          state change. Unknown subjects fail closed.
        </p>
      </div>
    </div>
  )
}
