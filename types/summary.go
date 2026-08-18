package types

// Summary is a top-level projection of scheduler health for the ops page.
type Summary struct {
	Jobs    int    `json:"jobs"`
	Active  int    `json:"active"`
	Paused  int    `json:"paused"`
	Runs    int64  `json:"runs"`
	Fired   int64  `json:"fired"`
	Failed  int64  `json:"failed"`
	NextRun string `json:"next_run,omitempty"`
}

// Merge combines two summaries element-wise.
func Merge(a, b Summary) Summary {
	out := Summary{
		Jobs:   a.Jobs + b.Jobs,
		Active: a.Active + b.Active,
		Paused: a.Paused + b.Paused,
		Runs:   a.Runs + b.Runs,
		Fired:  a.Fired + b.Fired,
		Failed: a.Failed + b.Failed,
	}
	if a.NextRun != "" {
		out.NextRun = a.NextRun
	} else {
		out.NextRun = b.NextRun
	}
	return out
}
