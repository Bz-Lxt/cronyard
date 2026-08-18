package event

// FilterKind returns the subset of events matching a kind.
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// FilterID returns the subset of events about a particular id.
func FilterID(evs []Event, id string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.ID == id {
			out = append(out, ev)
		}
	}
	return out
}

// IDs extracts the ids of a slice of events, preserving order.
func IDs(evs []Event) []string {
	out := make([]string, 0, len(evs))
	for _, ev := range evs {
		out = append(out, ev.ID)
	}
	return out
}

// CountByKind tallies events grouped by kind.
func CountByKind(evs []Event) map[string]int {
	out := map[string]int{}
	for _, ev := range evs {
		out[ev.Kind]++
	}
	return out
}
