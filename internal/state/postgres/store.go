//go:build !no_postgres

// Package postgres implements state.Store on top of PostgreSQL
// via the pgx stdlib driver. Purpose-built for the multi-replica
// HA story (ROADMAP §2.4): multiple rousseau-agent instances
// share session state through a single Postgres primary.
//
// # Scope
//
// This package implements ONLY the canonical [state.Store]
// interface (Save / Load / List / Delete / Close). The extension
// tables under internal/state/sqlite/ (cron scheduling, WhatsApp
// JID map, OAuth token cache, recall vectors, session cost
// ledger, session cache) stay SQLite-local for now — they were
// designed for a single-replica daemon and each needs its own
// review before porting. Sessions are the load-bearing HA
// concern; the extensions are per-daemon-instance state that a
// second replica can rebuild on its own.
//
// # Failure semantics
//
// The driver is a thin wrapper over pgx. Every method returns
// wrapped errors so callers can [errors.Is] them against
// [state.ErrNotFound] (for Load misses) or unwrap into
// pgx-native errors for logging. Connection pool tuning is left
// to [pgxpool] defaults through the stdlib bridge — the daemon's
// concurrency (~1 write per user message + occasional list) is
// well below the pool's headroom on any production Postgres.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // register "pgx" driver

	"github.com/sebastienrousseau/rousseau-agent/internal/state"
)

//go:embed schema.sql
var schema string

// openDB is a testability seam over sql.Open. Production always uses
// sql.Open; unit tests stub it with a sqlmock-backed *sql.DB so the
// ping-failure and schema-apply-failure branches of Open are covered
// without a live Postgres. Mirrors the seam pattern used elsewhere in
// this codebase. Never reassigned outside tests.
var openDB = sql.Open

// Store is a state.Store backed by Postgres.
type Store struct {
	db *sql.DB
}

// PoolConfig tunes the Postgres sql.DB connection pool. Zero fields
// fall back to conservative defaults (10 open, 5 idle, 30m lifetime).
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

const (
	defaultMaxOpenConns    = 10
	defaultMaxIdleConns    = 5
	defaultConnMaxLifetime = 30 * time.Minute
)

func applyPoolConfig(db *sql.DB, cfg PoolConfig) {
	maxOpen := cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = defaultMaxOpenConns
	}
	maxIdle := cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = defaultMaxIdleConns
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	lifetime := cfg.ConnMaxLifetime
	if lifetime <= 0 {
		lifetime = defaultConnMaxLifetime
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(lifetime)
}

// Open opens a Postgres connection pool at dsn with default pool
// settings, applies the schema, and returns a ready-to-use Store.
func Open(ctx context.Context, dsn string) (*Store, error) {
	return OpenWithPool(ctx, dsn, PoolConfig{})
}

// OpenWithPool opens a Postgres connection pool at dsn with explicit
// pool limits, applies the schema, and returns a ready-to-use Store.
func OpenWithPool(ctx context.Context, dsn string, pool PoolConfig) (*Store, error) {
	if dsn == "" {
		return nil, errors.New("postgres: empty DSN")
	}
	db, err := openDB("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: open: %w", err)
	}
	applyPoolConfig(db, pool)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close() //nolint:errcheck // constructor rollback; primary error already returned
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		_ = db.Close() //nolint:errcheck // constructor rollback; primary error already returned
		return nil, fmt.Errorf("postgres: apply schema: %w", err)
	}
	// Runtime migration for pre-lifecycle-verbs databases.
	// Idempotent — Postgres supports IF NOT EXISTS on both
	// ADD COLUMN and CREATE INDEX so this is a single SQL each.
	if _, err := db.ExecContext(ctx,
		`ALTER TABLE sessions ADD COLUMN IF NOT EXISTS sender TEXT NOT NULL DEFAULT ''`); err != nil {
		_ = db.Close() //nolint:errcheck // constructor rollback; primary error already returned
		return nil, fmt.Errorf("postgres: add sender column: %w", err)
	}
	if _, err := db.ExecContext(ctx,
		`CREATE INDEX IF NOT EXISTS idx_sessions_sender_updated ON sessions(sender, updated_at DESC)`); err != nil {
		_ = db.Close() //nolint:errcheck // constructor rollback; primary error already returned
		return nil, fmt.Errorf("postgres: index sender: %w", err)
	}
	st := &Store{db: db}
	if err := st.ensureVersion(ctx); err != nil {
		_ = db.Close() //nolint:errcheck // constructor rollback; primary error already returned
		return nil, err
	}
	return st, nil
}

// List returns Session summaries newest-first, capped at limit
// (0 disables the cap).
func (s *Store) List(ctx context.Context, limit int) ([]state.Summary, error) {
	// updated_at is stored as TIMESTAMPTZ; scan into time.Time and
	// format to match the SQLite driver's TEXT format so callers
	// don't have to switch on the driver.
	q := `SELECT id, title, message_count, updated_at FROM sessions ORDER BY updated_at DESC`
	var args []any
	if limit > 0 {
		q += ` LIMIT $1`
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres: list sessions: %w", err)
	}
	defer func() { _ = rows.Close() }() //nolint:errcheck // best-effort cleanup on iteration completion

	var out []state.Summary
	for rows.Next() {
		var (
			sum       state.Summary
			updatedAt time.Time
		)
		if err := rows.Scan(&sum.ID, &sum.Title, &sum.MessageCount, &updatedAt); err != nil {
			return nil, fmt.Errorf("postgres: scan summary: %w", err)
		}
		// Match SQLite's ISO-8601 TEXT format so consumers don't
		// need to branch on the driver.
		sum.UpdatedAt = updatedAt.UTC().Format("2006-01-02T15:04:05.000Z")
		out = append(out, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate summaries: %w", err)
	}
	return out, nil
}

// Delete removes the Session identified by id. Deleting a
// missing Session is not an error (matches the SQLite driver).
func (s *Store) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres: delete session: %w", err)
	}
	return nil
}

// ListBySender returns Session summaries for the given sender,
// newest-first, capped at limit (0 disables the cap). Mirrors
// the SQLite driver's contract — empty sender short-circuits to
// nil so a per-sender query never accidentally returns every
// legacy row.
//
// Used by the transport-side /sessions verb — the sender is the
// JID / handle that typed the command, and the list must only
// include that sender's sessions (never another JID's). Enforced
// by the WHERE clause; no application-level filtering needed.
func (s *Store) ListBySender(ctx context.Context, sender string, limit int) ([]state.Summary, error) {
	if sender == "" {
		return nil, nil
	}
	q := `SELECT id, title, message_count, updated_at FROM sessions WHERE sender = $1 ORDER BY updated_at DESC`
	args := []any{sender}
	if limit > 0 {
		q += ` LIMIT $2`
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres: list sessions by sender: %w", err)
	}
	defer func() { _ = rows.Close() }() //nolint:errcheck // best-effort cleanup

	var out []state.Summary
	for rows.Next() {
		var (
			sum       state.Summary
			updatedAt time.Time
		)
		if err := rows.Scan(&sum.ID, &sum.Title, &sum.MessageCount, &updatedAt); err != nil {
			return nil, fmt.Errorf("postgres: scan summary: %w", err)
		}
		sum.UpdatedAt = updatedAt.UTC().Format("2006-01-02T15:04:05.000Z")
		out = append(out, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate summaries: %w", err)
	}
	return out, nil
}

// Close releases the underlying pool.
func (s *Store) Close() error { return s.db.Close() }

// Compile-time interface satisfaction.
var _ state.Store = (*Store)(nil)
