package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/config"
	"github.com/Bz-Lxt/cronyard/engine"
)

// reproTicksConcurrently drives the scheduler's tick path from many
// goroutines released together so that any unsynchronized shared state
// touched on the tick path is observed under contention.
func reproTicksConcurrently(t *testing.T, r *engine.Relay, now time.Time, batches, goroutines int) {
	t.Helper()
	for b := 0; b < batches; b++ {
		var wg sync.WaitGroup
		start := make(chan struct{})
		wg.Add(goroutines)
		for i := 0; i < goroutines; i++ {
			go func() {
				defer wg.Done()
				<-start
				_, _ = r.Tick(context.Background(), now)
			}()
		}
		close(start)
		wg.Wait()
	}
}

// TestTickCounterIntactUnderLoad fires many overlapping ticks and then
// reads the public tick counter. Every tick that lands must be counted
// exactly once; a counter that is updated without synchronization either
// loses increments under contention or is flagged by the race detector.
func TestTickCounterIntactUnderLoad(t *testing.T) {
	dir := t.TempDir()
	start := time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone())
	clk := clock.NewStep(start, 0)
	r, err := engine.OpenWithClock(config.Config{Dir: dir, Addr: ":0"}, clk)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	const batches = 4
	const goroutines = 64
	reproTicksConcurrently(t, r, clk.Now(), batches, goroutines)

	want := int64(batches * goroutines)
	if got := r.Stats().Ticks; got != want {
		t.Fatalf("tick counter lost updates: want %d got %d", want, got)
	}
}
