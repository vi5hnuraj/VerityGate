package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	srv := NewServer(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %v", body["status"])
	}
}

func TestPreflightAndStatsAndAuditEndpoints(t *testing.T) {
	srv := NewServer(DefaultConfig())
	handler := srv.Handler()

	// 1. Cleared preflight call
	clearedPayload := `{"pkgPath":"gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate","funcName":"Enforce","args":"{}","sendUgnot":1000,"caller":"g1caller000000000000000000000000000000"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/preflight", bytes.NewBufferString(clearedPayload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on preflight, got %d", rec.Code)
	}
	var preResp PreflightResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &preResp); err != nil {
		t.Fatalf("unmarshal preflight: %v", err)
	}
	if preResp.Verdict != "CLEARED" {
		t.Fatalf("expected CLEARED, got %s", preResp.Verdict)
	}

	// 2. Blocked spend-cap preflight call
	blockedPayload := `{"pkgPath":"gno.land/r/demo/vault","funcName":"Drain","args":"{}","sendUgnot":50000000,"caller":"g1caller000000000000000000000000000000"}`
	req = httptest.NewRequest(http.MethodPost, "/v1/preflight", bytes.NewBufferString(blockedPayload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on blocked preflight, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &preResp); err != nil {
		t.Fatalf("unmarshal blocked preflight: %v", err)
	}
	if preResp.Verdict != "BLOCKED" {
		t.Fatalf("expected BLOCKED, got %s", preResp.Verdict)
	}

	// 3. Scan endpoint
	scanPayload := `{"pkgPath":"gno.land/r/demo/safe","source":"package safe\nimport \"std\"\nfunc Ping() { std.Emit(\"Ping\") }","chainId":1}`
	req = httptest.NewRequest(http.MethodPost, "/v1/scan", bytes.NewBufferString(scanPayload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on scan, got %d", rec.Code)
	}

	// 4. Verdict lookup
	req = httptest.NewRequest(http.MethodGet, "/v1/verdict?subject=gno.land/r/demo/safe", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on verdict, got %d", rec.Code)
	}

	// 5. Audit & Stats
	req = httptest.NewRequest(http.MethodGet, "/v1/audit", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on audit, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/stats", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on stats, got %d", rec.Code)
	}
}
