package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/config"
	"github.com/Bz-Lxt/cronyard/types"
)

func newRelay(t *testing.T, clk clock.Clock) *Relay {
	t.Helper()
	dir := t.TempDir()
	r, err := OpenWithClock(config.Config{Dir: dir, Addr: ":0"}, clk)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAddPersistsAndSchedulesNextRun(t *testing.T) {
	r := newRelay(t, clock.Fixed{T: time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())})
	defer r.Close()
	j, err := r.Add(context.Background(), AddInput{Name: "hourly", Expr: "0 * * * *", Command: "noop"})
	if err != nil {
		t.Fatal(err)
	}
	if j.ID == "" || j.NextRun == "" {
		t.Fatalf("job not populated: %+v", j)
	}
	got, err := r.GetJob(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextRun != j.NextRun || got.Status != types.StatusActive {
		t.Fatalf("persisted mismatch: %+v", got)
	}
}

func TestTickFiresOncePerWindow(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	clk := clock.NewStep(start, 0)
	r := newRelay(t, clk)
	defer r.Close()

	j, err := r.Add(context.Background(), AddInput{Name: "every10", Expr: "@every 10s", Command: "noop"})
	if err != nil {
		t.Fatal(err)
	}
	// Advance to the first fire window.
	clk.Advance(10 * time.Second)
	res, err := r.Tick(context.Background(), clk.Now())
	if err != nil || res.Fired != 1 {
		t.Fatalf("want 1 fired got %+v err=%v", res, err)
	}
	if res.Runs[0].JobID != j.ID {
		t.Fatalf("wrong job id")
	}
	// Ticking again at the same time must NOT re-fire the same window.
	res2, err := r.Tick(context.Background(), clk.Now())
	if err != nil || res2.Fired != 0 {
		t.Fatalf("want 0 fired on same window got %+v err=%v", res2, err)
	}
	// Advance to the next window: exactly one more fire.
	clk.Advance(10 * time.Second)
	res3, err := r.Tick(context.Background(), clk.Now())
	if err != nil || res3.Fired != 1 {
		t.Fatalf("want 1 fired on next window got %+v err=%v", res3, err)
	}
}

func TestTickNoDoubleFireAfterRestart(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	dir := t.TempDir()
	clk := clock.NewStep(start, 0)
	cfg := config.Config{Dir: dir, Addr: ":0"}
	r, err := OpenWithClock(cfg, clk)
	if err != nil {
		t.Fatal(err)
	}
	j, err := r.Add(context.Background(), AddInput{Name: "every10", Expr: "@every 10s", Command: "noop"})
	if err != nil {
		r.Close()
		t.Fatal(err)
	}
	clk.Advance(10 * time.Second)
	if _, err := r.Tick(context.Background(), clk.Now()); err != nil {
		r.Close()
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen the same directory; the fired window must already be on disk
	// so a second tick at the same instant must not fire again.
	r2, err := OpenWithClock(cfg, clk)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	res, err := r2.Tick(context.Background(), clk.Now())
	if err != nil || res.Fired != 0 {
		t.Fatalf("want 0 fired after restart got %+v err=%v", res, err)
	}
	got, _ := r2.GetJob(context.Background(), j.ID)
	if got.Tries != 1 {
		t.Fatalf("want 1 try got %d", got.Tries)
	}
}

func TestCanceledTickLeavesNoHalfCommit(t *testing.T) {
	r := newRelay(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Tick(ctx, r.clock.Now()); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	if n, _ := r.db.CountRuns(context.Background()); n != 0 {
		t.Fatalf("want 0 runs got %d", n)
	}
}

func TestCanceledAddLeavesNoJob(t *testing.T) {
	r := newRelay(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Add(ctx, AddInput{Name: "x", Expr: "@every 5s"}); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	if n, _ := r.db.CountJobs(context.Background()); n != 0 {
		t.Fatalf("want 0 jobs got %d", n)
	}
}

func TestPauseAndResume(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	clk := clock.NewStep(start, 0)
	r := newRelay(t, clk)
	defer r.Close()
	j, _ := r.Add(context.Background(), AddInput{Name: "p", Expr: "@every 5s"})
	clk.Advance(5 * time.Second)
	if _, err := r.Tick(context.Background(), clk.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Pause(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	clk.Advance(5 * time.Second)
	if res, _ := r.Tick(context.Background(), clk.Now()); res.Fired != 0 {
		t.Fatalf("paused job fired: %+v", res)
	}
	if _, err := r.Resume(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	clk.Advance(5 * time.Second)
	if res, _ := r.Tick(context.Background(), clk.Now()); res.Fired != 1 {
		t.Fatalf("resumed job did not fire: %+v", res)
	}
}

func TestHistoryRecordsRuns(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	clk := clock.NewStep(start, 0)
	r := newRelay(t, clk)
	defer r.Close()
	j, _ := r.Add(context.Background(), AddInput{Name: "h", Expr: "@every 5s"})
	for i := 0; i < 3; i++ {
		clk.Advance(5 * time.Second)
		if _, err := r.Tick(context.Background(), clk.Now()); err != nil {
			t.Fatal(err)
		}
	}
	hist, err := r.History(context.Background(), j.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 3 {
		t.Fatalf("want 3 runs got %d", len(hist))
	}
}

func TestFailedCommandRecorded(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	clk := clock.NewStep(start, 0)
	r := newRelay(t, clk)
	defer r.Close()
	j, _ := r.Add(context.Background(), AddInput{Name: "f", Expr: "@every 5s", Command: "fail:boom"})
	_ = j
	clk.Advance(5 * time.Second)
	res, err := r.Tick(context.Background(), clk.Now())
	if err != nil || res.Fired != 1 {
		t.Fatalf("want 1 fired got %+v err=%v", res, err)
	}
	if res.Runs[0].Status != types.RunFailed || res.Runs[0].Error != "boom" {
		t.Fatalf("want failed/boom got %+v", res.Runs[0])
	}
	fails, _ := r.RecentFailures(context.Background(), 10)
	if len(fails) != 1 {
		t.Fatalf("want 1 failure got %d", len(fails))
	}
}

func TestConcurrencyNoRace(t *testing.T) {
	r := newRelay(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = r.Add(context.Background(), AddInput{Name: "c", Expr: "@every 5s"})
			_ = i
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = r.Tick(context.Background(), r.clock.Now())
	}()
	wg.Wait()
}

func TestRecoverAdvancesOverdue(t *testing.T) {
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	dir := t.TempDir()
	cfg := config.Config{Dir: dir, Addr: ":0"}
	r, _ := OpenWithClock(cfg, clock.NewStep(start, 0))
	j, _ := r.Add(context.Background(), AddInput{Name: "r", Expr: "@every 5s"})
	_ = r.Close()

	// Reopen with the clock already past the scheduled window.
	later := start.Add(1 * time.Hour)
	r2, err := OpenWithClock(cfg, clock.Fixed{T: later})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	if err := r2.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := r2.GetJob(context.Background(), j.ID)
	parsed, _ := parseStamp(got.NextRun)
	if !parsed.After(later) {
		t.Fatalf("recover did not push next_run past now: %v vs %v", parsed, later)
	}
}
