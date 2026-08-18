package catalog

// Kind is a string tag identifying a resource family.
type Kind string

const (
	KindJob     Kind = "job"
	KindRun     Kind = "run"
	KindEvent   Kind = "event"
	KindSpec    Kind = "spec"
	KindSummary Kind = "summary"
)

// Known reports whether a kind is recognized.
func Known(k Kind) bool {
	switch k {
	case KindJob, KindRun, KindEvent, KindSpec, KindSummary:
		return true
	default:
		return false
	}
}

// Plural returns the human plural form of a kind.
func Plural(k Kind) string {
	switch k {
	case KindJob:
		return "jobs"
	case KindRun:
		return "runs"
	case KindEvent:
		return "events"
	case KindSpec:
		return "specs"
	case KindSummary:
		return "summaries"
	default:
		return string(k)
	}
}

// ParseKind maps a raw string to a Kind, returning ok=false when unknown.
func ParseKind(s string) (Kind, bool) {
	k := Kind(s)
	return k, Known(k)
}
