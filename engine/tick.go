package engine

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/event"
	"github.com/Bz-Lxt/cronyard/idgen"
	"github.com/Bz-Lxt/cronyard/schedule"
	"github.com/Bz-Lxt/cronyard/types"
	"github.com/Bz-Lxt/cronyard/wal"
)

// TickResult is the public shape returned by Tick. It lists the runs the
// scheduler actually executed during this call.
type TickResult struct {
	Now   time.Time   `json:"now"`
	Fired int         `json:"fired"`
	Runs  []types.Run `json:"runs"`
}

// Tick claims every active job whose next_run is at or before now and
// executes it exactly once for that window, then advances the job's
// next_run to the following window. The supplied now is honored so that a
// custom clock drives the engine deterministically.
//
// A canceled context short-circuits before any write; if the context is
// canceled mid-loop the jobs already finalized stay committed and the call
// returns ErrCanceled with the partial results.
func (r *Relay) Tick(ctx context.Context, now time.Time) (TickResult, error) {
	if err := ctx.Err(); err != nil {
		return TickResult{}, types.ErrCanceled
	}
	if now.IsZero() {
		now = r.clock.Now()
	}
	cutoff := clock.Format(now)
	due, err := r.db.ListDueJobs(ctx, cutoff)
	if err != nil {
		return TickResult{}, err
	}
	res := TickResult{Now: now, Runs: []types.Run{}}
	for _, j := range due {
		if err := ctx.Err(); err != nil {
			return res, types.ErrCanceled
		}
		run, fired, err := r.fireJob(ctx, j, now)
		if err != nil {
			return res, err
		}
		if fired {
			res.Fired++
			res.Runs = append(res.Runs, run)
		}
	}
	r.mu.Lock()
	r.ticks++
	r.mu.Unlock()
	return res, nil
}

// fireJob executes a single due job for the window its next_run names. It
// appends a WAL record and a run row before advancing the job so that a
// crash mid-fire leaves a recoverable trail and the window is never
// double-fired after restart.
func (r *Relay) fireJob(ctx context.Context, j types.Job, now time.Time) (types.Run, bool, error) {
	window := j.NextRun
	have, err := r.db.HasWindow(ctx, j.ID, window)
	if err != nil {
		return types.Run{}, false, err
	}
	if have {
		// This window was already executed; advance the job past it.
		next := r.nextAfter(j, now)
		_ = r.db.SetNextRun(ctx, j.ID, clock.Format(next), clock.Format(now))
		return types.Run{}, false, nil
	}
	if _, perr := schedule.Parse(j.Expr); perr != nil {
		next := r.nextAfter(j, now)
		_ = r.db.AdvanceJob(ctx, j.ID, window, clock.Format(next), j.Tries+1, j.Failures+1, clock.Format(now))
		return types.Run{}, false, nil
	}
	started := clock.Format(now)
	runID := idgen.Next("run", r.clock)
	run := types.Run{
		ID:      runID,
		JobID:   j.ID,
		Window:  window,
		Started: started,
		Status:  types.RunRunning,
		Seq:     r.wal.NextSeq(),
	}
	body, _ := json.Marshal(tickPayload{JobID: j.ID, Window: window, RunID: runID, Run: run})
	if err := r.wal.Append(wal.Record{Op: opTick, JobID: j.ID, Seq: run.Seq, Body: body, Stamp: started}); err != nil {
		return run, false, err
	}
	if err := r.db.PutRun(ctx, run); err != nil {
		return run, false, err
	}

	// Execute the job. Execution is modeled as observing the command and
	// recording an outcome; there is no shell-out, which keeps the behavior
	// observable and side-effect free.
	outcome := r.execute(j, now)
	finished := clock.Format(now)
	run.Finished = finished
	run.Status = outcome.status
	run.Error = outcome.errStr
	if err := r.db.PutRun(ctx, run); err != nil {
		return run, true, err
	}

	failures := j.Failures
	if outcome.status == types.RunFailed {
		failures++
	}
	next := r.nextAfter(j, now)
	if err := r.db.AdvanceJob(ctx, j.ID, window, clock.Format(next), j.Tries+1, failures, finished); err != nil {
		return run, true, err
	}
	r.mu.Lock()
	r.metric.Add("fired", 1)
	if outcome.status == types.RunFailed {
		r.metric.Add("failed", 1)
	}
	r.mu.Unlock()
	r.events.Publish(event.Event{Kind: "tick", ID: j.ID, Note: window, Stamp: finished})
	return run, true, nil
}

// nextAfter computes the next fire time after a job's just-fired window,
// honoring the job's schedule. When the schedule is no longer parseable the
// next fire is pushed a day out so a broken job does not hot-loop.
func (r *Relay) nextAfter(j types.Job, now time.Time) time.Time {
	spec, err := schedule.Parse(j.Expr)
	if err != nil {
		return now.Add(24 * time.Hour)
	}
	return schedule.Next(spec, now)
}

// outcome is the result of modeling a job execution.
type outcome struct {
	status string
	errStr string
}

// execute models running a job command. A command whose text starts with
// "fail:" is treated as a failing job so the failure path is exercised;
// everything else succeeds.
func (r *Relay) execute(j types.Job, now time.Time) outcome {
	cmd := j.Command
	if len(cmd) >= 5 && cmd[:5] == "fail:" {
		return outcome{status: types.RunFailed, errStr: cmd[5:]}
	}
	return outcome{status: types.RunOK}
}
