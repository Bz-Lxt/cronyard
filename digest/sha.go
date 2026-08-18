package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum returns the hex digest of a byte slice.
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString is the string convenience form of Sum.
func SumString(s string) string { return Sum([]byte(s)) }

// CRC32 computes a CRC32 over a byte slice using the standard polynomial.
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}

// Mix64 folds several byte slices into a 64-bit digest.
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}
