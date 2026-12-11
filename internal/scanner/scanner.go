package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"veritygate/internal/risk"
)

// ScanResult holds the deterministic static analysis results for a Gno realm or package.
type ScanResult struct {
	PkgPath      string          `json:"pkg_path"`
	ChainID      uint64          `json:"chain_id"`
	Network      string          `json:"network"`
	IsRealm      bool            `json:"is_realm"`
	IsVerified   bool            `json:"is_verified"`
	EvidenceHash string          `json:"evidence_hash"`
	Functions    []string        `json:"functions"`
	Imports      []string        `json:"imports"`
	Checks       map[string]bool `json:"checks"`
	Warnings     []string        `json:"warnings"`
	RiskScore    uint64          `json:"risk_score"`
	RiskLevel    string          `json:"risk_level"`
	Status       string          `json:"status"`
}

// Scanner performs static AST and manifest analysis on Gno source code.
type Scanner struct{}

// NewScanner creates a new Gno AST Scanner.
func NewScanner() *Scanner {
	return &Scanner{}
}

// IsValidGnoTarget reports whether target is a valid Gno realm/package path or Gno bech32 address.
func IsValidGnoTarget(target string) bool {
	t := strings.TrimSpace(target)
	if t == "" {
		return false
	}
	if strings.HasPrefix(t, "gno.land/r/") || strings.HasPrefix(t, "gno.land/p/") {
		return len(t) > len("gno.land/r/")
	}
	if strings.HasPrefix(t, "g1") && len(t) >= 38 {
		return true
	}
	return false
}

// ScanRealm analyzes a Gno realm or package path, optionally using provided Gno source code.
func (s *Scanner) ScanRealm(pkgPath string, source string, chainID uint64) *ScanResult {
	target := strings.TrimSpace(pkgPath)
	result := &ScanResult{
		PkgPath:   target,
		ChainID:   chainID,
		Network:   chainName(chainID),
		IsRealm:   strings.HasPrefix(target, "gno.land/r/"),
		Checks:    make(map[string]bool),
		Warnings:  []string{},
		Functions: []string{},
		Imports:   []string{},
		RiskLevel: "UNKNOWN",
		Status:    "unknown",
	}

	if !IsValidGnoTarget(target) {
		result.Warnings = append(result.Warnings, "Invalid Gno package path or g1 address")
		return result
	}

	canonicalInput := target
	if strings.TrimSpace(source) != "" {
		canonicalInput = target + "\n" + strings.TrimSpace(source)
	}
	sum := sha256.Sum256([]byte(canonicalInput))
	result.EvidenceHash = hex.EncodeToString(sum[:])

	if strings.TrimSpace(source) == "" {
		// Without source code, stay fail-closed/conservative while still scoring path hygiene.
		result.IsVerified = false
		lower := strings.ToLower(target)
		suspicious := strings.Contains(lower, "drain") || strings.Contains(lower, "malicious")

		out := risk.Score(risk.Signals{
			IsRealm:              result.IsRealm,
			SourceProvided:       false,
			SuspiciousIdentifier: suspicious,
		})
		result.RiskScore = out.Score
		result.RiskLevel = out.Level
		result.Status = out.Status
		result.Warnings = append(result.Warnings, out.Reasons...)

		if suspicious {
			result.Warnings = append(result.Warnings, "High-risk subject identifier matched policy heuristic")
		} else {
			result.Warnings = append(result.Warnings, "Source code not supplied; manifest hash computed from package path only")
		}
		return result
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "realm.gno", source, parser.ParseComments)
	if err != nil {
		out := risk.Score(risk.Signals{
			IsRealm:        result.IsRealm,
			SourceProvided: true,
			ParseOK:        false,
		})
		result.RiskScore = out.Score
		result.RiskLevel = out.Level
		result.Status = out.Status
		result.Warnings = append(result.Warnings, fmt.Sprintf("Gno AST parse error: %v", err))
		return result
	}

	result.IsVerified = true
	usesUnsafe := false
	usesAVL := false
	usesStd := false

	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		result.Imports = append(result.Imports, path)
		switch path {
		case "unsafe":
			usesUnsafe = true
			result.Checks["unsafe_import"] = true
		case "std":
			usesStd = true
			result.Checks["uses_std"] = true
		}
		if path == "gno.land/p/nt/avl/v0" || path == "gno.land/p/demo/avl" {
			usesAVL = true
			result.Checks["uses_avl_storage"] = true
		}
	}

	hasCallerAuth := false
	hasCoinSend := false
	hasEmit := false

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if node.Name != nil && ast.IsExported(node.Name.Name) {
				result.Functions = append(result.Functions, node.Name.Name)
			}
		case *ast.SelectorExpr:
			if ident, ok := node.X.(*ast.Ident); ok {
				call := ident.Name + "." + node.Sel.Name
				switch call {
				case "std.PrevRealm", "std.PreviousRealm", "std.AssertOriginCall", "std.OriginCaller":
					hasCallerAuth = true
				case "std.Emit":
					hasEmit = true
				case "banker.SendCoins":
					hasCoinSend = true
				}
			}
		}
		return true
	})

	result.Checks["has_caller_auth"] = hasCallerAuth
	result.Checks["has_event_emit"] = hasEmit
	result.Checks["has_coin_send"] = hasCoinSend

	out := risk.Score(risk.Signals{
		IsRealm:           result.IsRealm,
		SourceProvided:    true,
		ParseOK:           true,
		UsesUnsafe:        usesUnsafe,
		UsesAVL:           usesAVL,
		UsesStd:           usesStd,
		HasCallerAuth:     hasCallerAuth,
		HasCoinSend:       hasCoinSend,
		HasEmit:           hasEmit,
		ExportedFunctions: len(result.Functions),
		Imports:           result.Imports,
	})
	result.RiskScore = out.Score
	result.RiskLevel = out.Level
	result.Status = out.Status
	result.Warnings = append(result.Warnings, out.Reasons...)

	return result
}

func chainName(chainID uint64) string {
	switch chainID {
	case 1:
		return "gnoland-1"
	case 2:
		return "onyx-1"
	default:
		return fmt.Sprintf("chain-%d", chainID)
	}
}
