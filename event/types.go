package event

// Event is a recorded scheduler observation, kept in a ring for the ops page.
type Event struct {
	Kind  string
	ID    string
	Note  string
	Stamp string
}

// KindOf returns the kind of an event.
func KindOf(ev Event) string { return ev.Kind }

// HasNote reports whether an event carries a note.
func HasNote(ev Event) bool { return ev.Note != "" }
