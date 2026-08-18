package engine

import (
	"context"

	"github.com/Bz-Lxt/cronyard/types"
)

// ListJobs returns every registered job, ordered by next fire time.
func (r *Relay) ListJobs(ctx context.Context) ([]types.Job, error) {
	return r.db.ListJobs(ctx)
}

// ListSummaries returns a compact projection of every job for list views.
func (r *Relay) ListSummaries(ctx context.Context) ([]types.JobSummary, error) {
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return nil, err
	}
	return types.SummarizeAll(jobs), nil
}

// ListRuns returns the most recent runs across all jobs, newest first.
func (r *Relay) ListRuns(ctx context.Context, limit int) ([]types.Run, error) {
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	out := make([]types.Run, 0, limit)
	for _, j := range jobs {
		hist, err := r.db.History(ctx, j.ID, limit)
		if err != nil {
			return nil, err
		}
		out = append(out, hist...)
		if len(out) >= limit {
			out = out[:limit]
			break
		}
	}
	return out, nil
}

// ListIDs returns the ids of every registered job.
func (r *Relay) ListIDs(ctx context.Context) ([]string, error) {
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return nil, err
	}
	return types.CollectIDs(jobs), nil
}
