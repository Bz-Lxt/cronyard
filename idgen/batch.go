package idgen

// Many mints n ids in one shot for callers that batch-create resources.
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// Distinct reports whether every id in the slice is unique.
func Distinct(ids []string) bool {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}
