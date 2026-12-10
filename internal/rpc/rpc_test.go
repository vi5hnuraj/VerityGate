package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req.Method != "status" {
			t.Fatalf("unexpected method %q", req.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      0,
			"result": map[string]interface{}{
				"node_info": map[string]string{"network": "gnoland-1", "moniker": "test-node"},
				"sync_info": map[string]string{"latest_block_height": "4242"},
			},
		})
	}))
	defer srv.Close()

	status, err := NewClient(srv.URL).GetStatus(context.Background())
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.NodeInfo.Network != "gnoland-1" {
		t.Fatalf("unexpected network %q", status.NodeInfo.Network)
	}

	height, err := NewClient(srv.URL).GetLatestHeight(context.Background())
	if err != nil {
		t.Fatalf("GetLatestHeight: %v", err)
	}
	if height != 4242 {
		t.Fatalf("expected height 4242, got %d", height)
	}
}

func TestQueryDecodesNestedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      0,
			"result": map[string]interface{}{
				"response": map[string]interface{}{
					"ResponseBase": map[string]string{
						"Data": base64.StdEncoding.EncodeToString([]byte("hello from gno")),
					},
				},
			},
		})
	}))
	defer srv.Close()

	out, err := NewClient(srv.URL).EvalRealm(context.Background(), "gno.land/r/demo/counter.Render(\"\")")
	if err != nil {
		t.Fatalf("EvalRealm: %v", err)
	}
	if out != "hello from gno" {
		t.Fatalf("unexpected payload %q", out)
	}
}

func TestCallSurfacesRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      0,
			"error":   map[string]interface{}{"code": -32601, "message": "method not found"},
		})
	}))
	defer srv.Close()

	if _, err := NewClient(srv.URL).GetStatus(context.Background()); err == nil {
		t.Fatal("expected an error for an RPC error response")
	}
}

func TestIsValidGnoAddress(t *testing.T) {
	valid := []string{
		"g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc",
		"g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5",
	}
	for _, addr := range valid {
		if !IsValidGnoAddress(addr) {
			t.Errorf("expected %q to be valid", addr)
		}
	}

	invalid := []string{
		"",
		"g1",
		"cosmos1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc",
		"g1HALR92YFNTG9WQKN78YZLH250XHSAYNFQ2TNTC",
		"g1halr92yfntg9wqkn78yzlh250xhsaynfq2tnt",
		"g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntb",
	}
	for _, addr := range invalid {
		if IsValidGnoAddress(addr) {
			t.Errorf("expected %q to be invalid", addr)
		}
	}
}

func TestEvidenceHashIsDeterministic(t *testing.T) {
	a := map[string]interface{}{"pkg": "gno.land/r/demo/safe", "score": 12, "flags": []string{"a", "b"}}
	b := map[string]interface{}{"flags": []string{"a", "b"}, "score": 12, "pkg": "gno.land/r/demo/safe"}

	ha, err := EvidenceHash(a)
	if err != nil {
		t.Fatalf("hash a: %v", err)
	}
	hb, err := EvidenceHash(b)
	if err != nil {
		t.Fatalf("hash b: %v", err)
	}
	if ha != hb {
		t.Fatal("expected canonical hashing to be key-order independent")
	}

	ca, _ := CanonicalBytes(a)
	cb, _ := CanonicalBytes(b)
	if string(ca) != string(cb) {
		t.Fatalf("canonical bytes differ: %s vs %s", ca, cb)
	}
}
