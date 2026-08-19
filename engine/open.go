package engine

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/config"
	"github.com/Bz-Lxt/cronyard/event"
	"github.com/Bz-Lxt/cronyard/metric"
	"github.com/Bz-Lxt/cronyard/quota"
	"github.com/Bz-Lxt/cronyard/store"
	"github.com/Bz-Lxt/cronyard/types"
	"github.com/Bz-Lxt/cronyard/wal"
)

// Relay is the scheduling engine. It owns the store, the journal, the
// injectable clock, and the in-memory counters and event ring. A single
// mutex serializes every mutating operation so that the public API is safe
// to call concurrently from many goroutines.
type Relay struct {
	mu     sync.Mutex
	cfg    config.Config
	db     *store.DB
	wal    *wal.Journal
	clock  clock.Clock
	quota  *quota.Counter
	metric *metric.Counters
	events *event.Bus
	pol    policyish
	ticks  int64
}

// policyish is a small seam over the retry policy, kept local so the engine
// does not depend on concrete policy types for execution decisions.
type policyish interface {
	ShouldRetry(tries int) bool
}

// Open prepares a relay over a data directory: it normalizes the config,
// opens the sqlite database and the WAL journal, and replays any records
// left by a crash so the durable state is visible before serving traffic.
func Open(cfg config.Config) (*Relay, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	r := &Relay{
		cfg: cfg, db: db, wal: j, clock: clk,
		quota:  quota.New(4096),
		metric: metric.New(),
		events: event.New(256),
	}
	if err := r.replay(); err != nil {
		_ = r.Close()
		return nil, err
	}
	return r, nil
}

// OpenWithClock is like Open but lets the caller inject a clock, which the
// public tests use to drive time deterministically.
func OpenWithClock(cfg config.Config, clk clock.Clock) (*Relay, error) {
	r, err := Open(cfg)
	if err != nil {
		return nil, err
	}
	if clk != nil {
		r.clock = clk
	}
	return r, nil
}

// SetClock replaces the injectable clock after Open. Tests use it to jump
// to a trigger point between operations.
func (r *Relay) SetClock(clk clock.Clock) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if clk != nil {
		r.clock = clk
	}
}

// Clock returns the currently bound clock.
func (r *Relay) Clock() clock.Clock {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.clock
}

// Close flushes the journal and the database.
func (r *Relay) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_ = r.wal.Close()
	return r.db.Close()
}

// DB exposes the underlying store for callers that need direct access.
func (r *Relay) DB() *store.DB { return r.db }

// WAL exposes the underlying journal.
func (r *Relay) WAL() *wal.Journal { return r.wal }

// replay re-applies WAL records that the sqlite store has not yet
// absorbed, so a crash between the journal and the database heals.
func (r *Relay) replay() error {
	recs, err := wal.ReplayFile(r.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		if err := r.applyRecord(ctx, rec); err != nil {
			return err
		}
	}
	return nil
}

// applyRecord materializes one WAL record into the sqlite store. Every op
// is idempotent: re-applying a record whose effect is already on disk is a
// no-op, which is what makes recovery safe to run twice.
func (r *Relay) applyRecord(ctx context.Context, rec wal.Record) error {
	switch rec.Op {
	case opAdd:
		var j types.Job
		if err := json.Unmarshal(rec.Body, &j); err != nil {
			return err
		}
		if exists, _ := r.db.GetJob(ctx, j.ID); exists.ID == j.ID {
			return nil
		}
		return r.db.PutJob(ctx, j)
	case opTick:
		var payload tickPayload
		if err := json.Unmarshal(rec.Body, &payload); err != nil {
			return err
		}
		have, err := r.db.HasWindow(ctx, payload.JobID, payload.Window)
		if err != nil {
			return err
		}
		if have {
			return nil
		}
		run := payload.Run
		if run.ID == "" {
			run.ID = payload.RunID
		}
		return r.db.PutRun(ctx, run)
	case opPause, opResume:
		var payload statePayload
		if err := json.Unmarshal(rec.Body, &payload); err != nil {
			return err
		}
		return r.db.SetJobStatus(ctx, payload.JobID, payload.Status, payload.Stamp)
	}
	return nil
}

const (
	opAdd    = "add"
	opTick   = "tick"
	opPause  = "pause"
	opResume = "resume"
)

type tickPayload struct {
	JobID  string    `json:"job_id"`
	Window string    `json:"window"`
	RunID  string    `json:"run_id"`
	Run    types.Run `json:"run"`
}

type statePayload struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
	Stamp  string `json:"stamp"`
}
