package bitset

// Set is a fixed-width bitset over a backing slice of uint64 words.
type Set struct {
	bits int
	w    []uint64
}

// New returns a set that can address bits positions [0, bits).
func New(bits int) *Set {
	if bits < 0 {
		bits = 0
	}
	words := (bits + 63) / 64
	return &Set{bits: bits, w: make([]uint64, words)}
}

// Set assigns bit v to on.
func (s *Set) Set(v int, on bool) {
	if v < 0 || v >= s.bits {
		return
	}
	mask := uint64(1) << uint(v%64)
	if on {
		s.w[v/64] |= mask
	} else {
		s.w[v/64] &^= mask
	}
}

// Get reports whether bit v is on.
func (s *Set) Get(v int) bool {
	if v < 0 || v >= s.bits {
		return false
	}
	return s.w[v/64]&(1<<uint(v%64)) != 0
}

// Bits reports the capacity of the set.
func (s *Set) Bits() int { return s.bits }

// Count returns the population count.
func (s *Set) Count() int {
	n := 0
	for _, word := range s.w {
		n += popcount(word)
	}
	return n
}

// All sets every bit.
func (s *Set) All() {
	for i := range s.w {
		s.w[i] = ^uint64(0)
	}
	if s.bits%64 != 0 {
		s.w[len(s.w)-1] &= (uint64(1) << uint(s.bits%64)) - 1
	}
}

// None clears every bit.
func (s *Set) None() {
	for i := range s.w {
		s.w[i] = 0
	}
}

func popcount(x uint64) int {
	x = x - ((x >> 1) & 0x5555555555555555)
	x = (x & 0x3333333333333333) + ((x >> 2) & 0x3333333333333333)
	x = (x + (x >> 4)) & 0x0f0f0f0f0f0f0f0f
	return int((x * 0x0101010101010101) >> 56)
}
