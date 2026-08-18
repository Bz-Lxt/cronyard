package codec

import "errors"

// Framing splits a byte stream into length-prefixed frames, which the
// segment writer uses to pack many small records into one segment file.
type Framing struct {
	buf []byte
}

// New returns an empty framer.
func New() *Framing { return &Framing{} }

// AppendFrame adds a record as length + body.
func (f *Framing) AppendFrame(body []byte) {
	varint := make([]byte, UvarintSize(uint64(len(body))))
	n := PutUvarint(varint, uint64(len(body)))
	f.buf = append(f.buf, varint[:n]...)
	f.buf = append(f.buf, body...)
}

// Bytes returns the accumulated framing buffer.
func (f *Framing) Bytes() []byte { return f.buf }

// Reset empties the buffer.
func (f *Framing) Reset() { f.buf = f.buf[:0] }

// SplitFrames parses a framed stream into the constituent bodies.
func SplitFrames(raw []byte) ([][]byte, error) {
	var out [][]byte
	for len(raw) > 0 {
		n, sz := Uvarint(raw)
		if sz <= 0 {
			return nil, errors.New("bad frame length")
		}
		raw = raw[sz:]
		if uint64(len(raw)) < n {
			return nil, errors.New("short frame")
		}
		body := make([]byte, n)
		copy(body, raw[:n])
		out = append(out, body)
		raw = raw[n:]
	}
	return out, nil
}

// FrameCount reports how many complete frames a buffer contains.
func FrameCount(raw []byte) int {
	n := 0
	for len(raw) > 0 {
		_, sz := Uvarint(raw)
		if sz <= 0 {
			break
		}
		raw = raw[sz:]
		n++
	}
	return n
}
