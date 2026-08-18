package textutil

import "strings"

// SplitFields splits s on commas and trims each piece, dropping blanks.
func SplitFields(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinFields joins fields with a comma and a single space.
func JoinFields(parts []string) string {
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	return strings.Join(cleaned, ", ")
}

// EqualsFold reports whether two strings are equal after trimming.
func EqualsFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// ContainsFold reports whether s contains needle, case-insensitively.
func ContainsFold(s, needle string) bool {
	return needle == "" || strings.Contains(strings.ToLower(s), strings.ToLower(needle))
}
