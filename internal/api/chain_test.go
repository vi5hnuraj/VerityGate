package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChainEndpoint(t *testing.T) {
	node := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      0,
			"result": map[string]interface{}{
				"node_info": map[string]string{"network": "gnoland-1", "moniker": "verity-node"},
				"sync_info": map[string]string{
					"latest_block_height": "123456",
					"latest_block_time":   "2026-01-01T00:00:00Z",
				},
			},
		})
	}))
	defer node.Close()

	cfg := DefaultConfig()
	cfg.MainnetRPC = node.URL
	srv := NewServer(cfg)

	req := httptest.NewRequest(http.MethodGet, "/v1/chain", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal chain response: %v", err)
	}
	if body["network"] != "gnoland-1" {
		t.Fatalf("expected gnoland-1, got %v", body["network"])
	}
	if body["latest_block_height"] != "123456" {
		t.Fatalf("expected block height 123456, got %v", body["latest_block_height"])
	}
}

func TestChainEndpointFailsClosed(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MainnetRPC = "http://127.0.0.1:1"
	srv := NewServer(cfg)

	req := httptest.NewRequest(http.MethodGet, "/v1/chain", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal chain error: %v", err)
	}
	if body["status"] != "unknown" {
		t.Fatalf("expected fail-closed status unknown, got %v", body["status"])
	}
}
