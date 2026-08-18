package store

import "context"

// MetaKeys returns every key in the meta table.
func (db *DB) MetaKeys(ctx context.Context) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key FROM meta ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// DeleteMeta removes a key from the meta table.
func (db *DB) DeleteMeta(ctx context.Context, key string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM meta WHERE key=?`, key)
	return err
}

// SnapshotMeta returns the whole meta table as a map.
func (db *DB) SnapshotMeta(ctx context.Context) (map[string]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key, value FROM meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
