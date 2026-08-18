package idgen

import "github.com/Bz-Lxt/cronyard/digest"

// IsHexish reports whether a string is made entirely of hex characters.
func IsHexish(s string) bool { return digest.IsHexish(s) }

// Normalize lower-cases and strips non-hex characters from an id.
func Normalize(s string) string { return digest.NormalizeID(s) }
