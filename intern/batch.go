package intern

// Batch interns a slice of strings in one shot, returning the interned
// copies in order.
func Batch(t *Table, xs []string) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = t.Intern(x)
	}
	return out
}

// Dedup uses interning to collapse a slice to its distinct values.
func Dedup(t *Table, xs []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		v := t.Intern(x)
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// Stats reports how many strings were interned and how many bytes the
// table deduplicates, given the input.
func Stats(t *Table, xs []string) (interned, saved int) {
	seen := map[string]int{}
	for _, x := range xs {
		seen[x]++
	}
	for _, n := range seen {
		if n > 1 {
			interned++
			saved += n - 1
		}
	}
	return
}
