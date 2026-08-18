package codec

// Delta encodes a slice of integers as the running differences between
// consecutive values, which compresses well when ids grow monotonically.
func Delta(xs []uint64) []uint64 {
	if len(xs) == 0 {
		return nil
	}
	out := make([]uint64, len(xs))
	out[0] = xs[0]
	for i := 1; i < len(xs); i++ {
		out[i] = xs[i] - xs[i-1]
	}
	return out
}

// Undelta reverses Delta.
func Undelta(deltas []uint64) []uint64 {
	if len(deltas) == 0 {
		return nil
	}
	out := make([]uint64, len(deltas))
	out[0] = deltas[0]
	acc := deltas[0]
	for i := 1; i < len(deltas); i++ {
		acc += deltas[i]
		out[i] = acc
	}
	return out
}

// DeltaEncodeFrame turns a sequence of ids into a varint stream of deltas.
func DeltaEncodeFrame(xs []uint64) []byte {
	deltas := Delta(xs)
	out := make([]byte, 0, len(deltas)*2)
	for _, d := range deltas {
		buf := make([]byte, UvarintSize(d))
		n := PutUvarint(buf, d)
		out = append(out, buf[:n]...)
	}
	return out
}

// DeltaDecodeFrame reverses DeltaEncodeFrame.
func DeltaDecodeFrame(raw []byte) []uint64 {
	var deltas []uint64
	for len(raw) > 0 {
		v, n := Uvarint(raw)
		if n <= 0 {
			break
		}
		deltas = append(deltas, v)
		raw = raw[n:]
	}
	return Undelta(deltas)
}
