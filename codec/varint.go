package codec

// PutUvarint encodes an unsigned integer into buf and returns the number of
// bytes written. It mirrors encoding/binary so the WAL codec does not
// import the stdlib shape, which keeps the package self-contained.
func PutUvarint(buf []byte, x uint64) int {
	i := 0
	for x >= 0x80 {
		if i >= len(buf) {
			return i
		}
		buf[i] = byte(x) | 0x80
		x >>= 7
		i++
	}
	if i < len(buf) {
		buf[i] = byte(x)
		i++
	}
	return i
}

// Uvarint decodes a uvarint from buf, returning the value and the number of
// bytes consumed.
func Uvarint(buf []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, b := range buf {
		if b < 0x80 {
			if i > 9 || (i == 9 && b > 1) {
				return 0, -(i + 1)
			}
			return x | uint64(b)<<s, i + 1
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return 0, 0
}

// UvarintSize reports how many bytes a value needs.
func UvarintSize(x uint64) int {
	n := 1
	for x >= 0x80 {
		x >>= 7
		n++
	}
	return n
}

// PutVarint encodes a signed integer as a zig-zagged uvarint.
func PutVarint(buf []byte, x int64) int {
	ux := uint64(x) << 1
	if x < 0 {
		ux = ^uint64(x)<<1 | 1
	}
	return PutUvarint(buf, ux)
}

// Varint decodes a zig-zagged varint.
func Varint(buf []byte) (int64, int) {
	ux, n := Uvarint(buf)
	if n <= 0 {
		return 0, n
	}
	x := int64(ux >> 1)
	if ux&1 == 1 {
		x = ^(x)
	}
	return x, n
}
