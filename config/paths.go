package config

import "path/filepath"

// SQLitePath is where the durable job and run tables live.
func SQLitePath(dir string) string { return filepath.Join(dir, "cron.sqlite") }

// WALPath is where the write-ahead log lives.
func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }

// SegmentsDir groups any side-car artifacts under the data directory.
func SegmentsDir(dir string) string { return filepath.Join(dir, "segments") }

// BackupPath names a rotating snapshot of the database, if ever needed.
func BackupPath(dir string) string { return filepath.Join(dir, "cron.sqlite.bak") }
