package types

// Health is a structured liveness payload for /health.
type Health struct {
	Status  string `json:"status"`
	Jobs    int    `json:"jobs"`
	Active  int    `json:"active"`
	Pending int    `json:"pending"`
	NextRun string `json:"next_run,omitempty"`
}

// OK reports whether a health status is the green sentinel.
func (h Health) OK() bool { return h.Status == "ok" }

// MergeHealth folds two health payloads into one, keeping the denser fields.
func MergeHealth(a, b Health) Health {
	out := a
	if b.Jobs > out.Jobs {
		out.Jobs = b.Jobs
	}
	if b.Active > out.Active {
		out.Active = b.Active
	}
	out.Pending += b.Pending
	if out.NextRun == "" {
		out.NextRun = b.NextRun
	}
	return out
}
