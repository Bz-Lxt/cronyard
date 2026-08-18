package compact

// Uniq returns the distinct strings in order of first appearance.
func Uniq(xs []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}

// DedupAdjacent removes runs of identical adjacent strings.
func DedupAdjacent(xs []string) []string {
	if len(xs) == 0 {
		return nil
	}
	out := []string{xs[0]}
	for i := 1; i < len(xs); i++ {
		if xs[i] == xs[i-1] {
			continue
		}
		out = append(out, xs[i])
	}
	return out
}

// Count returns a frequency map.
func Count(xs []string) map[string]int {
	out := map[string]int{}
	for _, x := range xs {
		out[x]++
	}
	return out
}

// Top returns the n most frequent strings, ties broken by first appearance.
func Top(xs []string, n int) []string {
	if n <= 0 {
		return nil
	}
	freq := Count(xs)
	order := Uniq(xs)
	type pair struct {
		k string
		n int
	}
	pairs := make([]pair, 0, len(order))
	for _, k := range order {
		pairs = append(pairs, pair{k, freq[k]})
	}
	// simple selection of top n by frequency, stable on first appearance.
	out := make([]string, 0, n)
	for len(out) < n && len(pairs) > 0 {
		best := 0
		for i := 1; i < len(pairs); i++ {
			if pairs[i].n > pairs[best].n {
				best = i
			}
		}
		out = append(out, pairs[best].k)
		pairs = append(pairs[:best], pairs[best+1:]...)
	}
	return out
}
