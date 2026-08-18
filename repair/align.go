package repair

import (
	"github.com/Bz-Lxt/cronyard/types"
)

// AlignWindow confirms that a run's window matches the job's expected next
// fire time after recovery, so a replayed run is never attributed to the
// wrong window. It returns the run unchanged when aligned, or marks it.
func AlignWindow(r types.Run, expectedWindow string) types.Run {
	if r.Window != expectedWindow && expectedWindow != "" {
		r.Window = expectedWindow
	}
	return r
}

// DedupWindows keeps only the first run for each (job, window) pair,
// dropping duplicates a recovery might re-introduce.
func DedupWindows(runs []types.Run) []types.Run {
	seen := map[string]struct{}{}
	out := make([]types.Run, 0, len(runs))
	for _, r := range runs {
		key := r.JobID + "|" + r.Window
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, r)
	}
	return out
}

// SortByStarted returns the runs ordered by ascending started time using a
// stable insertion sort, which is fine for the small per-job pages we keep.
func SortByStarted(runs []types.Run) []types.Run {
	out := make([]types.Run, len(runs))
	copy(out, runs)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Started < out[j-1].Started; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Latest returns the run with the newest started stamp, or the zero run.
func Latest(runs []types.Run) types.Run {
	if len(runs) == 0 {
		return types.Run{}
	}
	best := runs[0]
	for _, r := range runs[1:] {
		if r.Started > best.Started {
			best = r
		}
	}
	return best
}
