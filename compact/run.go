package compact

// Run folds a slice of byte slices into a deduplicated set, preserving the
// first occurrence order. The scheduler uses it to compact the WAL when it
// snapshots: it collapses repeated "add" records for the same job.
func Run(frames [][]byte) [][]byte {
	seen := map[string]struct{}{}
	out := make([][]byte, 0, len(frames))
	for _, f := range frames {
		key := string(f)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, f)
	}
	return out
}

// Coalesce merges adjacent equal frames into one, reporting the saved count.
func Coalesce(frames [][]byte) ([][]byte, int) {
	if len(frames) == 0 {
		return nil, 0
	}
	out := make([][]byte, 0, len(frames))
	saved := 0
	prev := frames[0]
	out = append(out, prev)
	for i := 1; i < len(frames); i++ {
		if equal(prev, frames[i]) {
			saved++
			continue
		}
		out = append(out, frames[i])
		prev = frames[i]
	}
	return out, saved
}

func equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
