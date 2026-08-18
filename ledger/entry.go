package ledger

// Entry is one link in the run account chain: it ties a window's run id to
// the previous run so the history is tamper-evident.
type Entry struct {
	RunID  string `json:"run_id"`
	JobID  string `json:"job_id"`
	Window string `json:"window"`
	Prev   string `json:"prev"`
	Hash   string `json:"hash"`
}

// Clone returns a value copy of an entry.
func CloneEntry(e Entry) Entry { return e }
