package simulator

import (
	"context"
	"errors"
	"math/big"
	"testing"
)

type fakeRegistry struct {
	verdict Verdict
	fresh   bool
	age     uint64
	err     error
}

func (f fakeRegistry) FetchVerdict(ctx context.Context, toAddress string, chainID uint64) (Verdict, bool, uint64, error) {
	return f.verdict, f.fresh, f.age, f.err
}

type fakeEvidence struct {
	valid bool
	hash  string
	err   error
}

func (f fakeEvidence) CheckCommitment(ctx context.Context, toAddress string, chainID uint64) (bool, string, error) {
	return f.valid, f.hash, f.err
}

type fakeSimulator struct {
	result *SimulationResult
}

func (f fakeSimulator) DryRun(ctx context.Context, tx *Transaction) *SimulationResult {
	return f.result
}

func testTransaction() *Transaction {
	return &Transaction{
		FromAddress: "g1caller",
		ToAddress:   "gno.land/r/demo/vault",
		ChainID:     1,
		Data:        `Withdraw("10ugnot")`,
		Value:       big.NewInt(0),
	}
}

func TestPipelineAllowsCleanTransaction(t *testing.T) {
	result, err := PreFlightPipeline(
		context.Background(),
		testTransaction(),
		fakeRegistry{verdict: VerdictLow, fresh: true, age: 30},
		fakeEvidence{valid: true, hash: "abc123"},
		fakeSimulator{result: &SimulationResult{Success: true, GasUsed: big.NewInt(125000)}},
	)
	if err != nil {
		t.Fatalf("pipeline: %v", err)
	}
	if !result.OverallAllowed {
		t.Fatalf("expected allowed, got %q", result.OverallReason)
	}
	if result.Status != "ok" {
		t.Fatalf("expected ok status, got %s", result.Status)
	}
	if result.RiskScore > 30 {
		t.Fatalf("expected low risk score, got %d", result.RiskScore)
	}
}

func TestPipelineFailsClosedWithoutVerdict(t *testing.T) {
	result, err := PreFlightPipeline(
		context.Background(),
		testTransaction(),
		fakeRegistry{err: errors.New("not found")},
		fakeEvidence{valid: true},
		fakeSimulator{result: &SimulationResult{Success: true}},
	)
	if err != nil {
		t.Fatalf("pipeline: %v", err)
	}
	if result.OverallAllowed {
		t.Fatal("expected fail-closed denial without an on-chain verdict")
	}
	if result.Status != "unknown" {
		t.Fatalf("expected unknown status, got %s", result.Status)
	}
}

func TestPipelineBlocksHoneypotVerdict(t *testing.T) {
	result, err := PreFlightPipeline(
		context.Background(),
		testTransaction(),
		fakeRegistry{verdict: VerdictHoneypot, fresh: true},
		fakeEvidence{valid: true},
		fakeSimulator{result: &SimulationResult{Success: true}},
	)
	if err != nil {
		t.Fatalf("pipeline: %v", err)
	}
	if result.OverallAllowed {
		t.Fatal("expected honeypot verdict to be denied")
	}
	if result.Status != "blocked" {
		t.Fatalf("expected blocked status, got %s", result.Status)
	}
	if result.RiskScore < 100 {
		t.Fatalf("expected honeypot floor, got %d", result.RiskScore)
	}
}

func TestPipelineRejectsStaleEvidence(t *testing.T) {
	result, err := PreFlightPipeline(
		context.Background(),
		testTransaction(),
		fakeRegistry{verdict: VerdictLow, fresh: false, age: 7200},
		fakeEvidence{valid: true},
		fakeSimulator{result: &SimulationResult{Success: true}},
	)
	if err != nil {
		t.Fatalf("pipeline: %v", err)
	}
	if result.OverallAllowed {
		t.Fatal("expected stale evidence to be denied")
	}
	if result.Status != "unknown" {
		t.Fatalf("expected unknown status, got %s", result.Status)
	}
}
