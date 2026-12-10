package rpc

import "strings"

const (
	// GnoAddressPrefix is the bech32 human-readable prefix for Gno accounts.
	GnoAddressPrefix = "g1"
	// GnoAddressLength is the length of a canonical Gno address (g1 + 38 chars).
	GnoAddressLength = 40
	// bech32Charset is the data-part alphabet of bech32.
	bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
)

// IsValidGnoAddress reports whether addr is a well-formed Gno bech32 address.
func IsValidGnoAddress(addr string) bool {
	if len(addr) != GnoAddressLength || !strings.HasPrefix(addr, GnoAddressPrefix) {
		return false
	}
	for _, r := range addr[len(GnoAddressPrefix):] {
		if !strings.ContainsRune(bech32Charset, r) {
			return false
		}
	}
	return true
}
