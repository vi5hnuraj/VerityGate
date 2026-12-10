package rpc

import (
	"crypto/sha256"
	"encoding/json"
)

// CanonicalBytes returns compact JSON with deterministic (sorted) map keys.
// encoding/json sorts map keys, which makes this a stable canonical form.
func CanonicalBytes(payload map[string]interface{}) ([]byte, error) {
	return json.Marshal(payload)
}

// EvidenceHash computes the SHA-256 commitment over canonical evidence bytes.
func EvidenceHash(payload map[string]interface{}) ([32]byte, error) {
	canonical, err := CanonicalBytes(payload)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(canonical), nil
}
