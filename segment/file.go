package segment

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Segment is an append-only file of length-prefixed records, each with a
// trailing CRC32 for integrity. The scheduler uses segments to retain a
// compact history of fired windows beyond what the runs table holds.
type Segment struct {
	path string
	f    *os.File
}

// Open opens (or creates) a segment file for appending.
func Open(path string) (*Segment, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &Segment{path: path, f: f}, nil
}

// Path returns the file location.
func (s *Segment) Path() string { return s.path }

// Write appends one framed record and flushes.
func (s *Segment) Write(body []byte) error {
	frame := frame(body)
	if _, err := s.f.Write(frame); err != nil {
		return err
	}
	return s.f.Sync()
}

// Close releases the file handle.
func (s *Segment) Close() error {
	if s.f == nil {
		return nil
	}
	err := s.f.Close()
	s.f = nil
	return err
}

func frame(body []byte) []byte {
	buf := make([]byte, 4+len(body)+4)
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(body)))
	copy(buf[4:4+len(body)], body)
	crc := crc32(body)
	binary.BigEndian.PutUint32(buf[4+len(body):], crc)
	return buf
}

// Scan reads every intact frame from a segment file. A trailing torn frame
// (mid-write crash) is skipped, matching the journal's recovery behavior.
func Scan(path string) ([][]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var out [][]byte
	for {
		var sz [4]byte
		if _, err := io.ReadFull(r, sz[:]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return out, nil
			}
			return out, err
		}
		n := binary.BigEndian.Uint32(sz[:])
		body := make([]byte, n)
		if _, err := io.ReadFull(r, body); err != nil {
			return out, errors.New("short body")
		}
		var crc [4]byte
		if _, err := io.ReadFull(r, crc[:]); err != nil {
			return out, errors.New("short crc")
		}
		if binary.BigEndian.Uint32(crc[:]) != crc32(body) {
			return out, errors.New("crc mismatch")
		}
		out = append(out, body)
	}
}

// Size reports the current file size in bytes.
func Size(path string) (int64, error) {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	return st.Size(), nil
}
