package risk

// Signals are the normalized, source-derived facts the risk engine scores.
// They are deliberately plain data so the engine stays deterministic and
// independent of the AST parser.
type Signals struct {
	// Identity and provenance.
	IsRealm        bool
	SourceProvided bool
	ParseOK        bool

	// Structural findings.
	UsesUnsafe bool
	UsesAVL    bool
	UsesStd    bool

	// Authorization and effects.
	HasCallerAuth bool
	HasCoinSend   bool
	HasEmit       bool

	// Identifier policy heuristic (for path-only scans).
	SuspiciousIdentifier bool

	// Surface area.
	ExportedFunctions int
	Imports           []string
}

// Output is the deterministic result of scoring a set of signals.
type Output struct {
	Score      uint64            `json:"score"`
	Level      string            `json:"level"`
	Status     string            `json:"status"`
	Categories map[string]uint64 `json:"categories"`
	Flags      []string          `json:"flags"`
	Reasons    []string          `json:"reasons"`
	Confidence uint64            `json:"confidence"`
}
