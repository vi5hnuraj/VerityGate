package veritytypes

import "testing"

func TestIsFresh(t *testing.T) {
	if !IsFresh(Policy{CurrentHeight: 1000, TTLSeconds: 3600}, ChainHeight(1000)) {
		t.Fatal("expected zero elapsed height to be fresh")
	}
	if IsFresh(Policy{CurrentHeight: 1000, TTLSeconds: 100}, ChainHeight(1150)) {
		t.Fatal("expected elapsed > TTL to be stale")
	}
	if IsFresh(Policy{CurrentHeight: 1000, TTLSeconds: 100}, ChainHeight(900)) {
		t.Fatal("expected height before policy height to be stale")
	}
}

func TestValidateSpend(t *testing.T) {
	if !ValidateSpend(Policy{CurrentHeight: 1000, TTLSeconds: 3600}, 100, ChainHeight(1000)) {
		t.Fatal("expected positive spend within TTL to be allowed")
	}
	if ValidateSpend(Policy{CurrentHeight: 1000, TTLSeconds: 100}, 100, ChainHeight(1101)) {
		t.Fatal("expected expired policy spend to be denied")
	}
	if ValidateSpend(Policy{CurrentHeight: 1000, TTLSeconds: 3600}, 0, ChainHeight(1000)) {
		t.Fatal("expected zero spend to be denied")
	}
}
