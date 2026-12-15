export const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080"

export const VERITYGATE_REALM =
  "gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate"

export interface PreflightRequest {
  pkgPath: string
  funcName: string
  args?: string
  sendUgnot: number
  caller: string
  chainId?: number
  ageSeconds?: number
}

export interface PreflightResponse {
  verdict: string
  risk_score: number
  classification: string
  status: string
  reason: string
  evidence_hash: string
  gas_estimate: number
  coverage: Record<string, string>
  confidence: number
}

export interface ScanRequest {
  pkgPath: string
  address?: string
  source?: string
  chainId?: number
}

export interface ScanResult {
  pkg_path: string
  chain_id: number
  network: string
  is_realm: boolean
  is_verified: boolean
  evidence_hash: string
  functions: string[]
  imports: string[]
  checks: Record<string, boolean>
  warnings: string[]
  risk_score: number
  risk_level: string
  status: string
}

export interface VerdictRecord {
  subject: string
  verdict: string
  risk_score: number
  evidence_hash: string
  timestamp: number
  reason: string
}

export interface AuditEntry {
  id: number
  type: string
  subject: string
  verdict: string
  risk_score: number
  evidence_hash: string
  timestamp: number
  reason: string
}

export interface AuditResponse {
  count: number
  entries: AuditEntry[]
}

export interface StatsResponse {
  total_scans: number
  total_preflights: number
  cleared_count: number
  blocked_count: number
  registered_count: number
  audit_entries: number
  active_sse_clients: number
}

export interface ChainStatus {
  status: string
  chain_id: number
  network?: string
  moniker?: string
  latest_block_height?: string
  latest_block_time?: string
  catching_up?: boolean
  error?: string
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const message =
      (data as { error?: string }).error || `Request failed (${res.status})`
    throw new Error(message)
  }
  return data as T
}

export function preflight(body: PreflightRequest): Promise<PreflightResponse> {
  return request<PreflightResponse>("/v1/preflight", {
    method: "POST",
    body: JSON.stringify(body),
  })
}

export function scanRealm(body: ScanRequest): Promise<ScanResult> {
  return request<ScanResult>("/v1/scan", {
    method: "POST",
    body: JSON.stringify(body),
  })
}

export function getVerdict(subject: string): Promise<VerdictRecord> {
  return request<VerdictRecord>(
    `/v1/verdict?subject=${encodeURIComponent(subject)}`
  )
}

export function getAudit(): Promise<AuditResponse> {
  return request<AuditResponse>("/v1/audit")
}

export function getStats(): Promise<StatsResponse> {
  return request<StatsResponse>("/v1/stats")
}

export function getChain(chainId = 1): Promise<ChainStatus> {
  return request<ChainStatus>(`/v1/chain?chainId=${chainId}`)
}

export const eventsUrl = `${API_BASE}/v1/events`

export function riskLabel(score: number): string {
  if (score >= 71) return "HIGH"
  if (score >= 50) return "MEDIUM"
  if (score >= 31) return "CAUTION"
  return "LOW"
}
