package api

import (
	"net/http"
	"sync"
	"time"

	"veritygate/internal/scanner"
	"veritygate/internal/version"
)

// Server serves the VerityGate REST and SSE endpoints.
type Server struct {
	Config  Config
	scanner *scanner.Scanner

	mu          sync.RWMutex
	verdicts    map[string]VerdictRecord
	audits      []AuditEntry
	totalScans  uint64
	totalChecks uint64
	blockedCnt  uint64
	clearedCnt  uint64
	subscribers map[chan string]struct{}
}

// NewServer creates a configured VerityGate API server.
func NewServer(cfg Config) *Server {
	s := &Server{
		Config:      cfg,
		scanner:     scanner.NewScanner(),
		verdicts:    make(map[string]VerdictRecord),
		audits:      make([]AuditEntry, 0),
		subscribers: make(map[chan string]struct{}),
	}
	s.seedInitialVerdicts()
	return s
}

func (s *Server) seedInitialVerdicts() {
	hash := sha256Hex("gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate")
	subject := "gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate"
	s.verdicts[subject] = VerdictRecord{
		Subject:      subject,
		Verdict:      "CLEARED",
		RiskScore:    12,
		EvidenceHash: hash,
		Timestamp:    time.Now().Unix(),
		Reason:       "Verified VerityGate registry realm",
	}
}

// Handler returns the http.Handler with all documented /v1/* routes wired.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/v1/health", s.handleHealth)
	mux.HandleFunc("/v1/chain", s.handleChain)
	mux.HandleFunc("/v1/preflight", s.handlePreflight)
	mux.HandleFunc("/v1/scan", s.handleScan)
	mux.HandleFunc("/v1/verdict", s.handleVerdict)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/audit", s.handleAudit)
	mux.HandleFunc("/v1/events", s.handleEvents)
	return withCORS(mux)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "veritygate"})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"service": "veritygate",
		"version": version.Version,
		"networks": []string{
			"gnoland-1",
			"onyx-1",
		},
		"mainnet_rpc": s.Config.MainnetRPC,
		"testnet_rpc": s.Config.TestnetRPC,
	})
}
