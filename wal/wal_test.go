package wal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(Record{Op: "add", JobID: "j1", Stamp: "s1", Body: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(Record{Op: "tick", JobID: "j1", Stamp: "s2", Body: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0].Op != "add" || recs[1].Seq != 2 {
		t.Fatalf("replay: %+v", recs)
	}
	if !Intact(recs) || LastSeq(recs) != 2 {
		t.Fatalf("integrity check failed")
	}
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i := 0; i < 5; i++ {
		if err := j.Append(Record{Op: "add", JobID: "j", Stamp: "s", Body: []byte("{}")}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 || recs[0].Seq < 3 {
		t.Fatalf("truncate: %+v", recs)
	}
}

func TestReplayMissingFile(t *testing.T) {
	recs, err := ReplayFile(filepath.Join(t.TempDir(), "missing.wal"))
	if err != nil || len(recs) != 0 {
		t.Fatalf("want nil/empty got %+v %v", recs, err)
	}
}

func TestReplayIgnoresTornTail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Append(Record{Op: "add", JobID: "j", Stamp: "s", Body: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	_ = j.Close()
	// Append a half-frame to simulate a mid-write crash.
	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	_, _ = f.Write([]byte{0x43, 0x52, 0x4f, 0x4e, 0x00, 0x00, 0x00, 0x10})
	_ = f.Close()
	recs, err := ReplayFile(path)
	if err != nil || len(recs) != 1 {
		t.Fatalf("want 1 record got %+v %v", recs, err)
	}
}

func TestFilterOpAndCounters(t *testing.T) {
	recs := []Record{
		{Op: "add", Seq: 1, JobID: "j1"},
		{Op: "tick", Seq: 2, JobID: "j1"},
		{Op: "tick", Seq: 3, JobID: "j2"},
	}
	if len(FilterOp(recs, "tick")) != 2 {
		t.Fatalf("filter wrong")
	}
	if CountByOp(recs)["tick"] != 2 {
		t.Fatalf("count wrong")
	}
	if len(JobIDs(recs)) != 2 {
		t.Fatalf("job ids wrong")
	}
}
