package bitset

// Union writes the bit-wise OR of a and b into dst and returns dst.
func Union(dst, a, b *Set) *Set {
	n := a.bits
	if b.bits < n {
		n = b.bits
	}
	*dst = *New(n)
	for i := 0; i < len(dst.w); i++ {
		dst.w[i] = a.w[i] | b.w[i]
	}
	return dst
}

// Intersect writes the bit-wise AND of a and b into dst and returns dst.
func Intersect(dst, a, b *Set) *Set {
	n := a.bits
	if b.bits < n {
		n = b.bits
	}
	*dst = *New(n)
	for i := 0; i < len(dst.w); i++ {
		dst.w[i] = a.w[i] & b.w[i]
	}
	return dst
}

// Subtract writes the bits in a but not b into dst and returns dst.
func Subtract(dst, a, b *Set) *Set {
	*dst = *New(a.bits)
	for i := 0; i < len(dst.w) && i < len(a.w); i++ {
		mask := uint64(0)
		if i < len(b.w) {
			mask = b.w[i]
		}
		dst.w[i] = a.w[i] &^ mask
	}
	return dst
}

// Equal reports whether two sets agree on every bit.
func Equal(a, b *Set) bool {
	if a.bits != b.bits {
		return false
	}
	for i := range a.w {
		if a.w[i] != b.w[i] {
			return false
		}
	}
	return true
}

// FirstSet returns the index of the lowest set bit, or -1 if none.
func FirstSet(s *Set) int {
	for i, word := range s.w {
		if word != 0 {
			for b := 0; b < 64; b++ {
				if word&(1<<uint(b)) != 0 {
					return i*64 + b
				}
			}
		}
	}
	return -1
}
