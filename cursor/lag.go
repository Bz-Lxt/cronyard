package cursor

import "github.com/Bz-Lxt/cronyard/types"

// Lag reports how many runs are still unvisited.
func Lag(c *Cursor) int {
	if c == nil {
		return 0
	}
	return c.Total() - c.Offset()
}

// Group buckets runs by job id in the order they appear.
func Group(runs []types.Run) map[string][]types.Run {
	out := make(map[string][]types.Run, len(runs))
	for _, r := range runs {
		out[r.JobID] = append(out[r.JobID], r)
	}
	return out
}

// Failures returns only the runs with a failed status.
func Failures(runs []types.Run) []types.Run {
	out := make([]types.Run, 0, len(runs))
	for _, r := range runs {
		if r.Status == types.RunFailed {
			out = append(out, r)
		}
	}
	return out
}

// Windows collects the distinct window stamps touched by a slice of runs.
func Windows(runs []types.Run) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(runs))
	for _, r := range runs {
		if _, ok := seen[r.Window]; ok {
			continue
		}
		seen[r.Window] = struct{}{}
		out = append(out, r.Window)
	}
	return out
}
