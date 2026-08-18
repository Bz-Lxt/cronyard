package segment

import (
	"fmt"
	"path/filepath"
)

// joinPath is filepath.Join kept local so rotate.go does not pull filepath.
func joinPath(dir, name string) string { return filepath.Join(dir, name) }

// fmtSscanf parses the leading sequence number out of a segment name.
func fmtSscanf(name string, seq *uint64) (int, error) {
	var prefix string
	n, err := fmt.Sscanf(name, "seg-%d.log", seq)
	if err != nil || n == 0 {
		return n, err
	}
	_ = prefix
	return n, nil
}
