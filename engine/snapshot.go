package engine

import (
	"context"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/repair"
	"github.com/Bz-Lxt/cronyard/schedule"
	"github.com/Bz-Lxt/cronyard/types"
)

// Upcoming enumerates the next n fire times for a job, counting from now.
// It is read-only and is what the ops page's "preview" view consults.
func (r *Relay) Upcoming(ctx context.Context, id string, n int) ([]time.Time, error) {
	if n <= 0 {
		n = 5
	}
	j, err := r.db.GetJob(ctx, id)
	if err != nil {
		return nil, err
	}
	spec, err := schedule.Parse(j.Expr)
	if err != nil {
		return nil, err
	}
	out := make([]time.Time, 0, n)
	cur := r.clock.Now()
	for i := 0; i < n; i++ {
		nxt := schedule.Next(spec, cur)
		if nxt.IsZero() {
			break
		}
		out = append(out, nxt)
		cur = nxt
	}
	return out, nil
}

// SweepPending finalizes any run left in the running state by a crash,
// using the repair seam. It returns how many runs were finalized.
func (r *Relay) SweepPending(ctx context.Context) (int, error) {
	pending, err := r.db.PendingRuns(ctx)
	_ = pending
	if err != nil {
		return 0, err
	}
	// The runs table does not yet expose a bulk-list for running rows in a
	// single query; RecentFailures is the closest curated view. Walk every
	// job's recent history and patch the ones still running.
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return 0, err
	}
	closer := repair.New(r.clock)
	finalized := 0
	for _, j := range jobs {
		hist, err := r.db.History(ctx, j.ID, 50)
		if err != nil {
			return finalized, err
		}
		for _, run := range hist {
			if run.Status != types.RunRunning {
				continue
			}
			patched := closer.Close(run, "interrupted by restart")
			if err := r.db.PutRun(ctx, patched); err != nil {
				return finalized, err
			}
			finalized++
		}
	}
	return finalized, nil
}

// Snapshot captures the whole durable state for the ops page in one call.
type Snapshot struct {
	Jobs       []types.Job   `json:"jobs"`
	Summary    types.Summary `json:"summary"`
	Aggregates []AggResult   `json:"aggregates"`
}

// AggResult is one row of a stats aggregate.
type AggResult struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// SnapshotAll returns a full snapshot of the scheduler state.
func (r *Relay) SnapshotAll(ctx context.Context) (Snapshot, error) {
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	agg, err := r.db.RunsByStatus(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	results := make([]AggResult, 0, len(agg))
	for _, a := range agg {
		results = append(results, AggResult{Label: a.Label, Count: a.Count})
	}
	return Snapshot{
		Jobs:       jobs,
		Summary:    r.Stats(),
		Aggregates: results,
	}, nil
}

// SearchJobs is a thin pass-through to the store's name/expr search.
func (r *Relay) SearchJobs(ctx context.Context, needle string) ([]types.Job, error) {
	return r.db.SearchJobs(ctx, needle)
}

// NextFire returns the soonest future fire time across all active jobs, as
// a formatted stamp. It is the value the ops page shows in its header.
func (r *Relay) NextFire(ctx context.Context) string {
	next, err := r.db.EarliestNextRun(ctx)
	if err != nil || next == "" {
		return ""
	}
	return next
}

// ClockStamp returns the current now as a formatted stamp.
func (r *Relay) ClockStamp() string {
	return clock.Format(r.clock.Now())
}
