package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 16)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.subscribers, ch)
		close(ch)
		s.mu.Unlock()
	}()

	fmt.Fprintf(w, "event: connected\ndata: {\"status\":\"listening\"}\n\n")
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			fmt.Fprintf(w, "event: audit\ndata: %s\n\n", msg)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) recordAudit(kind, subject, verdict string, riskScore uint64, evidenceHash, reason string) {
	s.mu.Lock()
	if kind == "scan" {
		s.totalScans++
	} else {
		s.totalChecks++
	}
	if verdict == "BLOCKED" {
		s.blockedCnt++
	} else if verdict == "CLEARED" {
		s.clearedCnt++
	}

	entry := AuditEntry{
		ID:           uint64(len(s.audits) + 1),
		Type:         kind,
		Subject:      subject,
		Verdict:      verdict,
		RiskScore:    riskScore,
		EvidenceHash: evidenceHash,
		Timestamp:    time.Now().Unix(),
		Reason:       reason,
	}
	s.audits = append(s.audits, entry)

	payload, _ := json.Marshal(entry)
	msg := string(payload)
	for ch := range s.subscribers {
		select {
		case ch <- msg:
		default:
		}
	}
	s.mu.Unlock()
}
