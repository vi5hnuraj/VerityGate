package veritytypes

// IsFresh checks whether the evidence is fresh enough given the current chain height.
// Returns true if the elapsed height is within TTLSeconds of the policy height.
func IsFresh(policy Policy, currentHeight ChainHeight) bool {
	if uint64(currentHeight) < policy.CurrentHeight {
		return false
	}
	elapsed := uint64(currentHeight) - policy.CurrentHeight
	return elapsed <= policy.TTLSeconds
}

// ValidateSpend checks whether a uGNOT spend is valid given the policy and current height.
// Returns true if the spend is positive and the policy is still fresh.
func ValidateSpend(policy Policy, ugnot uint64, currentHeight ChainHeight) bool {
	if !IsFresh(policy, currentHeight) {
		return false
	}
	return ugnot > 0
}
