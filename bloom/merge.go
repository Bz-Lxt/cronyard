package bloom

// Merge folds the bits of src into dst, in place.
func Merge(dst, src *Filter) {
	if len(dst.bits) != len(src.bits) {
		return
	}
	for i, b := range src.bits {
		if b != 0 {
			dst.bits[i] = 1
		}
	}
}

// Clone returns a value copy of a filter.
func Clone(f *Filter) *Filter {
	out := &Filter{bits: make([]byte, len(f.bits)), k: f.k}
	copy(out.bits, f.bits)
	return out
}

// Reset zeroes every bit.
func Reset(f *Filter) {
	for i := range f.bits {
		f.bits[i] = 0
	}
}

// ApproxCount estimates the number of distinct keys added, using the
// standard formula. It is an estimate, not a count of Add calls.
func ApproxCount(f *Filter) int {
	m := float64(len(f.bits))
	if m == 0 {
		return 0
	}
	setBits := 0
	for _, b := range f.bits {
		if b != 0 {
			setBits++
		}
	}
	if setBits == 0 {
		return 0
	}
	x := 1 - float64(setBits)/m
	if x <= 0 {
		return 0
	}
	return int(-m / float64(f.k) * log(x))
}

func log(x float64) float64 {
	// ln via Newton-ish series; good enough for an estimate on (0,1].
	if x >= 1 {
		return 0
	}
	y := 1 - x
	acc := 0.0
	term := y
	for i := 1; i < 40; i++ {
		acc += term / float64(i)
		term *= y
	}
	return acc
}
