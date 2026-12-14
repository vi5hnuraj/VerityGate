package veritygate

import (
	"std"
	"strconv"
	"strings"
	"time"

	"gno.land/p/nt/avl/v0"
	types "gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes"
)

// Audit log entries stored in an AVL tree keyed by zero-padded index.
var auditTree = avl.NewTree()

func formatAuditKey(index uint64) string {
	s := strconv.FormatUint(index, 10)
	if len(s) >= 20 {
		return s
	}
	return strings.Repeat("0", 20-len(s)) + s
}

// AppendAuditEntry appends a new entry to the on-chain audit log.
func AppendAuditEntry(
	subject std.Address,
	verdict uint8,
	evidenceHash types.EvidenceHash,
	observedBlock uint64,
	recorder std.Address,
	description string,
) uint64 {
	index := uint64(auditTree.Size())
	entry := types.AuditEntry{
		Index:         index,
		Subject:       subject,
		Verdict:       verdict,
		EvidenceHash:  evidenceHash,
		ObservedBlock: observedBlock,
		Timestamp:     uint64(time.Now().Unix()),
		Recorder:      recorder,
		Description:   description,
	}

	auditTree.Set(formatAuditKey(index), entry)
	return index
}

// GetAuditEntry returns an audit entry by index, or an empty AuditEntry if missing.
func GetAuditEntry(index uint64) types.AuditEntry {
	val, found := auditTree.Get(formatAuditKey(index))
	if !found {
		return types.AuditEntry{}
	}
	entry, ok := val.(types.AuditEntry)
	if !ok {
		return types.AuditEntry{}
	}
	return entry
}

// AuditCount returns the total number of audit entries recorded.
func AuditCount() uint64 {
	return uint64(auditTree.Size())
}

// Render renders the gnoweb Markdown overview for the VerityGate realm.
func Render(path string) string {
	var sb strings.Builder
	sb.WriteString("# VerityGate Verdict Registry\n\n")
	sb.WriteString("- **Authorized Recorder:** `" + string(registryState.Recorder) + "`\n")
	sb.WriteString("- **Registered Subjects:** " + strconv.Itoa(registryTree.Size()) + "\n")
	sb.WriteString("- **Total Verdict Records:** " + strconv.FormatUint(registryState.TotalRecords, 10) + "\n")
	sb.WriteString("- **Audit Entries:** " + strconv.Itoa(auditTree.Size()) + "\n\n")

	if auditTree.Size() > 0 {
		sb.WriteString("## Recent Audit Entries\n\n")
		auditTree.Iterate("", "", func(key string, val interface{}) bool {
			entry, ok := val.(types.AuditEntry)
			if !ok {
				return false
			}
			sb.WriteString("### Entry #" + strconv.FormatUint(entry.Index, 10) + "\n")
			sb.WriteString("- Subject: `" + string(entry.Subject) + "`\n")
			sb.WriteString("- Verdict: " + strconv.FormatUint(uint64(entry.Verdict), 10) + "\n")
			sb.WriteString("- Observed Block: " + strconv.FormatUint(entry.ObservedBlock, 10) + "\n")
			sb.WriteString("- Timestamp: " + strconv.FormatUint(entry.Timestamp, 10) + "\n")
			if entry.Description != "" {
				sb.WriteString("- Description: " + entry.Description + "\n")
			}
			sb.WriteString("\n")
			return false
		})
	}

	return sb.String()
}
