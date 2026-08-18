package digest

// SumAll hashes each byte slice and returns the digests in order.
func SumAll(parts [][]byte) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, Sum(p))
	}
	return out
}

// Unique preserves the first occurrence of each digest and drops the rest.
func Unique(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// IndexOf returns the first position of a digest, or -1 if absent.
func IndexOf(ids []string, id string) int {
	for i, v := range ids {
		if v == id {
			return i
		}
	}
	return -1
}
