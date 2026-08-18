package types

// SpecKind enumerates the supported schedule shapes.
const (
	SpecCron  = "cron"
	SpecEvery = "every"
	SpecOnce  = "once"
)

// Job is a registered periodic action. The persisted fields are the ones
// the scheduler consults to decide when to fire next.
type Job struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Expr     string `json:"expr"`
	Command  string `json:"command"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	NextRun  string `json:"next_run"`
	LastRun  string `json:"last_run"`
	Tries    int    `json:"tries"`
	Failures int    `json:"failures"`
	Created  string `json:"created"`
	Updated  string `json:"updated"`
}

// Clone returns a value copy of a job.
func CloneJob(j Job) Job { return j }

// JobSummary is a compact projection for list views.
type JobSummary struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Expr    string `json:"expr"`
	Status  string `json:"status"`
	NextRun string `json:"next_run"`
	Tries   int    `json:"tries"`
}

// Summarize collapses a job into a summary.
func Summarize(j Job) JobSummary {
	return JobSummary{ID: j.ID, Name: j.Name, Expr: j.Expr, Status: j.Status, NextRun: j.NextRun, Tries: j.Tries}
}

// SummarizeAll collapses a slice of jobs into summaries.
func SummarizeAll(jobs []Job) []JobSummary {
	out := make([]JobSummary, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, Summarize(j))
	}
	return out
}

// CollectIDs returns the ids of a slice of jobs in order.
func CollectIDs(jobs []Job) []string {
	out := make([]string, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j.ID)
	}
	return out
}
