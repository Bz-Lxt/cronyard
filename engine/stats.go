package engine

import (
	"context"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/event"
	"github.com/Bz-Lxt/cronyard/types"
)

// Stats returns a snapshot of the scheduler counters plus the soonest
// pending fire time, for the ops page.
func (r *Relay) Stats() types.Summary {
	r.mu.Lock()
	snap := r.metric.Snapshot()
	ticks := r.ticks
	r.mu.Unlock()
	ctx := context.Background()
	jobs, _ := r.db.CountJobs(ctx)
	active, _ := r.db.CountJobsByStatus(ctx, types.StatusActive)
	paused, _ := r.db.CountJobsByStatus(ctx, types.StatusPaused)
	runs, _ := r.db.CountRuns(ctx)
	next, _ := r.db.EarliestNextRun(ctx)
	return types.Summary{
		Jobs:    jobs,
		Active:  active,
		Paused:  paused,
		Runs:    int64(runs),
		Fired:   snap["fired"],
		Failed:  snap["failed"],
		Ticks:   ticks,
		NextRun: next,
	}
}

// Counters returns a copy of the raw metric counters.
func (r *Relay) Counters() map[string]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.metric.Snapshot()
}

// Events returns the in-memory event ring, oldest to newest.
func (r *Relay) Events() []event.Event { return r.events.List() }

// ReadyCount reports how many jobs are eligible to fire right now.
func (r *Relay) ReadyCount(ctx context.Context) (int, error) {
	now := clock.Format(r.clock.Now())
	due, err := r.db.ListDueJobs(ctx, now)
	if err != nil {
		return 0, err
	}
	return len(due), nil
}
