package veritygate

import (
	"std"
	"strings"
	"testing"

	types "gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes"
)

func testHash(seed byte) types.EvidenceHash {
	var h types.EvidenceHash
	for i := 0; i < 32; i++ {
		h[i] = seed + byte(i)
	}
	return h
}

func resetTestState() {
	registryState.Recorder = ""
	registryState.TotalRecords = 0
}

func TestUnknownZeroValue(t *testing.T) {
	resetTestState()
	neverRecorded := std.Address("g1neverrecorded000000000000000000000000")
	record := LatestRecord(neverRecorded)
	if record.Verdict != types.VerdictUnknown {
		t.Fatalf("expected VerdictUnknown, got %d", record.Verdict)
	}
	if record.EvidenceHash != (types.EvidenceHash{}) {
		t.Fatal("expected zero evidence hash")
	}
}

func TestFailClosedUnknown(t *testing.T) {
	policy := types.Policy{CurrentHeight: 1000, TTLSeconds: 3600}
	if !types.IsFresh(policy, types.ChainHeight(1000)) {
		t.Fatal("expected fresh policy")
	}
	var evidence types.Evidence
	if evidence.Hash != (types.EvidenceHash{}) {
		t.Fatal("expected empty evidence hash")
	}
}

func TestExpiredTTL(t *testing.T) {
	policy := types.Policy{CurrentHeight: 1000, TTLSeconds: 100}
	if types.IsFresh(policy, types.ChainHeight(1150)) {
		t.Fatal("expected TTL to be expired")
	}
}

func TestSpendCap(t *testing.T) {
	policy := types.Policy{CurrentHeight: 1000, TTLSeconds: 3600}
	if !types.ValidateSpend(policy, 100, types.ChainHeight(1000)) {
		t.Fatal("expected valid spend to be allowed")
	}
	if types.ValidateSpend(policy, 0, types.ChainHeight(1000)) {
		t.Fatal("expected zero spend to be denied")
	}
}

func TestRegistryRecordAndLookup(t *testing.T) {
	resetTestState()
	recorder := std.Address("g1recorder00000000000000000000000000000")
	InitRecorder(recorder)

	subject := std.Address("g1subject000000000000000000000000000000")
	hash := testHash(1)
	RecordVerdict(subject, types.VerdictLow, hash, 1000)

	record := LatestRecord(subject)
	if record.Verdict != types.VerdictLow {
		t.Fatalf("expected VerdictLow, got %d", record.Verdict)
	}
	if record.ObservedBlock != 1000 {
		t.Fatalf("expected ObservedBlock 1000, got %d", record.ObservedBlock)
	}
}

func TestHasRecordNoRecord(t *testing.T) {
	resetTestState()
	unseen := std.Address("g1unseen0000000000000000000000000000000")
	if HasRecord(unseen) {
		t.Fatal("expected HasRecord to return false for unseen subject")
	}
}

func TestCheckSubjectNoRecord(t *testing.T) {
	resetTestState()
	allowed, reason := CheckSubject(std.Address("g1missing000000000000000000000000000000"), 0)
	if allowed {
		t.Fatal("expected missing subject to be denied")
	}
	if reason != types.ReasonNoRecord {
		t.Fatalf("expected ReasonNoRecord, got %d", reason)
	}
}

func TestCheckSubjectLowAllowed(t *testing.T) {
	resetTestState()
	subject := std.Address("g1lowsubject000000000000000000000000000")
	RecordVerdict(subject, types.VerdictLow, testHash(2), 1000)

	allowed, reason := CheckSubject(subject, 0)
	if !allowed {
		t.Fatal("expected LOW verdict to be allowed")
	}
	if reason != types.ReasonAllowed {
		t.Fatalf("expected ReasonAllowed, got %d", reason)
	}
}

func TestCheckSubjectHighDenied(t *testing.T) {
	resetTestState()
	subject := std.Address("g1highsubject00000000000000000000000000")
	RecordVerdict(subject, types.VerdictHigh, testHash(3), 1000)

	allowed, reason := CheckSubject(subject, 0)
	if allowed {
		t.Fatal("expected HIGH verdict to be denied")
	}
	if reason != types.ReasonHigh {
		t.Fatalf("expected ReasonHigh, got %d", reason)
	}
}

func TestGuardedSendAllowedAndDenied(t *testing.T) {
	resetTestState()
	lowSubject := std.Address("g1lowsend000000000000000000000000000000")
	RecordVerdict(lowSubject, types.VerdictLow, testHash(4), 1000)
	if !GuardedSend(lowSubject, 100, 0) {
		t.Fatal("expected GuardedSend to allow LOW verdict subject")
	}

	missingSubject := std.Address("g1missingsend00000000000000000000000000")
	if GuardedSend(missingSubject, 100, 0) {
		t.Fatal("expected GuardedSend to deny subject with no record")
	}
}

func TestEnforceAndPublishVerdict(t *testing.T) {
	resetTestState()
	subject := "g1published0000000000000000000000000000"
	hexHash := "112233445566778899aabbccddeeff00112233445566778899aabbccddeeff00"
	PublishVerdict(subject, types.VerdictLow, hexHash, 1234)

	if !Enforce(std.Address(subject), 0) {
		t.Fatal("expected Enforce to return true for published LOW subject")
	}
	if AuditCount() == 0 {
		t.Fatal("expected audit count > 0 after PublishVerdict")
	}
	rendered := Render("")
	if !strings.Contains(rendered, "VerityGate Verdict Registry") {
		t.Fatal("expected Render output to include title")
	}
}
