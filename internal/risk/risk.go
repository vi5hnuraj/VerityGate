package risk

// Category weights used by the composite score. They sum to 1.0.
const (
	WeightStructural    = 0.40
	WeightAuthorization = 0.30
	WeightEvents        = 0.15
	WeightHygiene       = 0.15
)

// Score thresholds shared by the risk engine, scanner, and API.
const (
	// BlockMin is the minimum score for a BLOCKED status.
	BlockMin uint64 = 71
	// HighRiskMin is the minimum score for a HIGH risk level.
	HighRiskMin uint64 = 50
	// CautionMin is the minimum score for a CAUTION risk level.
	CautionMin uint64 = 31
)

// Hard floors. Some findings are disqualifying regardless of the weighted
// composite, so the score is raised to a floor instead of averaged away.
const (
	UnsafeImportFloor    uint64 = 85
	UnverifiedSpendFloor uint64 = 80
	ParseFailureFloor    uint64 = 75
	// SuspiciousIdentifierFloor applies to path-only scans whose subject
	// matches a known high-risk naming heuristic.
	SuspiciousIdentifierFloor uint64 = 85
)

// Level maps a 0-100 score to a coarse risk level.
func Level(score uint64) string {
	switch {
	case score >= BlockMin:
		return "HIGH"
	case score >= HighRiskMin:
		return "MEDIUM"
	case score >= CautionMin:
		return "CAUTION"
	default:
		return "LOW"
	}
}

// Status maps a score and verification state to a fail-closed status.
func Status(score uint64, verified bool) string {
	if score >= BlockMin {
		return "blocked"
	}
	if !verified {
		return "unknown"
	}
	return "ok"
}

// Clamp bounds a score to the inclusive 0-100 range.
func Clamp(score uint64) uint64 {
	if score > 100 {
		return 100
	}
	return score
}
