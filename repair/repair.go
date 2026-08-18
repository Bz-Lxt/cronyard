package repair

import (
	"context"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/types"
)

// Closer finalizes run records left in the "running" state by a crash. It
// is the seam the engine's Recover step consults so that a job whose tick
// was interrupted does not stay running forever.
type Closer struct {
	now func() time.Time
}

// New returns a Closer using the supplied clock for "finished" stamps.
func New(clk clock.Clock) *Closer {
	if clk == nil {
		clk = clock.Beijing{}
	}
	return &Closer{now: clk.Now}
}

// SetClock replaces the clock after construction.
func (c *Closer) SetClock(clk clock.Clock) {
	if clk != nil {
		c.now = clk.Now
	}
}

// Close marks a running run as failed with the given reason, returning the
// patched run. Callers persist the result.
func (c *Closer) Close(r types.Run, reason string) types.Run {
	r.Status = types.RunFailed
	r.Error = reason
	r.Finished = clock.Format(c.now())
	return r
}

// CloseAll finalizes a batch of running runs in place.
func (c *Closer) CloseAll(runs []types.Run, reason string) []types.Run {
	out := make([]types.Run, len(runs))
	for i, r := range runs {
		if r.Status == types.RunRunning {
			out[i] = c.Close(r, reason)
		} else {
			out[i] = r
		}
	}
	return out
}

// Pending filters a slice down to the runs still marked running.
func Pending(runs []types.Run) []types.Run {
	out := make([]types.Run, 0, len(runs))
	for _, r := range runs {
		if r.Status == types.RunRunning {
			out = append(out, r)
		}
	}
	return out
}

// Sweep is a convenience that finalizes pending runs with a fixed reason,
// keeping callers free of the context plumbing.
func Sweep(ctx context.Context, runs []types.Run, reason string, clk clock.Clock) []types.Run {
	_ = ctx
	c := New(clk)
	return c.CloseAll(runs, reason)
}
