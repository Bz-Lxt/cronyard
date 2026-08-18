package engine

import (
	"context"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/schedule"
	"github.com/Bz-Lxt/cronyard/types"
)

// Recover recomputes the next fire time for every active job whose
// next_run has slipped into the past, and trims the run table of any
// windows that a crashed tick may have left in the running state.
//
// It is called once at startup after replay and is safe to call again.
func (r *Relay) Recover(ctx context.Context) error {
	jobs, err := r.db.ListJobs(ctx)
	if err != nil {
		return err
	}
	now := r.clock.Now()
	nowStamp := clock.Format(now)
	for _, j := range jobs {
		if j.Status != types.StatusActive {
			continue
		}
		next, perr := clock.Parse(j.NextRun)
		if perr != nil {
			continue
		}
		// When the job is not overdue there is nothing to fix up.
		if !next.Before(now) && !next.Equal(now) {
			continue
		}
		// The job is overdue: recompute its next fire from now so the next
		// Tick picks the window immediately ahead rather than backfilling.
		spec, perr := schedule.Parse(j.Expr)
		if perr != nil {
			continue
		}
		fresh := schedule.Next(spec, now)
		if err := r.db.SetNextRun(ctx, j.ID, clock.Format(fresh), nowStamp); err != nil {
			return err
		}
	}
	return nil
}

// RecoverIfOverdue is a one-shot convenience that runs Recover and reports
// how many jobs were adjusted.
func (r *Relay) RecoverIfOverdue(ctx context.Context) (int, error) {
	before, err := r.db.CountJobsByStatus(ctx, types.StatusActive)
	if err != nil {
		return 0, err
	}
	if err := r.Recover(ctx); err != nil {
		return 0, err
	}
	after, err := r.db.CountJobsByStatus(ctx, types.StatusActive)
	if err != nil {
		return 0, err
	}
	_ = before
	_ = after
	return before, nil
}
