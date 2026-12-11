package simulator

import (
	"context"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

// Verdict represents the on-chain verdict result, mirroring VerityGate's Verdict enum.
// Values: 0=UNKNOWN, 1=LOW, 2=MEDIUM, 3=HIGH, 4=HONEYPOT
type Verdict uint8

const (
	VerdictUnknown  Verdict = 0
	VerdictLow      Verdict = 1
	VerdictMedium   Verdict = 2
	VerdictHigh     Verdict = 3
	VerdictHoneypot Verdict = 4
)

// PreFlightResult holds the result of a 3-stage pre-flight check.
type PreFlightResult struct {
	// Stage 1: On-chain verdict
	OnChainVerdict    Verdict
	OnChainFresh      bool
	OnChainAgeSeconds uint64

	// Stage 2: Evidence hash commitment
	EvidenceHashValid bool
	EvidenceHash      string
	CommittedHash     string

	// Stage 3: vm/qeval dry-run simulation
	SimulationSuccess bool
	SimulationRevert  bool
	SimulationReason  string
	AssetDeltas       map[string]*big.Int
	GasUsed           *big.Int
	Warnings          []string

	// Overall result
	OverallAllowed bool
	OverallReason  string
	RiskScore      uint64
	Status         string // "ok", "unknown", "blocked"
}

// PreFlightPipeline runs the 3-stage pre-flight pipeline for a transaction.
func PreFlightPipeline(
	ctx context.Context,
	transaction *Transaction,
	registryClient RegistryClient,
	evidenceChecker EvidenceCommitmentChecker,
	simulator VMSimulator,
) (*PreFlightResult, error) {

	result := &PreFlightResult{}

	// Stage 1: On-chain verdict lookup
	if onChainVerdict, fresh, age, err := registryClient.FetchVerdict(ctx, transaction.ToAddress, transaction.ChainID); err == nil {
		result.OnChainVerdict = onChainVerdict
		result.OnChainFresh = fresh
		result.OnChainAgeSeconds = age

		// Check TTL freshness
		if !fresh {
			result.OverallReason = "Evidence expired: TTL exceeded"
			result.Status = "unknown"
			return result, nil
		}
	} else {
		// No on-chain verdict found - UNKNOWN fail-closed
		result.OnChainVerdict = VerdictUnknown
		result.OverallReason = "No on-chain verdict found"
		result.Status = "unknown"
		return result, nil
	}

	// Stage 2: Evidence hash commitment check
	if isValid, committedHash, err := evidenceChecker.CheckCommitment(ctx, transaction.ToAddress, transaction.ChainID); err == nil {
		result.EvidenceHashValid = isValid
		result.CommittedHash = committedHash

		if !isValid {
			result.OverallReason = "Evidence hash mismatch: commitment verification failed"
			result.Status = "unknown"
			return result, nil
		}
	} else {
		result.EvidenceHashValid = false
		result.OverallReason = "Evidence commitment check failed"
		result.Status = "unknown"
		return result, nil
	}

	// Stage 3: vm/qeval dry-run simulation
	simResult := simulator.DryRun(ctx, transaction)

	result.SimulationSuccess = simResult.Success
	result.SimulationRevert = simResult.Reverted
	result.SimulationReason = simResult.Reason
	result.AssetDeltas = simResult.AssetDeltas
	result.GasUsed = simResult.GasUsed
	result.Warnings = simResult.Warnings

	// Determine overall result
	result.OverallAllowed, result.OverallReason = reEvaluateAllowance(result, simResult)

	// Compute risk score based on all stages
	result.RiskScore = reComputeRiskScore(result)

	// Set status
	result.Status = reDetermineStatus(result)

	return result, nil
}

// Transaction holds the transaction data for simulation.
type Transaction struct {
	FromAddress string
	ToAddress   string
	ChainID     uint64
	Data        string // realm call expression
	Value       *big.Int
	GasLimit    uint64
	GasPrice    *big.Int
}

// RegistryClient provides on-chain verdict registry queries.
type RegistryClient interface {
	FetchVerdict(ctx context.Context, toAddress string, chainID uint64) (Verdict, bool, uint64, error)
}

// EvidenceCommitmentChecker verifies SHA-256 evidence hash commitments.
type EvidenceCommitmentChecker interface {
	CheckCommitment(ctx context.Context, toAddress string, chainID uint64) (bool, string, error)
}

// VMSimulator provides vm/qeval dry-run simulation.
type VMSimulator interface {
	DryRun(ctx context.Context, tx *Transaction) *SimulationResult
}

// SimulationResult holds the result of a vm/qeval dry-run.
type SimulationResult struct {
	Success         bool
	Reverted        bool
	Reason          string
	AssetDeltas     map[string]*big.Int
	GasUsed         *big.Int
	Warnings        []string
	SimulationBlock uint64
}

// reEvaluateAllowance determines whether the transaction is allowed based on all stages.
func reEvaluateAllowance(result *PreFlightResult, simResult *SimulationResult) (bool, string) {
	// If on-chain verdict is HONEYPOT, always deny
	if result.OnChainVerdict == VerdictHoneypot {
		return false, "On-chain verdict: HONEYPOT"
	}

	// If on-chain verdict is HIGH, deny
	if result.OnChainVerdict == VerdictHigh {
		return false, "On-chain verdict: HIGH risk"
	}

	// If simulation reverted, analyze the reason
	if simResult.Reverted {
		// Certain revert reasons always block
		blockedReasons := []string{
			"insufficient funds",
			"execution failed",
			"out of gas",
		}
		for _, blockedReason := range blockedReasons {
			if strings.Contains(strings.ToLower(simResult.Reason), blockedReason) {
				return false, "Simulation reverted: " + simResult.Reason
			}
		}
		// Other reverts may be allowed with caution
		return true, "Simulation reverted: " + simResult.Reason + " (caution advised)"
	}

	// If honeypot detected in simulation warnings
	if len(simResult.Warnings) > 0 {
		for _, w := range simResult.Warnings {
			if strings.Contains(strings.ToLower(w), "honeypot") || strings.Contains(strings.ToLower(w), "cannot sell") {
				return false, "Simulation warning: honeypot detected"
			}
		}
	}

	// Default: allow with caution
	return true, "Allowed by pre-flight pipeline"
}

// reComputeRiskScore computes a composite risk score from all stages.
func reComputeRiskScore(result *PreFlightResult) uint64 {
	score := uint64(0)

	// Start with on-chain verdict contribution
	switch result.OnChainVerdict {
	case VerdictHoneypot:
		score = 100 // HONEYPOT_FLOOR
	case VerdictHigh:
		score = 80
	case VerdictMedium:
		score = 50
	case VerdictLow:
		score = 25
	case VerdictUnknown:
		score = 0
	}

	// Adjust based on evidence freshness
	if !result.OnChainFresh {
		score = min(score+20, 100)
	}

	// Adjust based on simulation. A clean dry-run may lower a low/medium
	// verdict, but it must never soften a HONEYPOT or HIGH verdict.
	if result.SimulationSuccess {
		if result.SimulationRevert {
			score = min(score+15, 100)
		} else if result.OnChainVerdict != VerdictHoneypot && result.OnChainVerdict != VerdictHigh {
			score = max(score-10, 0)
		}
	} else {
		score = min(score+30, 100) // simulation failed = higher risk
	}

	// Cap at 100
	if score > 100 {
		score = 100
	}

	return score
}

// reDetermineStatus determines the final status based on all stages.
func reDetermineStatus(result *PreFlightResult) string {
	// Fail-closed: unknown status if any stage is unknown
	if result.Status == "unknown" {
		return "unknown"
	}

	// If on-chain verdict is HONEYPOT, block
	if result.OnChainVerdict == VerdictHoneypot {
		return "blocked"
	}

	// If on-chain verdict is HIGH, block
	if result.OnChainVerdict == VerdictHigh {
		return "blocked"
	}

	// If simulation failed, unknown
	if !result.SimulationSuccess {
		return "unknown"
	}

	// Default: ok
	return "ok"
}

// HTTPVMSimulator implements VMSimulator using HTTP JSON-RPC calls to vm/qeval.
type HTTPVMSimulator struct {
	rpcEndpoint string
	client      *http.Client
}

// NewHTTPVMSimulator creates a new HTTP-based VM simulator.
func NewHTTPVMSimulator(endpoint string) *HTTPVMSimulator {
	return &HTTPVMSimulator{
		rpcEndpoint: endpoint,
		client:      &http.Client{Timeout: 30 * time.Second},
	}
}

// DryRun performs a vm/qeval dry-run simulation of a transaction.
func (s *HTTPVMSimulator) DryRun(ctx context.Context, tx *Transaction) *SimulationResult {
	payload := map[string]interface{}{
		"from":    tx.FromAddress,
		"to":      tx.ToAddress,
		"data":    tx.Data,
		"value":   tx.Value.String(),
		"chainId": tx.ChainID,
	}

	if tx.GasLimit > 0 {
		payload["gasLimit"] = tx.GasLimit
	}
	if tx.GasPrice != nil {
		payload["gasPrice"] = tx.GasPrice.String()
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.rpcEndpoint, strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	var simResult SimulationResult
	if err := json.Unmarshal(respBody, &simResult); err != nil {
		return nil
	}

	return &simResult
}

// DefaultHTTPVMSimulator is a default instance pointing to gnoland-1 mainnet.
var DefaultHTTPVMSimulator = NewHTTPVMSimulator("https://rpc.gno.land:443")
