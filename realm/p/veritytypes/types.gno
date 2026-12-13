package veritytypes

import "std"

// Status constants: 0=UNKNOWN, 1=CLEARED, 2=CAUTION, 3=BLOCKED
const (
	StatusUnknown uint8 = 0
	StatusCleared uint8 = 1
	StatusCaution uint8 = 2
	StatusBlocked uint8 = 3
)

// Verdict enum: mapped to risk classification levels
const (
	VerdictUnknown  uint8 = 0
	VerdictLow      uint8 = 1
	VerdictMedium   uint8 = 2
	VerdictHigh     uint8 = 3
	VerdictHoneypot uint8 = 4
)

// Reason codes returned by CheckSubject
const (
	ReasonAllowed         uint8 = 0
	ReasonNoRecord        uint8 = 1
	ReasonUnknown         uint8 = 2
	ReasonHigh            uint8 = 3
	ReasonHoneypot        uint8 = 4
	ReasonExpired         uint8 = 5
	ReasonFutureTimestamp uint8 = 6
)

// EvidenceHash is a 32-byte SHA-256 commitment hash.
type EvidenceHash [32]byte

// ChainHeight is the current block height.
type ChainHeight uint64

// Policy holds the freshness and spend validation logic.
type Policy struct {
	CurrentHeight uint64
	TTLSeconds    uint64
}

// Evidence holds the SHA-256 committed evidence document.
type Evidence struct {
	Hash      EvidenceHash
	Document  string
	Timestamp uint64
	Observer  string
}

// Record holds a single verdict record.
type Record struct {
	Verdict       uint8
	ObservedBlock uint64
	Timestamp     uint64
	EvidenceHash  EvidenceHash
}

// Entry represents a batch verdict input item.
type Entry struct {
	Subject       std.Address
	Verdict       uint8
	EvidenceHash  EvidenceHash
	ObservedBlock uint64
}

// RegistryState holds the global metadata of the verdict registry.
type RegistryState struct {
	TotalRecords uint64
	Recorder     std.Address
}

// AuditEntry represents one entry in the append-only audit log.
type AuditEntry struct {
	Index         uint64
	Subject       std.Address
	Verdict       uint8
	EvidenceHash  EvidenceHash
	ObservedBlock uint64
	Timestamp     uint64
	Recorder      std.Address
	Description   string
}

// PolicyResult is the outcome of a policy evaluation.
type PolicyResult struct {
	Allowed bool
	Reason  uint8
}
