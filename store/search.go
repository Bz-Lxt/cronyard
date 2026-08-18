package store

import (
	"context"
	"strings"

	"github.com/Bz-Lxt/cronyard/types"
)

// SearchJobs returns jobs whose name or expression contains needle.
func (db *DB) SearchJobs(ctx context.Context, needle string) ([]types.Job, error) {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return db.ListJobs(ctx)
	}
	like := "%" + needle + "%"
	rows, err := db.sql.QueryContext(ctx, `SELECT id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated
		FROM jobs WHERE name LIKE ? OR expr LIKE ? ORDER BY next_run`, like, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Job
	for rows.Next() {
		var j types.Job
		if err := rows.Scan(&j.ID, &j.Name, &j.Expr, &j.Command, &j.Kind, &j.Status, &j.NextRun, &j.LastRun, &j.Tries, &j.Failures, &j.Created, &j.Updated); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// JobsByKind returns jobs filtered by their schedule kind.
func (db *DB) JobsByKind(ctx context.Context, kind string) ([]types.Job, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated
		FROM jobs WHERE kind=? ORDER BY next_run`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Job
	for rows.Next() {
		var j types.Job
		if err := rows.Scan(&j.ID, &j.Name, &j.Expr, &j.Command, &j.Kind, &j.Status, &j.NextRun, &j.LastRun, &j.Tries, &j.Failures, &j.Created, &j.Updated); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// RunsSince returns runs whose started stamp is at or after cutoff.
func (db *DB) RunsSince(ctx context.Context, cutoff string, limit int) ([]types.Run, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,job_id,window,started,finished,status,error,seq
		FROM runs WHERE started>=? ORDER BY started DESC LIMIT ?`, cutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Run
	for rows.Next() {
		var r types.Run
		if err := rows.Scan(&r.ID, &r.JobID, &r.Window, &r.Started, &r.Finished, &r.Status, &r.Error, &r.Seq); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
