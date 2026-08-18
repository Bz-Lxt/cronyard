package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/event"
	"github.com/Bz-Lxt/cronyard/idgen"
	"github.com/Bz-Lxt/cronyard/schedule"
	"github.com/Bz-Lxt/cronyard/textutil"
	"github.com/Bz-Lxt/cronyard/types"
	"github.com/Bz-Lxt/cronyard/wal"
)

// AddInput is the caller-facing shape for registering a job.
type AddInput struct {
	Name    string `json:"name"`
	Expr    string `json:"expr"`
	Command string `json:"command"`
}

// Add registers a periodic job and returns the persisted job with its first
// fire time computed. A canceled context short-circuits before any write so
// no half-committed record is left on disk.
func (r *Relay) Add(ctx context.Context, in AddInput) (types.Job, error) {
	if err := ctx.Err(); err != nil {
		return types.Job{}, types.ErrCanceled
	}
	spec, err := schedule.Parse(in.Expr)
	if err != nil {
		return types.Job{}, types.ErrInvalid
	}
	if err := schedule.Validate(spec); err != nil {
		return types.Job{}, types.ErrInvalid
	}
	if !textutil.NonEmpty(in.Name) {
		return types.Job{}, types.ErrInvalid
	}
	now := clock.Format(r.clock.Now())
	next := clock.Format(schedule.Next(spec, r.clock.Now()))
	j := types.Job{
		ID:      idgen.Next("job", r.clock),
		Name:    textutil.Clip(in.Name, 120),
		Expr:    in.Expr,
		Command: textutil.Clip(in.Command, 512),
		Kind:    spec.Kind,
		Status:  types.StatusActive,
		NextRun: next,
		Created: now,
		Updated: now,
	}
	body, _ := json.Marshal(j)
	if err := r.wal.Append(wal.Record{Op: opAdd, JobID: j.ID, Body: body, Stamp: now}); err != nil {
		return j, err
	}
	if err := r.db.PutJob(ctx, j); err != nil {
		return j, err
	}
	r.mu.Lock()
	r.metric.Add("added", 1)
	r.mu.Unlock()
	r.events.Publish(event.Event{Kind: "add", ID: j.ID, Note: j.Expr, Stamp: now})
	return j, nil
}
