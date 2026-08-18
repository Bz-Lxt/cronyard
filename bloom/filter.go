package bloom

// Filter is a classic bloom filter over a fixed bit array and k hashes.
type Filter struct {
	bits []byte
	k    int
}

// New returns a filter with m bits and k hash functions.
func New(m, k int) *Filter {
	if m <= 0 {
		m = 1024
	}
	if k <= 0 {
		k = 3
	}
	return &Filter{bits: make([]byte, m), k: k}
}

// Add inserts a key.
func (f *Filter) Add(key []byte) {
	for i := 0; i < f.k; i++ {
		idx := f.hash(key, i) % len(f.bits)
		f.bits[idx] = 1
	}
}

// MayContain reports whether a key might have been added. False positives
// are possible; false negatives are not.
func (f *Filter) MayContain(key []byte) bool {
	for i := 0; i < f.k; i++ {
		idx := f.hash(key, i) % len(f.bits)
		if f.bits[idx] == 0 {
			return false
		}
	}
	return true
}

// Bytes returns the raw bit array.
func (f *Filter) Bytes() []byte { return f.bits }

// K returns the number of hash functions.
func (f *Filter) K() int { return f.k }

// FillRatio reports the fraction of bits currently set.
func (f *Filter) FillRatio() float64 {
	if len(f.bits) == 0 {
		return 0
	}
	n := 0
	for _, b := range f.bits {
		if b != 0 {
			n++
		}
	}
	return float64(n) / float64(len(f.bits))
}

func (f *Filter) hash(key []byte, seed int) int {
	h := uint32(2166136261) ^ uint32(seed)
	for _, b := range key {
		h ^= uint32(b)
		h *= 16777619
	}
	return int(h)
}
