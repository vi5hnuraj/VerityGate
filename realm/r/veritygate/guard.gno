package veritygate

import (
	"std"
	"strconv"
	"time"

	types "gno.land/p/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritytypes"
)

var guardRegistry std.Address

// InitGuard configures the associated registry address for the guard.
func InitGuard(registryAddress std.Address) {
	if registryAddress == "" {
		panic("veritygate: zero registry address")
	}
	guardRegistry = registryAddress
}

// CheckSubject checks whether a subject meets verdict and freshness policy.
// maxAge is the maximum publication age in seconds; zero skips age expiry.
// Returns (allowed, reason) using types.Reason* codes.
func CheckSubject(subject std.Address, maxAge uint64) (bool, uint8) {
	if subject == "" || !HasRecord(subject) {
		return false, types.ReasonNoRecord
	}

	latest := LatestRecord(subject)
	now := uint64(time.Now().Unix())

	if latest.Timestamp > now {
		return false, types.ReasonFutureTimestamp
	}

	age := now - latest.Timestamp
	if maxAge > 0 && age > maxAge {
		return false, types.ReasonExpired
	}

	switch latest.Verdict {
	case types.VerdictLow, types.VerdictMedium:
		return true, types.ReasonAllowed
	case types.VerdictUnknown:
		return true, types.ReasonUnknown
	case types.VerdictHigh:
		return false, types.ReasonHigh
	case types.VerdictHoneypot:
		return false, types.ReasonHoneypot
	default:
		return false, types.ReasonHoneypot
	}
}

// RequireAllowed enforces that the subject passes CheckSubject, panicking otherwise.
func RequireAllowed(subject std.Address, maxAge uint64) {
	allowed, reason := CheckSubject(subject, maxAge)
	if !allowed {
		panic("veritygate: subject not allowed, reason=" + strconv.FormatUint(uint64(reason), 10))
	}
}

// Enforce is the 1-line cross-realm guard entrypoint.
func Enforce(subject std.Address, maxAge uint64) bool {
	RequireAllowed(subject, maxAge)
	return true
}

// GuardedSend checks whether a transfer to subject is allowed under maxAge policy.
func GuardedSend(subject std.Address, amount uint64, maxAge uint64) bool {
	if amount == 0 {
		return false
	}
	allowed, _ := CheckSubject(subject, maxAge)
	if !allowed {
		return false
	}

	caller := std.PrevRealm().Address()
	std.Emit(
		"GuardedTransfer",
		"subject", string(subject),
		"caller", string(caller),
		"amount", strconv.FormatUint(amount, 10),
		"maxAge", strconv.FormatUint(maxAge, 10),
	)
	return true
}
