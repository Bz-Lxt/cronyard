package types

// Run is the audit record of a single firing of a job for one window.
type Run struct {
	ID       string `json:"id"`
	JobID    string `json:"job_id"`
	Window   string `json:"window"`
	Started  string `json:"started"`
	Finished string `json:"finished"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	Seq      uint64 `json:"seq"`
}

// CloneRun returns a value copy of a run.
func CloneRun(r Run) Run { return r }

// RunSummary is the compact projection used by the error view.
type RunSummary struct {
	ID      string `json:"id"`
	JobID   string `json:"job_id"`
	Window  string `json:"window"`
	Status  string `json:"status"`
	Started string `json:"started"`
}

// SummarizeRun collapses a run into a summary.
func SummarizeRun(r Run) RunSummary {
	return RunSummary{ID: r.ID, JobID: r.JobID, Window: r.Window, Status: r.Status, Started: r.Started}
}

// FailedRuns filters a slice of runs down to the failed ones.
func FailedRuns(runs []Run) []Run {
	out := make([]Run, 0, len(runs))
	for _, r := range runs {
		if r.Status == RunFailed {
			out = append(out, r)
		}
	}
	return out
}

// RunsByJob buckets runs by their owning job id.
func RunsByJob(runs []Run) map[string][]Run {
	out := make(map[string][]Run, len(runs))
	for _, r := range runs {
		out[r.JobID] = append(out[r.JobID], r)
	}
	return out
}
