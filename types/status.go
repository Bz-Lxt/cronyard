package types

const (
	StatusActive = "active"
	StatusPaused = "paused"

	RunOK      = "ok"
	RunFailed  = "failed"
	RunRunning = "running"
)

// KnownStatus reports whether a string is a recognized job status.
func KnownStatus(s string) bool {
	switch s {
	case StatusActive, StatusPaused:
		return true
	default:
		return false
	}
}

// KnownRunStatus reports whether a string is a recognized run outcome.
func KnownRunStatus(s string) bool {
	switch s {
	case RunOK, RunFailed, RunRunning:
		return true
	default:
		return false
	}
}

// Terminal reports whether a run status is a final state.
func Terminal(s string) bool {
	return s == RunOK || s == RunFailed
}
