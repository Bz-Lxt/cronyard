package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode renders bytes as lower-case hex.
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode parses a hex string back to bytes.
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short truncates a string to its first n runes-ish bytes.
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold compares two digests after trimming surrounding whitespace.
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
