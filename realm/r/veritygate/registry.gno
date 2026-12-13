package veritygate

import (
	"encoding/hex"
	"std"
	"strconv"
	"time"

	"gno.land/p/nt/avl/v0"
	types "gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes"
)

// Global registry state stored in an AVL tree keyed by subject address string.
var (
	registryState types.RegistryState
	registryTree  = avl.NewTree()
)

func init() {
	registryState.Recorder = std.PrevRealm().Address()
}

// InitRecorder sets or transfers the authorized recorder address.
func InitRecorder(recorder std.Address) {
	if recorder == "" {
		panic("veritygate: zero recorder address")
	}
	caller := std.PrevRealm().Address()
	if registryState.Recorder != "" && caller != "" && caller != registryState.Recorder {
		panic("veritygate: caller is not recorder")
	}
	registryState.Recorder = recorder
}

// RecordVerdict records a verdict for a subject address.
func RecordVerdict(subject std.Address, verdict uint8, evidenceHash types.EvidenceHash, observedBlock uint64) {
	if subject == "" {
		panic("veritygate: zero subject address")
	}
	if evidenceHash == (types.EvidenceHash{}) {
		panic("veritygate: zero evidence hash")
	}
	caller := std.PrevRealm().Address()
	if registryState.Recorder != "" && caller != "" && caller != registryState.Recorder {
		panic("veritygate: caller is not recorder")
	}

	now := uint64(time.Now().Unix())
	record := types.Record{
		Verdict:       verdict,
		ObservedBlock: observedBlock,
		Timestamp:     now,
		EvidenceHash:  evidenceHash,
	}

	registryTree.Set(string(subject), record)
	registryState.TotalRecords++

	std.Emit(
		"VerdictRecorded",
		"subject", string(subject),
		"verdict", strconv.FormatUint(uint64(verdict), 10),
		"observedBlock", strconv.FormatUint(observedBlock, 10),
		"timestamp", strconv.FormatUint(now, 10),
	)
}

// PublishVerdict is a CLI-friendly entrypoint for gnokey maketx call.
func PublishVerdict(subject string, verdict uint8, evidenceHashHex string, observedBlock uint64) {
	if len(evidenceHashHex) != 64 {
		panic("veritygate: evidenceHashHex must be 64 hex characters")
	}
	raw, err := hex.DecodeString(evidenceHashHex)
	if err != nil || len(raw) != 32 {
		panic("veritygate: invalid hex evidence hash")
	}

	var hash types.EvidenceHash
	copy(hash[:], raw)

	subj := std.Address(subject)
	RecordVerdict(subj, verdict, hash, observedBlock)
	AppendAuditEntry(subj, verdict, hash, observedBlock, std.PrevRealm().Address(), "Published via PublishVerdict")
}

// RecordBatch records up to 50 verdicts in a single call.
func RecordBatch(entries []types.Entry) {
	if len(entries) == 0 {
		std.Emit("EmptyBatch")
		return
	}
	if len(entries) > 50 {
		std.Emit(
			"BatchTooLarge",
			"count", strconv.Itoa(len(entries)),
			"max", "50",
		)
		return
	}

	for _, entry := range entries {
		RecordVerdict(entry.Subject, entry.Verdict, entry.EvidenceHash, entry.ObservedBlock)
	}
}

// LatestRecord returns the latest record for a subject, or the zero UNKNOWN record.
func LatestRecord(subject std.Address) types.Record {
	val, found := registryTree.Get(string(subject))
	if !found {
		return types.Record{}
	}
	rec, ok := val.(types.Record)
	if !ok {
		return types.Record{}
	}
	return rec
}

// HasRecord reports whether a subject has a recorded verdict.
func HasRecord(subject std.Address) bool {
	_, found := registryTree.Get(string(subject))
	return found
}

// GetRecorder returns the current authorized recorder address.
func GetRecorder() std.Address {
	return registryState.Recorder
}

// TotalRecords returns the total number of verdict recordings.
func TotalRecords() uint64 {
	return registryState.TotalRecords
}
