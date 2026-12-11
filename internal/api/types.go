package api

import "veritygate/internal/config"

// Config configures the VerityGate HTTP/SSE API server.
type Config struct {
	MainnetRPC    string
	TestnetRPC    string
	TTLSeconds    uint64
	MaxRiskScore  uint64
	SpendCapUgnot uint64
}

// DefaultConfig returns the default Gno.land mainnet/testnet API configuration.
func DefaultConfig() Config {
	return Config{
		MainnetRPC:    config.MainnetRPC,
		TestnetRPC:    config.TestnetRPC,
		TTLSeconds:    3600,
		MaxRiskScore:  70,
		SpendCapUgnot: 10_000_000,
	}
}

// VerdictRecord represents an on-chain/cached verdict entry.
type VerdictRecord struct {
	Subject      string `json:"subject"`
	Verdict      string `json:"verdict"`
	RiskScore    uint64 `json:"risk_score"`
	EvidenceHash string `json:"evidence_hash"`
	Timestamp    int64  `json:"timestamp"`
	Reason       string `json:"reason"`
}

// AuditEntry represents a recorded scan or preflight event.
type AuditEntry struct {
	ID           uint64 `json:"id"`
	Type         string `json:"type"`
	Subject      string `json:"subject"`
	Verdict      string `json:"verdict"`
	RiskScore    uint64 `json:"risk_score"`
	EvidenceHash string `json:"evidence_hash"`
	Timestamp    int64  `json:"timestamp"`
	Reason       string `json:"reason"`
}

// PreflightRequest is the input payload for POST /v1/preflight.
type PreflightRequest struct {
	PkgPath   string `json:"pkgPath"`
	FuncName  string `json:"funcName"`
	Args      string `json:"args"`
	SendUgnot uint64 `json:"sendUgnot"`
	Caller    string `json:"caller"`
	ChainID   uint64 `json:"chainId"`
	AgeSec    uint64 `json:"ageSeconds"`
}

// PreflightResponse is the 3-stage pipeline response for POST /v1/preflight.
type PreflightResponse struct {
	Verdict        string            `json:"verdict"`
	RiskScore      uint64            `json:"risk_score"`
	Classification string            `json:"classification"`
	Status         string            `json:"status"`
	Reason         string            `json:"reason"`
	EvidenceHash   string            `json:"evidence_hash"`
	GasEstimate    uint64            `json:"gas_estimate"`
	Coverage       map[string]string `json:"coverage"`
	Confidence     uint64            `json:"confidence"`
}

// ScanRequest is the input payload for POST /v1/scan.
type ScanRequest struct {
	PkgPath string `json:"pkgPath"`
	Address string `json:"address"`
	Source  string `json:"source"`
	ChainID uint64 `json:"chainId"`
}
