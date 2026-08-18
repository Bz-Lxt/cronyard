package catalog

import "strings"

// Describe renders a kind into a human label, capitalizing it.
func Describe(k Kind) string {
	if !Known(k) {
		return "Unknown"
	}
	s := string(k)
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Icon returns a short glyph-like tag for a kind, for the ops page.
func Icon(k Kind) string {
	switch k {
	case KindJob:
		return "J"
	case KindRun:
		return "R"
	case KindEvent:
		return "E"
	case KindSpec:
		return "S"
	case KindSummary:
		return "U"
	default:
		return "?"
	}
}

// Tag returns a stable "kind:id" tag.
func Tag(k Kind, id string) string {
	return string(k) + ":" + id
}

// SplitTag reverses Tag.
func SplitTag(tag string) (Kind, string, bool) {
	idx := strings.Index(tag, ":")
	if idx <= 0 {
		return "", "", false
	}
	k, ok := ParseKind(tag[:idx])
	if !ok {
		return "", "", false
	}
	return k, tag[idx+1:], true
}

// All returns every recognized kind in a fixed order.
func All() []Kind {
	return []Kind{KindJob, KindRun, KindEvent, KindSpec, KindSummary}
}
