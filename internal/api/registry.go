package api

import (
	"net/http"
	"strings"
)

func (s *Server) handleVerdict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	if subject == "" {
		subject = strings.TrimSpace(r.URL.Query().Get("pkgPath"))
	}
	if subject == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "subject query parameter is required"})
		return
	}

	s.mu.RLock()
	rec, ok := s.verdicts[subject]
	s.mu.RUnlock()

	if !ok {
		writeJSON(w, http.StatusOK, VerdictRecord{
			Subject: subject,
			Verdict: "UNKNOWN",
			Reason:  "No on-chain verdict recorded (fail-closed)",
		})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	s.mu.RLock()
	stats := map[string]interface{}{
		"total_scans":        s.totalScans,
		"total_preflights":   s.totalChecks,
		"cleared_count":      s.clearedCnt,
		"blocked_count":      s.blockedCnt,
		"registered_count":   len(s.verdicts),
		"audit_entries":      len(s.audits),
		"active_sse_clients": len(s.subscribers),
	}
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	s.mu.RLock()
	entries := make([]AuditEntry, len(s.audits))
	copy(entries, s.audits)
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":   len(entries),
		"entries": entries,
	})
}
