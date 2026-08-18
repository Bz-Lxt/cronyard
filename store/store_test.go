package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/types"
)

func newDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "cron.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPutGetJob(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	j := types.Job{ID: "j1", Name: "n", Expr: "@every 5s", Kind: "every", Status: "active", NextRun: "2026-08-19 09:00:05", Created: "s", Updated: "s"}
	if err := db.PutJob(ctx, j); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetJob(ctx, "j1")
	if err != nil || got.Name != "n" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := db.GetJob(ctx, "missing"); err != types.ErrNotFound {
		t.Fatalf("want not found got %v", err)
	}
}

func TestListDueJobs(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	_ = db.PutJob(ctx, types.Job{ID: "a", Name: "a", Expr: "@every 5s", Kind: "every", Status: "active", NextRun: "2026-08-19 09:00:05", Created: "s", Updated: "s"})
	_ = db.PutJob(ctx, types.Job{ID: "b", Name: "b", Expr: "@every 5s", Kind: "every", Status: "active", NextRun: "2026-08-19 09:01:00", Created: "s", Updated: "s"})
	_ = db.PutJob(ctx, types.Job{ID: "c", Name: "c", Expr: "@every 5s", Kind: "every", Status: "paused", NextRun: "2026-08-19 09:00:00", Created: "s", Updated: "s"})
	due, err := db.ListDueJobs(ctx, "2026-08-19 09:00:10")
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || due[0].ID != "a" {
		t.Fatalf("want [a] got %+v", due)
	}
}

func TestRunWindowDedup(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	r := types.Run{ID: "r1", JobID: "j1", Window: "w1", Started: "s", Status: "ok"}
	if err := db.PutRun(ctx, r); err != nil {
		t.Fatal(err)
	}
	have, err := db.HasWindow(ctx, "j1", "w1")
	if err != nil || !have {
		t.Fatalf("want have=true got %v %v", have, err)
	}
	have2, _ := db.HasWindow(ctx, "j1", "w2")
	if have2 {
		t.Fatalf("want have=false for w2")
	}
}

func TestHistoryOrder(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	for i, s := range []string{"09:00:00", "09:00:05", "09:00:10"} {
		_ = db.PutRun(ctx, types.Run{ID: "r" + string(rune('A'+i)), JobID: "j1", Window: s, Started: "2026-08-19 " + s, Status: "ok"})
	}
	hist, err := db.History(ctx, "j1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 3 || hist[0].Started != "2026-08-19 09:00:10" {
		t.Fatalf("newest first: %+v", hist)
	}
}

func TestMetaOps(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	if v, _ := db.Meta(ctx, "k"); v != "" {
		t.Fatalf("want empty got %q", v)
	}
	_ = db.SetMeta(ctx, "k", "v1")
	_ = db.SetMeta(ctx, "k", "v2")
	if v, _ := db.Meta(ctx, "k"); v != "v2" {
		t.Fatalf("want v2 got %q", v)
	}
}
