package segment

import "os"

// TruncateBelow removes segment files whose sequence number is below keep.
func TruncateBelow(dir string, keep uint64) error {
	names, err := List(dir)
	if err != nil {
		return err
	}
	for _, name := range names {
		var seq uint64
		if _, err := fmtSscanf(name, &seq); err != nil {
			continue
		}
		if seq >= keep {
			continue
		}
		_ = os.Remove(joinPath(dir, name))
	}
	return nil
}

// Count reports how many segment files live in a directory.
func Count(dir string) (int, error) {
	names, err := List(dir)
	if err != nil {
		return 0, err
	}
	return len(names), nil
}
