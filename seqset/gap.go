package seqset

// Gaps returns the sequence numbers that are missing within [first, last].
// It walks the sorted set and reports every integer not present.
func Gaps(s *Set) []uint64 {
	if s.Len() == 0 {
		return nil
	}
	first, last := s.First(), s.Last()
	if last < first {
		return nil
	}
	out := make([]uint64, 0)
	cursor := first
	for _, v := range s.All() {
		for cursor < v {
			out = append(out, cursor)
			cursor++
		}
		cursor = v + 1
	}
	for cursor <= last {
		out = append(out, cursor)
		cursor++
	}
	return out
}

// Merge folds another set into s, returning the count of newly added
// sequence numbers.
func Merge(dst, src *Set) int {
	added := 0
	for _, v := range src.All() {
		if dst.Add(v) {
			added++
		}
	}
	return added
}

// Intersect returns the sequence numbers common to both sets.
func Intersect(a, b *Set) []uint64 {
	out := make([]uint64, 0)
	j := 0
	av := a.All()
	bv := b.All()
	for i := 0; i < len(av); i++ {
		for j < len(bv) && bv[j] < av[i] {
			j++
		}
		if j < len(bv) && bv[j] == av[i] {
			out = append(out, av[i])
		}
	}
	return out
}
