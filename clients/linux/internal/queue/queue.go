// Package queue is the agent's local durable buffer. Aggregated batches are
// enqueued here first, then drained by the uploader; this survives restarts and
// network outages. It also optionally retains raw batch history locally.
package queue

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // pure-Go driver, registers "sqlite"
)

// Queue is a SQLite-backed batch buffer.
type Queue struct {
	db *sql.DB
}

// Item is a pending batch awaiting upload.
type Item struct {
	ID      int64
	Payload []byte
}

// Open opens (creating if needed) the queue database at path.
func Open(path string) (*Queue, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // sqlite: single writer avoids "database is locked"
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`); err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS pending_batches (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		batch_id TEXT UNIQUE NOT NULL,
		payload BLOB NOT NULL,
		created_at INTEGER NOT NULL
	)`); err != nil {
		return nil, err
	}
	return &Queue{db: db}, nil
}

// Close closes the database.
func (q *Queue) Close() error { return q.db.Close() }

// Enqueue stores a serialized batch. Duplicate batch_ids are ignored.
func (q *Queue) Enqueue(ctx context.Context, batchID string, payload []byte) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO pending_batches (batch_id, payload, created_at) VALUES (?, ?, ?)`,
		batchID, payload, time.Now().Unix())
	return err
}

// Pending returns up to limit oldest pending batches.
func (q *Queue) Pending(ctx context.Context, limit int) ([]Item, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, payload FROM pending_batches ORDER BY id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Payload); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Delete removes a batch after successful upload.
func (q *Queue) Delete(ctx context.Context, id int64) error {
	_, err := q.db.ExecContext(ctx, `DELETE FROM pending_batches WHERE id = ?`, id)
	return err
}

// Count returns the number of pending batches (for status/metrics).
func (q *Queue) Count(ctx context.Context) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT count(*) FROM pending_batches`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count: %w", err)
	}
	return n, nil
}

// Prune drops pending batches older than the retention window (safety valve so
// a permanently-unreachable server can't grow the queue without bound).
func (q *Queue) Prune(ctx context.Context, olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan).Unix()
	_, err := q.db.ExecContext(ctx, `DELETE FROM pending_batches WHERE created_at < ?`, cutoff)
	return err
}
