package cursor

import "github.com/Bz-Lxt/cronyard/types"

// Cursor is a forward-only paginated view over a job's run history.
type Cursor struct {
	runs   []types.Run
	offset int
	limit  int
}

// New builds a cursor over runs with a page size.
func New(runs []types.Run, limit int) *Cursor {
	if limit <= 0 {
		limit = 20
	}
	return &Cursor{runs: runs, offset: 0, limit: limit}
}

// Next returns the next page of runs and reports whether more remain.
func (c *Cursor) Next() ([]types.Run, bool) {
	if c.offset >= len(c.runs) {
		return nil, false
	}
	end := c.offset + c.limit
	if end > len(c.runs) {
		end = len(c.runs)
	}
	page := c.runs[c.offset:end]
	c.offset = end
	return page, c.offset < len(c.runs)
}

// Reset moves the cursor back to the start.
func (c *Cursor) Reset() { c.offset = 0 }

// Offset reports the current position.
func (c *Cursor) Offset() int { return c.offset }

// Total reports the full count of runs the cursor was built over.
func (c *Cursor) Total() int { return len(c.runs) }

// Limit reports the page size.
func (c *Cursor) Limit() int { return c.limit }
