package textutil

import (
	"strings"
	"unicode/utf8"
)

// Clip trims a string to at most n runes.
func Clip(s string, n int) string {
	if n <= 0 {
		return ""
	}
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	out := make([]rune, 0, n)
	for _, r := range s {
		if len(out) == n {
			break
		}
		out = append(out, r)
	}
	return string(out)
}

// NonEmpty reports whether a string has at least one non-space rune.
func NonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// LowerFold trims and lower-cases a string.
func LowerFold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Squash collapses runs of whitespace into single spaces.
func Squash(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Head returns the first n runes of a string.
func Head(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]rune, 0, n)
	for _, r := range s {
		if len(out) == n {
			break
		}
		out = append(out, r)
	}
	return string(out)
}
