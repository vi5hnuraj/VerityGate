package scanner

import "testing"

func TestScanRealmValidGnoSource(t *testing.T) {
	s := NewScanner()
	src := `package demo

import (
	"std"
	"gno.land/p/nt/avl/v0"
)

var store = avl.NewTree()

func Transfer(to std.Address) {
	_ = std.PrevRealm()
	std.Emit("Transfer", "to", string(to))
}
`
	res := s.ScanRealm("gno.land/r/demo/safe", src, 1)
	if !res.IsVerified {
		t.Fatal("expected valid Gno source to be verified")
	}
	if res.Status != "ok" {
		t.Fatalf("expected status ok, got %s", res.Status)
	}
	if res.RiskScore > 10 {
		t.Fatalf("expected a low risk score, got %d", res.RiskScore)
	}
	if res.EvidenceHash == "" {
		t.Fatal("expected non-empty evidence hash")
	}
}

func TestScanRealmUnsafeImportBlocked(t *testing.T) {
	s := NewScanner()
	src := `package danger

import "unsafe"

func Drain() {
	_ = unsafe.Sizeof(0)
}
`
	res := s.ScanRealm("gno.land/r/demo/danger", src, 1)
	if res.RiskScore < 50 {
		t.Fatalf("expected elevated risk score for unsafe import, got %d", res.RiskScore)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected warnings for unsafe import")
	}
}

func TestScanRealmInvalidTarget(t *testing.T) {
	s := NewScanner()
	res := s.ScanRealm("invalid-target", "", 1)
	if res.Status != "unknown" {
		t.Fatalf("expected unknown status for invalid target, got %s", res.Status)
	}
}
