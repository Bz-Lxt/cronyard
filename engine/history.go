package engine

import (
	"context"

	"github.com/Bz-Lxt/cronyard/types"
)

// History returns the most recent run records for a job, newest first.
// A limit of zero or less selects a default page size.
func (r *Relay) History(ctx context.Context, id string, limit int) ([]types.Run, error) {
	if limit <= 0 {
		limit = 20
	}
	return r.db.History(ctx, id, limit)
}

// GetJob loads a single job by id.
func (r *Relay) GetJob(ctx context.Context, id string) (types.Job, error) {
	return r.db.GetJob(ctx, id)
}

// GetRun loads a single run record by id.
func (r *Relay) GetRun(ctx context.Context, id string) (types.Run, error) {
	return r.db.GetRun(ctx, id)
}

// RecentFailures returns the most recent failed runs across all jobs, for
// the ops page's recent-errors view.
func (r *Relay) RecentFailures(ctx context.Context, limit int) ([]types.Run, error) {
	if limit <= 0 {
		limit = 20
	}
	return r.db.RecentFailures(ctx, limit)
}
