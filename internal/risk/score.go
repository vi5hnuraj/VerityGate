package risk

import "math"

// Score computes the deterministic 0-100 risk score for a set of signals.
// The composite is a weighted mean of four categories, followed by hard
// floors for findings that are disqualifying on their own.
func Score(s Signals) Output {
	flags := make([]string, 0, 4)
	reasons := make([]string, 0, 4)

	structural := structuralScore(s, &flags, &reasons)
	authorization := authorizationScore(s, &flags, &reasons)
	events := eventsScore(s, &flags, &reasons)
	hygiene := hygieneScore(s, &flags, &reasons)

	composite := float64(structural)*WeightStructural +
		float64(authorization)*WeightAuthorization +
		float64(events)*WeightEvents +
		float64(hygiene)*WeightHygiene

	score := Clamp(uint64(math.Round(composite)))
	score = applyFloors(score, s, &reasons)

	verified := s.SourceProvided && s.ParseOK

	return Output{
		Score:  score,
		Level:  Level(score),
		Status: Status(score, verified),
		Categories: map[string]uint64{
			"structural":    structural,
			"authorization": authorization,
			"events":        events,
			"hygiene":       hygiene,
		},
		Flags:      flags,
		Reasons:    reasons,
		Confidence: confidence(s),
	}
}

func structuralScore(s Signals, flags, reasons *[]string) uint64 {
	score := uint64(10)

	switch {
	case !s.SourceProvided:
		score += 15
		*reasons = append(*reasons, "source not supplied; structural checks are limited")
	case !s.ParseOK:
		score += 25
		*flags = append(*flags, "parse_failure")
		*reasons = append(*reasons, "realm source could not be parsed")
	}

	if s.UsesUnsafe {
		score += 60
		*flags = append(*flags, "unsafe_import")
		*reasons = append(*reasons, "restricted import: unsafe")
	}
	if s.SourceProvided && s.ParseOK && !s.UsesStd {
		score += 10
		*reasons = append(*reasons, "realm does not import std")
	}

	return Clamp(score)
}

func authorizationScore(s Signals, flags, reasons *[]string) uint64 {
	if s.HasCallerAuth {
		return 0
	}

	score := uint64(20)
	if s.IsRealm {
		score = 35
		*reasons = append(*reasons, "realm has no caller authorization check")
	}
	if s.HasCoinSend {
		score = 75
		*flags = append(*flags, "unauthorized_coin_send")
		*reasons = append(*reasons, "coin transfer without caller authorization")
	}
	return Clamp(score)
}

func eventsScore(s Signals, flags, reasons *[]string) uint64 {
	if !s.IsRealm {
		return 0
	}
	if !s.HasEmit {
		*flags = append(*flags, "missing_events")
		*reasons = append(*reasons, "realm does not emit std.Emit audit events")
		return 45
	}
	return 0
}

func hygieneScore(s Signals, flags, reasons *[]string) uint64 {
	var score uint64

	if s.SourceProvided && s.ExportedFunctions == 0 {
		score += 45
		*flags = append(*flags, "no_exported_functions")
		*reasons = append(*reasons, "no exported functions found in source")
	}
	if s.IsRealm && !s.UsesAVL {
		score += 20
		*reasons = append(*reasons, "realm does not use AVL persistent storage")
	}
	if s.SourceProvided && len(s.Imports) == 0 {
		score += 15
		*reasons = append(*reasons, "no imports declared")
	}

	return Clamp(score)
}

func applyFloors(score uint64, s Signals, reasons *[]string) uint64 {
	if s.SourceProvided && !s.ParseOK && score < ParseFailureFloor {
		score = ParseFailureFloor
	}
	if s.UsesUnsafe && score < UnsafeImportFloor {
		score = UnsafeImportFloor
	}
	if s.SuspiciousIdentifier && score < SuspiciousIdentifierFloor {
		score = SuspiciousIdentifierFloor
		*reasons = append(*reasons, "hard floor: suspicious subject identifier")
	}
	if s.HasCoinSend && !s.HasCallerAuth && score < UnverifiedSpendFloor {
		score = UnverifiedSpendFloor
		*reasons = append(*reasons, "hard floor: unverified spend path")
	}
	return Clamp(score)
}

func confidence(s Signals) uint64 {
	switch {
	case s.SourceProvided && s.ParseOK:
		return 100
	case s.SourceProvided && !s.ParseOK:
		return 30
	default:
		return 40
	}
}
