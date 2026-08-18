package seqset

// Set is an ordered set of uint64 sequence numbers. The engine uses it as
// an in-memory index of the windows a job has already fired so that a tick
// that races ahead of a committed run record can be detected cheaply.
type Set struct {
	seqs []uint64
}

// New returns an empty set.
func New() *Set { return &Set{} }

// Add inserts seq, keeping the slice sorted and deduplicated. It reports
// whether seq was new.
func (s *Set) Add(seq uint64) bool {
	if len(s.seqs) == 0 || seq > s.seqs[len(s.seqs)-1] {
		s.seqs = append(s.seqs, seq)
		return true
	}
	i := search(s.seqs, seq)
	if i < len(s.seqs) && s.seqs[i] == seq {
		return false
	}
	s.seqs = append(s.seqs, 0)
	copy(s.seqs[i+1:], s.seqs[i:])
	s.seqs[i] = seq
	return true
}

// Has reports whether seq is present.
func (s *Set) Has(seq uint64) bool {
	i := search(s.seqs, seq)
	return i < len(s.seqs) && s.seqs[i] == seq
}

// Len reports the size.
func (s *Set) Len() int { return len(s.seqs) }

// All returns a copy of the sequence numbers in order.
func (s *Set) All() []uint64 {
	out := make([]uint64, len(s.seqs))
	copy(out, s.seqs)
	return out
}

// Last returns the largest sequence number, or 0 when empty.
func (s *Set) Last() uint64 {
	if len(s.seqs) == 0 {
		return 0
	}
	return s.seqs[len(s.seqs)-1]
}

// First returns the smallest sequence number, or 0 when empty.
func (s *Set) First() uint64 {
	if len(s.seqs) == 0 {
		return 0
	}
	return s.seqs[0]
}

func search(xs []uint64, v uint64) int {
	lo, hi := 0, len(xs)
	for lo < hi {
		mid := (lo + hi) / 2
		if xs[mid] < v {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
