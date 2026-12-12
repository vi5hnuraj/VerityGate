package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req ScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return
	}

	target := strings.TrimSpace(req.PkgPath)
	if target == "" {
		target = strings.TrimSpace(req.Address)
	}
	if target == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pkgPath or address is required"})
		return
	}
	if req.ChainID == 0 {
		req.ChainID = 1
	}

	res := s.scanner.ScanRealm(target, req.Source, req.ChainID)
	verdict := verdictFromScore(res.RiskScore, res.Status)

	s.mu.Lock()
	s.verdicts[target] = VerdictRecord{
		Subject:      target,
		Verdict:      verdict,
		RiskScore:    res.RiskScore,
		EvidenceHash: res.EvidenceHash,
		Timestamp:    time.Now().Unix(),
		Reason:       strings.Join(res.Warnings, "; "),
	}
	s.mu.Unlock()

	reason := "AST scan completed"
	if len(res.Warnings) > 0 {
		reason = strings.Join(res.Warnings, "; ")
	}
	s.recordAudit("scan", target, verdict, res.RiskScore, res.EvidenceHash, reason)
	writeJSON(w, http.StatusOK, res)
}
