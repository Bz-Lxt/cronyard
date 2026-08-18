package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var rawFS embed.FS

// FS is the embedded ops-page asset tree, rooted at the file's directory.
var FS fs.FS

func init() {
	sub, err := fs.Sub(rawFS, ".")
	if err != nil {
		// Fall back to the raw embedded tree; sub never fails for a flat
		// embed, but the seam keeps callers from depending on that.
		FS = rawFS
		return
	}
	FS = sub
}

// IndexHTML returns the ops page bytes.
func IndexHTML() ([]byte, error) {
	return fs.ReadFile(FS, "index.html")
}
