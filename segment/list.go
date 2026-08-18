package segment

import (
	"fmt"
	"os"
	"path/filepath"
)

// Name formats a segment file name from a sequence number.
func Name(seq uint64) string { return fmt.Sprintf("seg-%010d.log", seq) }

// List returns the segment file names in a directory in ascending order.
func List(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		out = append(out, e.Name())
	}
	return out, nil
}

// Rotate closes the current segment by renaming it aside so the next write
// starts fresh. It returns the path of the rotated file.
func Rotate(current string, seq uint64) (string, error) {
	dir := filepath.Dir(current)
	rotated := filepath.Join(dir, Name(seq))
	if err := os.Rename(current, rotated); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return rotated, nil
}

// TotalSize sums the byte sizes of every segment in a directory.
func TotalSize(dir string) (int64, error) {
	names, err := List(dir)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, n := range names {
		sz, err := Size(filepath.Join(dir, n))
		if err != nil {
			return 0, err
		}
		total += sz
	}
	return total, nil
}
