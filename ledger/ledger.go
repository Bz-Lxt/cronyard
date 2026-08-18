package ledger

import (
	"github.com/Bz-Lxt/cronyard/digest"
)

// Ledger is an append-only hash chain of run entries. It is a tamper-evident
// audit trail kept alongside the runs table.
type Ledger struct {
	head string
	ents []Entry
}

// New returns an empty ledger.
func New() *Ledger { return &Ledger{} }

// Append links a new run to the current head and advances the chain.
func (l *Ledger) Append(e Entry) Entry {
	e.Prev = l.head
	e.Hash = digest.Chain(l.head, e.RunID+"|"+e.Window)
	l.head = e.Hash
	l.ents = append(l.ents, e)
	return e
}

// Head returns the current chain head.
func (l *Ledger) Head() string { return l.head }

// Len reports how many entries are chained.
func (l *Ledger) Len() int { return len(l.ents) }

// Entries returns a copy of the chain.
func (l *Ledger) Entries() []Entry {
	out := make([]Entry, len(l.ents))
	copy(out, l.ents)
	return out
}

// Verify replays the chain and reports whether every link is consistent.
func (l *Ledger) Verify() bool {
	prev := ""
	for _, e := range l.ents {
		if e.Prev != prev {
			return false
		}
		want := digest.Chain(prev, e.RunID+"|"+e.Window)
		if e.Hash != want {
			return false
		}
		prev = e.Hash
	}
	return l.head == prev
}

// For returns the entries belonging to a job id.
func (l *Ledger) For(jobID string) []Entry {
	out := make([]Entry, 0)
	for _, e := range l.ents {
		if e.JobID == jobID {
			out = append(out, e)
		}
	}
	return out
}
