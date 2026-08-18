package engine

import (
	"context"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/event"
	"github.com/Bz-Lxt/cronyard/types"
	"github.com/Bz-Lxt/cronyard/wal"
)

// Pause stops a job from firing. A paused job keeps its schedule and run
// history; it simply contributes nothing to Tick until it is resumed.
func (r *Relay) Pause(ctx context.Context, id string) (types.Job, error) {
	if err := ctx.Err(); err != nil {
		return types.Job{}, types.ErrCanceled
	}
	j, err := r.db.GetJob(ctx, id)
	if err != nil {
		return j, err
	}
	if j.Status == types.StatusPaused {
		return j, nil
	}
	now := clock.Format(r.clock.Now())
	payload, _ := jsonMarshal(statePayload{JobID: id, Status: types.StatusPaused, Stamp: now})
	if err := r.wal.Append(wal.Record{Op: opPause, JobID: id, Body: payload, Stamp: now}); err != nil {
		return j, err
	}
	if err := r.db.SetJobStatus(ctx, id, types.StatusPaused, now); err != nil {
		return j, err
	}
	j.Status = types.StatusPaused
	j.Updated = now
	r.events.Publish(event.Event{Kind: "pause", ID: id, Stamp: now})
	return j, nil
}

// Resume reactivates a paused job and recomputes its next fire time so a
// job that was paused through several windows does not backfill them all.
func (r *Relay) Resume(ctx context.Context, id string) (types.Job, error) {
	if err := ctx.Err(); err != nil {
		return types.Job{}, types.ErrCanceled
	}
	j, err := r.db.GetJob(ctx, id)
	if err != nil {
		return j, err
	}
	if j.Status == types.StatusActive {
		return j, nil
	}
	now := clock.Format(r.clock.Now())
	payload, _ := jsonMarshal(statePayload{JobID: id, Status: types.StatusActive, Stamp: now})
	if err := r.wal.Append(wal.Record{Op: opResume, JobID: id, Body: payload, Stamp: now}); err != nil {
		return j, err
	}
	next := r.nextAfter(j, r.clock.Now())
	if err := r.db.SetNextRun(ctx, id, clock.Format(next), now); err != nil {
		return j, err
	}
	if err := r.db.SetJobStatus(ctx, id, types.StatusActive, now); err != nil {
		return j, err
	}
	j.Status = types.StatusActive
	j.NextRun = clock.Format(next)
	j.Updated = now
	r.events.Publish(event.Event{Kind: "resume", ID: id, Stamp: now})
	return j, nil
}
