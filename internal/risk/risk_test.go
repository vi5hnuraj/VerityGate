package risk

import "testing"

func TestScoreCleanRealm(t *testing.T) {
	out := Score(Signals{
		IsRealm:           true,
		SourceProvided:    true,
		ParseOK:           true,
		UsesStd:           true,
		UsesAVL:           true,
		HasCallerAuth:     true,
		HasEmit:           true,
		ExportedFunctions: 2,
		Imports:           []string{"std", "gno.land/p/nt/avl/v0"},
	})

	if out.Score > 10 {
		t.Fatalf("expected a low score for a clean realm, got %d", out.Score)
	}
	if out.Level != "LOW" {
		t.Fatalf("expected LOW level, got %s", out.Level)
	}
	if out.Status != "ok" {
		t.Fatalf("expected ok status, got %s", out.Status)
	}
	if out.Confidence != 100 {
		t.Fatalf("expected full confidence, got %d", out.Confidence)
	}
}

func TestScoreUnsafeImportIsBlocked(t *testing.T) {
	out := Score(Signals{
		IsRealm:        true,
		SourceProvided: true,
		ParseOK:        true,
		UsesUnsafe:     true,
		HasCallerAuth:  true,
		HasEmit:        true,
		Imports:        []string{"unsafe"},
	})

	if out.Score < UnsafeImportFloor {
		t.Fatalf("expected unsafe import floor %d, got %d", UnsafeImportFloor, out.Score)
	}
	if out.Status != "blocked" {
		t.Fatalf("expected blocked status, got %s", out.Status)
	}
	if !hasFlag(out.Flags, "unsafe_import") {
		t.Fatalf("expected unsafe_import flag, got %v", out.Flags)
	}
}

func TestScoreUnverifiedSpendIsBlocked(t *testing.T) {
	out := Score(Signals{
		IsRealm:        true,
		SourceProvided: true,
		ParseOK:        true,
		HasCoinSend:    true,
		HasCallerAuth:  false,
		Imports:        []string{"std"},
	})

	if out.Score < UnverifiedSpendFloor {
		t.Fatalf("expected unverified spend floor %d, got %d", UnverifiedSpendFloor, out.Score)
	}
	if out.Status != "blocked" {
		t.Fatalf("expected blocked status, got %s", out.Status)
	}
}

func TestScorePathOnlyFailsClosed(t *testing.T) {
	out := Score(Signals{IsRealm: true})

	if out.Status != "unknown" {
		t.Fatalf("expected unknown status without source, got %s", out.Status)
	}
	if out.Confidence >= 100 {
		t.Fatalf("expected reduced confidence without source, got %d", out.Confidence)
	}
}

func TestLevelAndStatusBoundaries(t *testing.T) {
	cases := []struct {
		score  uint64
		level  string
		status string
	}{
		{0, "LOW", "ok"},
		{30, "LOW", "ok"},
		{31, "CAUTION", "ok"},
		{50, "MEDIUM", "ok"},
		{70, "MEDIUM", "ok"},
		{71, "HIGH", "blocked"},
		{100, "HIGH", "blocked"},
	}

	for _, tc := range cases {
		if got := Level(tc.score); got != tc.level {
			t.Errorf("Level(%d) = %s, want %s", tc.score, got, tc.level)
		}
		if got := Status(tc.score, true); got != tc.status {
			t.Errorf("Status(%d) = %s, want %s", tc.score, got, tc.status)
		}
	}

	if got := Status(10, false); got != "unknown" {
		t.Errorf("Status(10, false) = %s, want unknown", got)
	}
}

func hasFlag(flags []string, want string) bool {
	for _, f := range flags {
		if f == want {
			return true
		}
	}
	return false
}
